package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// The history in memory, which the status page draws, covers 7 days: one
// sample per historyStep for the last day, for the 5-hour charts, and the last
// sample in each historyCoarse span before that. The SQLite database that
// history_file names keeps every sample for good, and past.go reads it when
// the page goes back further.
const (
	historySpan   = 7 * 24 * time.Hour
	historyFine   = 24 * time.Hour
	historyStep   = 10 * time.Minute
	historyCoarse = 30 * time.Minute
)

// sample is an account's use at one quota read. A negative value means the
// window was unknown.
type sample struct {
	at          time.Time
	week, short float64
}

// storedSample is a sample on its way to the database.
type storedSample struct {
	account string
	sample
	weekResetAt, shortResetAt time.Time
	weekReadAt                time.Time // when the provider reported the weekly use
}

// maxWaitingDecisions is how many decisions wait in memory for the database.
// More than that are dropped.
const maxWaitingDecisions = 1000

// storedDecision is a routing decision on its way to the database.
type storedDecision struct {
	at          time.Time
	cands       []candidate // in the core's order
	strategy    string      // the core's, as last read; empty when unknown
	picked      string      // empty when the plugin left the choice to the core
	week        float64     // the picked account's weekly use; negative when unknown
	weekResetAt time.Time
}

// historySchema's samples hold each account's use in percent. A null use
// means the provider didn't report the window. addReadAt gives older tables
// the week_read_at column.
const historySchema = `
CREATE TABLE IF NOT EXISTS samples (
	account TEXT NOT NULL, -- the core's ID for the account
	at INTEGER NOT NULL, -- unix seconds
	week REAL,
	week_resets_at INTEGER, -- unix seconds; null when no window is running
	short REAL, -- the 5-hour window
	short_resets_at INTEGER,
	week_read_at INTEGER, -- when the provider reported week, which can be long before at
	PRIMARY KEY (account, at)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS samples_at ON samples (at);
CREATE TABLE IF NOT EXISTS decisions (
	at INTEGER NOT NULL, -- unix seconds
	provider TEXT NOT NULL,
	picked TEXT, -- the account Best Before picked; null when it left the choice to the core
	core_pick TEXT, -- the account the core would have picked; null when that can't be known
	week REAL, -- the picked account's weekly use in percent
	week_resets_at INTEGER,
	candidates TEXT NOT NULL, -- the account IDs the core offered, in its order, as a JSON array
	priorities TEXT NOT NULL, -- their priorities, in the same order
	strategy TEXT -- the core's routing strategy; null when it couldn't be read
);
CREATE INDEX IF NOT EXISTS decisions_at ON decisions (at, picked);`

// addReadAt adds week_read_at to a samples table that 0.10.0 created. Its
// rows stay as they are, with a null there.
func addReadAt(db *sqliteDB) error {
	has := false
	err := db.query("PRAGMA table_info(samples)", func(r sqliteRow) { has = has || r.text(1) == "week_read_at" })
	if err != nil || has {
		return err
	}
	return db.exec("ALTER TABLE samples ADD COLUMN week_read_at INTEGER")
}

// recordHistory adds a quota read to each account's history. In memory a read
// in the same step as the previous sample replaces it, so the newest sample is
// always the latest read. The database gets the first read in each step and
// every read whose use changed. It reports whether there is something to
// write. The caller holds st.
func recordHistory(snap *snapshot) bool {
	if st.history == nil {
		st.history = map[string][]sample{}
	}
	now := snap.fetchedAt
	changed := false
	for id, a := range snap.accounts {
		if !a.hasData() {
			continue
		}
		s := sample{at: now, week: usedAt(a.week, now), short: usedAt(a.short, now)}
		h := st.history[id]
		n := len(h)
		if n == 0 && !slices.Contains(st.historyMissing, id) {
			st.historyMissing = append(st.historyMissing, id)
		}
		if n == 0 || !sameStep(h[n-1], s) || h[n-1].week != s.week || h[n-1].short != s.short {
			st.historyNew = append(st.historyNew, storedSample{id, s, resetOf(a.week, now), resetOf(a.short, now), a.week.observedAt})
			changed = true
		}
		st.history[id] = thin(addSample(h, s), now)
	}
	for id := range st.history {
		if _, ok := snap.accounts[id]; !ok {
			delete(st.history, id)
			changed = true
		}
	}
	return changed
}

func sameStep(a, b sample) bool {
	return a.at.Truncate(historyStep).Equal(b.at.Truncate(historyStep))
}

func addSample(h []sample, s sample) []sample {
	if n := len(h); n > 0 && sameStep(h[n-1], s) {
		h[n-1] = s
		return h
	}
	return append(h, s)
}

// resetOf is when a running window resets, and zero for any other.
func resetOf(w window, now time.Time) time.Time {
	if w, running := effective(w, now); running {
		return w.resetAt
	}
	return time.Time{}
}

// thin drops samples older than historySpan and keeps only the last sample
// in each historyCoarse span among those older than historyFine. h is
// oldest first, and thin reuses its array.
func thin(h []sample, now time.Time) []sample {
	out := h[:0]
	for i, s := range h {
		age := now.Sub(s.at)
		if age > historySpan {
			continue
		}
		if age > historyFine && i+1 < len(h) && h[i+1].at.Truncate(historyCoarse).Equal(s.at.Truncate(historyCoarse)) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// usedAt is a window's use at a time: unknown is -1, and a window whose
// reset time has passed is empty.
func usedAt(w window, now time.Time) float64 {
	w, _ = effective(w, now)
	if !w.known || w.missingUse {
		return -1
	}
	return math.Round(w.used*10) / 10
}

// historyOf is an account's history as the ranking API and the history file
// write it: [unix seconds, weekly %, 5-hour %], null when unknown. The
// caller holds st.
func historyOf(id string) [][]any {
	h := st.history[id]
	if len(h) == 0 {
		return nil
	}
	out := make([][]any, len(h))
	for i, s := range h {
		out[i] = []any{s.at.Unix(), percentOrNil(s.week), percentOrNil(s.short)}
	}
	return out
}

func percentOrNil(v float64) any {
	if v < 0 {
		return nil
	}
	return v
}

// One use of the history files at a time. Take it before st.
var historyFiles sync.Mutex

// historyPaths are the database and the JSON file for a history_file, which
// names either one. The JSON file is where versions before 0.10.0 kept 7 days
// of history, and still where it goes without a SQLite library.
func historyPaths(path string) (db, js string) {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	switch strings.ToLower(ext) {
	case ".db", ".sqlite", ".sqlite3":
		return path, base + ".json"
	}
	return base + ".db", path
}

// openHistory opens the history when the config names a new file: at startup,
// or when a reload changes history_file.
func openHistory(path string, now time.Time) {
	st.Lock()
	same := st.historyOpen && path == st.historyPath
	st.Unlock()
	if same {
		return // without waiting for a disk that may be slow
	}
	historyFiles.Lock()
	defer historyFiles.Unlock()
	closeHistoryDB()
	readHistory(path, now)
}

// closeHistory writes what's left and closes the database. Samples that
// couldn't be written stay in memory in case openHistory follows.
func closeHistory() {
	saveHistory()
	saveDecisions()
	historyFiles.Lock()
	defer historyFiles.Unlock()
	closeHistoryDB()
}

func closeHistoryDB() {
	st.Lock()
	defer st.Unlock()
	st.historyDB.close()
	st.historyDB, st.historyOpen = nil, false
}

// readHistory opens the database, copies the JSON file into it and loads the
// last 7 days and the last decisions. What is in memory already is newer, so
// the files only add what came before it. The caller holds historyFiles.
func readHistory(path string, now time.Time) {
	var saved map[string][]sample
	var db *sqliteDB
	var err error
	if path != "" {
		dbPath, js := historyPaths(path)
		var old map[string][]sample
		var jsErr error
		old, jsErr = loadHistory(js)
		db, err = sqliteStore(dbPath, historySchema, func(db *sqliteDB) error {
			if err := addReadAt(db); err != nil {
				return err
			}
			if err := importHistory(db, old); err != nil {
				return err
			}
			saved = map[string][]sample{}
			return loadSamples(db, saved, "at >= ?", now.Add(-historySpan).Unix())
		})
		if db == nil {
			saved = old
		}
		if errors.Is(err, errNoSQLite) {
			err = noDatabase(js)
		}
		if err == nil {
			err = jsErr
		}
	}
	var since int64
	var decisions []decision
	if db != nil {
		var readErr error
		if since, readErr = firstSample(db); readErr == nil {
			decisions, readErr = loadDecisions(db)
		}
		if err == nil {
			err = readErr
		}
	}
	st.Lock()
	defer st.Unlock()
	st.historyOpen, st.historyPath, st.historyDB, st.historyErr = true, path, db, ""
	st.historySince, st.historyMissing, st.expired, st.expiredDue = since, nil, nil, time.Time{}
	addDecisions(decisions)
	if err != nil {
		st.historyErr = err.Error()
	}
	if st.history == nil {
		st.history = map[string][]sample{}
	}
	addHistory(saved, now)
}

// loadSamples adds the samples that where picks to saved, oldest first.
func loadSamples(db *sqliteDB, saved map[string][]sample, where string, args ...any) error {
	return db.query("SELECT account, at, COALESCE(week, -1), COALESCE(short, -1) FROM samples WHERE "+where+" ORDER BY account, at", func(r sqliteRow) {
		id := r.text(0)
		saved[id] = addSample(saved[id], sample{at: time.Unix(r.int(1), 0), week: r.float(2), short: r.float(3)})
	}, args...)
}

// addHistory puts saved samples before the ones in memory. The caller holds
// st.
func addHistory(saved map[string][]sample, now time.Time) {
	for id, old := range saved {
		h := st.history[id]
		if len(h) > 0 {
			first := h[0].at.Truncate(historyStep)
			old = old[:sort.Search(len(old), func(i int) bool { return !old[i].at.Before(first) })]
		}
		if h = thin(append(old, h...), now); len(h) > 0 {
			st.history[id] = h
		}
	}
}

// readMissing loads the last 7 days of accounts that came without history in
// memory. Such an account is new, or it left the core's list, which made
// recordHistory forget it, and is back.
func readMissing(now time.Time) {
	historyFiles.Lock()
	defer historyFiles.Unlock()
	st.Lock()
	db, missing := st.historyDB, st.historyMissing
	st.Unlock()
	if db == nil {
		return
	}
	saved := map[string][]sample{}
	var err error
	for _, id := range missing {
		if err = loadSamples(db, saved, "account = ? AND at >= ?", id, now.Add(-historySpan).Unix()); err != nil {
			break
		}
	}
	st.Lock()
	defer st.Unlock()
	if err != nil {
		historyFailed(err)
		return
	}
	st.historyMissing = st.historyMissing[len(missing):]
	addHistory(saved, now)
}

func noDatabase(js string) error {
	return fmt.Errorf("%w, so only the last 7 days are kept, in %s. Install SQLite (libsqlite3) and restart the core", errNoSQLite, js)
}

// importHistory adds the samples the database doesn't have.
func importHistory(db *sqliteDB, old map[string][]sample) error {
	var rows []storedSample
	for id, h := range old {
		for _, s := range h {
			rows = append(rows, storedSample{account: id, sample: s})
		}
	}
	return insertSamples(db, "IGNORE", rows)
}

// insertSamples writes rows in one transaction. When the database already has
// an account's sample for that second, conflict says which one stays: IGNORE
// or REPLACE.
func insertSamples(db *sqliteDB, conflict string, rows []storedSample) error {
	if len(rows) == 0 {
		return nil
	}
	return db.transaction(func() error {
		insert, err := db.prepare("INSERT OR " + conflict + " INTO samples (account, at, week, week_resets_at, short, short_resets_at, week_read_at) VALUES (?, ?, ?, ?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer insert.close()
		for _, r := range rows {
			if err := insert.run(r.account, r.at.Unix(), percentOrNil(r.week), unixOrNil(r.weekResetAt), percentOrNil(r.short), unixOrNil(r.shortResetAt), unixOrNil(r.weekReadAt)); err != nil {
				return err
			}
		}
		return nil
	})
}

func unixOrNil(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.Unix()
}

func textOrNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// loadHistory reads a JSON history file. A missing file is an empty history.
func loadHistory(path string) (map[string][]sample, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Accounts map[string][][]*float64 `json:"accounts"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	out := make(map[string][]sample, len(f.Accounts))
	for id, rows := range f.Accounts {
		var h []sample
		for _, r := range rows {
			if len(r) == 3 && r[0] != nil {
				h = append(h, sample{at: time.Unix(int64(*r[0]), 0), week: orUnknown(r[1]), short: orUnknown(r[2])})
			}
		}
		sort.SliceStable(h, func(i, j int) bool { return h[i].at.Before(h[j].at) })
		out[id] = h
	}
	return out, nil
}

func orUnknown(v *float64) float64 {
	if v == nil || *v < 0 {
		return -1
	}
	return *v
}

// saveAll does the disk work that follows a poll. It runs in a goroutine of
// its own, where a panic would take down the proxy, so it catches its own.
func saveAll(now time.Time) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "bestbefore panic while saving history: %v\n", r)
		}
	}()
	st.Lock()
	changed := st.historyChanged
	st.historyChanged = false
	st.Unlock()
	if changed {
		saveHistory()
	}
	readMissing(now)
	saveDecisions()
	readExpired(now)
}

// saveHistory writes the samples that are new since the last write. saveAll
// calls it when there are some, and closeHistory calls it once more. Samples
// the database can't take stay in memory for the next call, which also tries
// again to open a database that wouldn't open. Once the history is closed it
// writes nothing: without SQLite it would replace the JSON file that a newer
// version of the plugin keeps by then.
func saveHistory() {
	historyFiles.Lock()
	defer historyFiles.Unlock()
	st.Lock()
	open, path, retry := st.historyOpen, st.historyPath, st.historyDB == nil
	st.Unlock()
	if !open {
		return
	}
	if path != "" && retry && hasSQLite() {
		readHistory(path, time.Now())
	}
	st.Lock()
	db, rows := st.historyDB, st.historyNew
	if path != "" && db == nil && hasSQLite() {
		st.Unlock()
		return // readHistory reported why, and the samples wait in memory
	}
	st.historyNew = nil
	accounts := make(map[string][][]any, len(st.history))
	for id := range st.history {
		if h := historyOf(id); h != nil {
			accounts[id] = h
		}
	}
	st.Unlock()
	if path == "" {
		return
	}
	var err error
	if db != nil {
		err = insertSamples(db, "REPLACE", rows)
	} else {
		_, js := historyPaths(path)
		var raw []byte
		if raw, err = json.Marshal(map[string]any{"accounts": accounts}); err == nil {
			err = replaceFile(js, raw)
		}
		if err == nil {
			err = noDatabase(js)
		}
	}
	st.Lock()
	defer st.Unlock()
	st.historyErr = ""
	if err != nil {
		st.historyErr = err.Error()
		if db != nil {
			st.historyNew = append(rows, st.historyNew...)
		}
		return
	}
	for _, r := range rows {
		if at := r.at.Unix(); st.historySince == 0 || at < st.historySince {
			st.historySince = at
		}
		if !r.weekResetAt.IsZero() && r.weekResetAt.Before(st.expiredDue) {
			st.expiredDue = r.weekResetAt
		}
	}
}

// historyFailed shows err on the status page until the next saveAll, which
// tries again. The caller holds st.
func historyFailed(err error) {
	st.historyErr, st.historyChanged = err.Error(), true
}

// keepDecision queues a decision for the database. The core is waiting for
// the answer, so this only appends to a list. Without a database, or with
// too many decisions waiting for it, this one is dropped. The caller holds
// st.
func keepDecision(now time.Time, cands []candidate, picked string) {
	if st.historyDB == nil || len(st.decisionsNew) >= maxWaitingDecisions {
		return
	}
	d := storedDecision{at: now, cands: cands, picked: picked, week: -1}
	if st.snap != nil {
		if st.snap.routing.read {
			d.strategy = st.snap.routing.strategy
		}
		if a, ok := st.snap.accounts[picked]; ok {
			d.week, d.weekResetAt = usedAt(a.week, now), resetOf(a.week, now)
		}
	}
	st.decisionsNew = append(st.decisionsNew, d)
}

// saveDecisions writes the waiting decisions. The ones the database can't
// take wait for the next call, as long as there is room.
func saveDecisions() {
	historyFiles.Lock()
	defer historyFiles.Unlock()
	st.Lock()
	db, rows := st.historyDB, st.decisionsNew
	st.decisionsNew = nil
	st.Unlock()
	if db == nil || len(rows) == 0 {
		return
	}
	if err := insertDecisions(db, rows); err != nil {
		st.Lock()
		defer st.Unlock()
		rows = append(rows, st.decisionsNew...)
		st.decisionsNew = rows[:min(len(rows), maxWaitingDecisions)]
		historyFailed(err)
	}
}

func insertDecisions(db *sqliteDB, rows []storedDecision) error {
	return db.transaction(func() error {
		insert, err := db.prepare("INSERT INTO decisions (at, provider, picked, core_pick, week, week_resets_at, candidates, priorities, strategy) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer insert.close()
		for _, d := range rows {
			ids, priorities, offered, provider := []string{}, []int{}, map[string]bool{}, ""
			for _, c := range d.cands {
				ids, priorities, offered[c.Provider] = append(ids, c.ID), append(priorities, c.Priority), true
				if c.ID == d.picked {
					provider = c.Provider
				}
			}
			if d.picked == "" {
				provider = joinKeys(offered)
			}
			idList, err := json.Marshal(ids)
			if err != nil {
				return err
			}
			priorityList, err := json.Marshal(priorities)
			if err != nil {
				return err
			}
			if err := insert.run(d.at.Unix(), provider, textOrNil(d.picked), textOrNil(corePick(d.cands, d.strategy)), percentOrNil(d.week), unixOrNil(d.weekResetAt), string(idList), string(priorityList), textOrNil(d.strategy)); err != nil {
				return err
			}
		}
		return nil
	})
}

// loadDecisions reads the last decisions for the status page, newest first.
// The database has neither their reasons nor the accounts' labels.
func loadDecisions(db *sqliteDB) ([]decision, error) {
	var out []decision
	err := db.query("SELECT at, provider, COALESCE(picked, ''), candidates FROM decisions ORDER BY at DESC, rowid DESC LIMIT ?", func(r sqliteRow) {
		d := decision{At: time.Unix(r.int(0), 0), Providers: r.text(1), Chosen: r.text(2), Candidates: []string{}}
		_ = json.Unmarshal([]byte(r.text(3)), &d.Candidates)
		out = append(out, d)
	}, int64(maxDecisions))
	return out, err
}

// addDecisions puts stored decisions behind the ones in memory. The database
// can have those too, so it takes only what is older. The caller holds st.
func addDecisions(stored []decision) {
	if n := len(st.decisions); n > 0 {
		oldest := st.decisions[n-1].At.Unix()
		stored = slices.DeleteFunc(stored, func(d decision) bool { return d.At.Unix() >= oldest })
	}
	all := slices.Concat(st.decisions, stored)
	st.decisions = all[:min(len(all), maxDecisions)]
}

// ---------- quota that expired unused ----------

const (
	expiredSpan  = 8 * 7 * 24 * time.Hour // how far back the report goes
	expiredStale = 6 * time.Hour          // a last reading further than this from the reset is stale
	// weekLongest is the most a weekly window can last, so older samples can't
	// belong to a week that ends now.
	weekLongest = 8 * 24 * time.Hour
	// resetDrift is how far apart, in seconds, two reset times of one window can
	// be, because providers move them by a few minutes between readings.
	resetDrift = int64(time.Hour / time.Second)
)

// expiredView lists the weeks that ended, newest first.
type expiredView struct {
	Since time.Time     `json:"since,omitzero"` // the first reading with a reset time
	Weeks []expiredWeek `json:"weeks"`

	spreads []spread // around the weekly forecast, see misses
}

type expiredWeek struct {
	Account       string    `json:"account"`
	Label         string    `json:"label"`
	Provider      string    `json:"provider"` // empty for an account the core no longer lists
	ResetAt       time.Time `json:"reset_at"`
	UsedPercent   float64   `json:"used_percent"`
	UnusedPercent float64   `json:"unused_percent"`
	ReadAt        time.Time `json:"read_at"` // when the provider reported the use
	Stale         bool      `json:"stale"`   // use between ReadAt and ResetAt is unknown
}

// readExpired rereads the ended weeks from the database when one has ended
// since the last time. While samples still wait to be written the database
// may lack a week's last reading, so it leaves the list as it is.
func readExpired(now time.Time) {
	historyFiles.Lock()
	defer historyFiles.Unlock()
	st.Lock()
	db, due := st.historyDB, len(st.historyNew) == 0 && !now.Before(st.expiredDue)
	st.Unlock()
	if db == nil || !due {
		return
	}
	v, next, err := loadExpired(db, now)
	st.Lock()
	defer st.Unlock()
	if err != nil {
		historyFailed(err)
		return
	}
	st.expired, st.expiredDue = v, next
}

// windowRun is one window of an account, weekly or 5-hour, as its samples show
// it. Times are in unix seconds, as in the database.
type windowRun struct {
	length int64
	reset  int64   // as the latest sample has it; 0 before the first one with a reset time
	seen   int64   // the last sample while it ran
	used   float64 // the last known use; negative when there is none
	readAt int64
	gone   bool // refilled before the reset, with no window running since
}

func newRun(length time.Duration) windowRun {
	return windowRun{length: int64(length / time.Second), used: -1}
}

// next goes on to the account's next sample, whose reset is 0 when no window
// runs. If that sample shows a new window, next returns the old one and when
// the new one began.
func (w *windowRun) next(at, reset, readAt int64, used float64) (old windowRun, began int64) {
	switch {
	case reset != 0:
		if w.reset == 0 || max(reset-w.reset, w.reset-reset) > resetDrift {
			began = min(at, reset-w.length)
			old, *w = *w, windowRun{length: w.length, used: -1}
		}
		w.reset, w.gone = reset, false
	case w.reset == 0 || w.gone || at >= w.reset:
		return // without a reset time, and no known window is running
	case used == 0 && w.used > 0 || used >= 0 && used <= w.used-refillDrop:
		w.gone = true
		return
	}
	w.seen = at
	if used >= 0 {
		w.used, w.readAt = used, readAt
	}
	return
}

// ranOut reports whether the window lasted until its reset, given when the
// next one began. One that began earlier cut it short.
func (w windowRun) ranOut(began int64) bool {
	return w.reset != 0 && !w.gone && began >= w.reset-resetDrift
}

// expired is a week that ran out, with the use at its last reading.
func (w windowRun) expired(account string) expiredWeek {
	return expiredWeek{
		Account: account, ResetAt: time.Unix(w.reset, 0), ReadAt: time.Unix(w.readAt, 0),
		Stale:       w.reset-w.readAt > int64(expiredStale/time.Second),
		UsedPercent: w.used, UnusedPercent: math.Round(max(0, 100-w.used)*10) / 10,
	}
}

// loadExpired finds the weeks that ended and the use at the last reading of
// each, and how far off the forecast was in them. It also returns when the
// next running week ends.
func loadExpired(db *sqliteDB, now time.Time) (*expiredView, time.Time, error) {
	v := &expiredView{Weeks: []expiredWeek{}}
	next := now.Add(weekLength) // saveHistory brings this forward for a week that starts later
	account, w := "", newRun(weekLength)
	var h []sample // the account's, up to the row being read
	var off misses
	end := func(w windowRun, began int64) {
		switch reset := time.Unix(w.reset, 0); {
		case !w.ranOut(began) || w.used < 0:
		case reset.After(now):
			if reset.Before(next) {
				next = reset
			}
		default:
			e := w.expired(account)
			v.Weeks = append(v.Weeks, e)
			if !e.Stale && now.Sub(reset) <= expiredSpan { // the readings of an earlier week aren't all here
				off.add(w, h)
			}
		}
	}
	err := db.query("SELECT account, at, COALESCE(week_resets_at, 0), MIN(at, COALESCE(week_read_at, at)), COALESCE(week, -1) FROM samples WHERE at >= ? ORDER BY account, at", func(r sqliteRow) {
		if id := r.text(0); id != account {
			end(w, w.reset)
			account, w, h = id, newRun(weekLength), h[:0]
		}
		end(w.next(r.int(1), r.int(2), r.int(3), r.float(4)))
		h = addSample(h, sample{at: time.Unix(r.int(1), 0), week: r.float(4)})
	}, now.Add(-expiredSpan-weekLongest).Unix())
	if err != nil {
		return nil, time.Time{}, err
	}
	end(w, w.reset)
	v.spreads = off.spreads()
	sort.SliceStable(v.Weeks, func(i, j int) bool { return v.Weeks[i].ResetAt.After(v.Weeks[j].ResetAt) })
	err = db.query("SELECT at FROM samples WHERE week_resets_at IS NOT NULL ORDER BY at LIMIT 1", func(r sqliteRow) { v.Since = time.Unix(r.int(0), 0) })
	return v, next, err
}

// viewExpired is the list for the report, with each account's current label
// and provider, or nil before the first read. The caller holds st and has
// checked that there is a snapshot.
func viewExpired(now time.Time) *expiredView {
	if st.expired == nil {
		return nil
	}
	v := &expiredView{Since: st.expired.Since, Weeks: []expiredWeek{}}
	for _, w := range st.expired.Weeks {
		if now.Sub(w.ResetAt) > expiredSpan {
			break
		}
		w.Label = w.Account
		if a, ok := st.snap.accounts[w.Account]; ok {
			w.Label, w.Provider = a.label, a.provider
		}
		v.Weeks = append(v.Weeks, w)
	}
	return v
}

// replaceFile writes a temporary file beside path and renames it over path,
// so a crash leaves the old file or the new one.
func replaceFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	err := os.WriteFile(tmp, raw, 0o600)
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}
