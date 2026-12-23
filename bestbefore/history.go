package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// The history in memory, which the status page draws, covers 7 days: one
// sample per historyStep for the last day, for the 5-hour charts, and the last
// sample in each historyCoarse span before that. The SQLite database that
// history_file names keeps every sample for good.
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
}

// historySchema's samples hold each account's use in percent. A null use
// means the provider didn't report the window.
const historySchema = `
CREATE TABLE IF NOT EXISTS samples (
	account TEXT NOT NULL, -- the core's ID for the account
	at INTEGER NOT NULL, -- unix seconds
	week REAL,
	week_resets_at INTEGER, -- unix seconds; null when no window is running
	short REAL, -- the 5-hour window
	short_resets_at INTEGER,
	PRIMARY KEY (account, at)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS samples_at ON samples (at);`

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
		if n == 0 || !sameStep(h[n-1], s) || h[n-1].week != s.week || h[n-1].short != s.short {
			st.historyNew = append(st.historyNew, storedSample{id, s, resetOf(a.week, now), resetOf(a.short, now)})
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
	historyFiles.Lock()
	defer historyFiles.Unlock()
	st.Lock()
	same := st.historyOpen && path == st.historyPath
	st.Unlock()
	if !same {
		closeHistoryDB()
		readHistory(path, now)
	}
}

// closeHistory writes what's left and closes the database.
func closeHistory() {
	saveHistory()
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
// last 7 days. Samples already in memory are newer, so the files only add what
// came before them. The caller holds historyFiles.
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
			if err := importHistory(db, old); err != nil {
				return err
			}
			saved = map[string][]sample{}
			return db.query("SELECT account, at, COALESCE(week, -1), COALESCE(short, -1) FROM samples WHERE at >= ? ORDER BY account, at", func(r sqliteRow) {
				id := r.text(0)
				saved[id] = addSample(saved[id], sample{at: time.Unix(r.int(1), 0), week: r.float(2), short: r.float(3)})
			}, now.Add(-historySpan).Unix())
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
	st.Lock()
	defer st.Unlock()
	st.historyOpen, st.historyPath, st.historyDB, st.historyErr = true, path, db, ""
	if err != nil {
		st.historyErr = err.Error()
	}
	if st.history == nil {
		st.history = map[string][]sample{}
	}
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
		insert, err := db.prepare("INSERT OR " + conflict + " INTO samples (account, at, week, week_resets_at, short, short_resets_at) VALUES (?, ?, ?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer insert.close()
		reset := func(t time.Time) any {
			if t.IsZero() {
				return nil
			}
			return t.Unix()
		}
		for _, r := range rows {
			if err := insert.run(r.account, r.at.Unix(), percentOrNil(r.week), reset(r.weekResetAt), percentOrNil(r.short), reset(r.shortResetAt)); err != nil {
				return err
			}
		}
		return nil
	})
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

// saveHistory writes the samples that are new since the last write. The poller
// calls it when there are some, and shutdown calls it once more. Samples the
// database can't take stay in memory for the next call, which also tries again
// to open a database that wouldn't open.
func saveHistory() {
	historyFiles.Lock()
	defer historyFiles.Unlock()
	st.Lock()
	path, retry := st.historyPath, st.historyOpen && st.historyDB == nil
	st.Unlock()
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
	}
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
