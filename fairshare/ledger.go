package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	window5h  = 5 * time.Hour
	window24h = 24 * time.Hour
	window7d  = 7 * 24 * time.Hour
)

// event is one finished model call. Cost is US dollars.
type event struct {
	T        int64   `json:"t"` // unix milliseconds
	User     string  `json:"u"` // empty for a key that isn't on the people list
	Model    string  `json:"m"`
	Cost     float64 `json:"c"`
	In       int64   `json:"in,omitempty"`
	Out      int64   `json:"out,omitempty"`
	CR       int64   `json:"cr,omitempty"`
	CW       int64   `json:"cw,omitempty"`
	CW1h     int64   `json:"cw1h,omitempty"` // the part of CW that lasts an hour
	Provider string  `json:"p,omitempty"`
	Account  string  `json:"a,omitempty"` // the core's ID for the account that answered
}

// ledger keeps every event in a SQLite database and the last 7 days, which
// the limits and the page need, in memory. Nothing is ever deleted from the
// database.
//
// The lines file is where versions before 0.17.0 kept their events. Loading
// copies it into the database. An event goes there only when the database
// can't take it, so the next load picks it up.
type ledger struct {
	path   string // data_file
	file   string // the database's
	lines  string
	db     *sqliteDB // nil without a SQLite library, and once closed
	insert *sqliteStmt
	hour   string // SQL for the hour column, 0 if the table couldn't get it
	closed bool
	events map[string][]event // by user name, oldest first
	since  int64              // unix milliseconds, when it started to get every key's requests
	month  monthCost

	// added is when each name on the people list was last added to it, in unix
	// milliseconds. It is 0 for those who were on it when 0.20.0 first ran, and
	// nil before that.
	added    map[string]int64
	unsaved  bool // whether saving added failed
	badMarks bool // whether the database can't keep times

	// first is when the first request under each name finished, in unix
	// milliseconds. It covers the whole database once learnNames has read it.
	first   map[string]int64
	learned bool

	refused *refusals
}

const ledgerSchema = `
CREATE TABLE IF NOT EXISTS requests (
	id INTEGER PRIMARY KEY,
	at INTEGER NOT NULL, -- unix milliseconds
	person TEXT NOT NULL,
	model TEXT NOT NULL,
	cost REAL NOT NULL, -- US dollars
	input INTEGER NOT NULL, -- tokens, without cache reads and writes
	output INTEGER NOT NULL,
	cache_read INTEGER NOT NULL,
	cache_write INTEGER NOT NULL,
	provider TEXT NOT NULL, -- empty for requests before 0.17.0
	account TEXT NOT NULL, -- the same
	cache_write_1h INTEGER -- the part of cache_write that lasts an hour; null for requests before 0.20.0
);
CREATE INDEX IF NOT EXISTS requests_at ON requests (at);`

// requestColumns are in every version's table. hourColumn came with 0.20.0.
const (
	requestColumns = "at, person, model, cost, input, output, cache_read, cache_write, provider, account"
	hourColumn     = "cache_write_1h"
)

// addHourColumn adds hourColumn to a table from an older version. Its rows stay
// as they are, with a null there. The older version can still use the table.
func addHourColumn(db *sqliteDB) error {
	has := false
	err := db.query("PRAGMA table_info(requests)", func(r sqliteRow) { has = has || r.text(1) == hourColumn })
	if err != nil || has {
		return err
	}
	return db.exec("ALTER TABLE requests ADD COLUMN " + hourColumn + " INTEGER")
}

// ledgerFiles are the database and the lines file for a data_file, which
// names either one.
func ledgerFiles(dataFile string) (db, lines string) {
	ext := filepath.Ext(dataFile)
	base := strings.TrimSuffix(dataFile, ext)
	switch strings.ToLower(ext) {
	case ".db", ".sqlite", ".sqlite3":
		return dataFile, base + ".jsonl"
	}
	return base + ".db", dataFile
}

func loadLedger(path string, now time.Time) (*ledger, error) {
	dbPath, lines := ledgerFiles(path)
	l := &ledger{path: path, file: dbPath, lines: lines, hour: hourColumn, since: now.UnixMilli(), first: map[string]int64{}}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("fairshare: create data folder: %w", err)
	}
	old, people, err := readLines(lines)
	if err != nil {
		return nil, fmt.Errorf("fairshare: read usage file: %w", err)
	}
	cutoff := now.Add(-window7d).UnixMilli()
	l.db, err = sqliteStore(dbPath, ledgerSchema, func(db *sqliteDB) error {
		// The limits work without the column, so a full disk must not stop the
		// plugin.
		if err := addHourColumn(db); err != nil {
			fmt.Fprintf(os.Stderr, "fairshare: add a column to the usage database: %v. Requests go to %s until the next start\n", err, lines)
			l.hour = "0"
		}
		if err := importEvents(db, old); err != nil {
			return err
		}
		l.events = map[string][]event{}
		return db.query("SELECT "+requestColumns+", "+l.hour+" FROM requests WHERE at >= ? ORDER BY at, id", func(r sqliteRow) {
			e := eventOf(r)
			l.events[e.User] = append(l.events[e.User], e)
		}, cutoff)
	})
	if errors.Is(err, errNoSQLite) {
		fmt.Fprintf(os.Stderr, "fairshare: %v, so usage goes to %s\n", err, lines)
		l.events = map[string][]event{}
		for _, e := range old {
			if e.T >= cutoff {
				l.events[e.User] = append(l.events[e.User], e)
			}
		}
		for _, evs := range l.events {
			sort.SliceStable(evs, func(i, j int) bool { return evs[i].T < evs[j].T })
		}
		l.added = people
		l.refused = newRefusals(false, now)
		return l, nil
	}
	if err != nil {
		return nil, fmt.Errorf("fairshare: open usage database: %w", err)
	}
	l.refused = newRefusals(true, now)
	if l.hour == hourColumn {
		if l.insert, err = l.db.prepare(insertRequest); err != nil {
			l.db.close()
			return nil, fmt.Errorf("fairshare: open usage database: %w", err)
		}
	}
	// The limits work without this, so a full disk must not stop the plugin.
	err = l.keepSince()
	if err == nil {
		err = l.loadPeople()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "fairshare: keep times in the usage database: %v. The next start tries again\n", err)
		l.badMarks = true
	}
	if l.added == nil {
		l.added = people
	}
	return l, nil
}

// keepSince saves l.since in the database the first time, and reads the saved
// time on later starts. Versions up to 0.17.0 recorded only people's requests.
func (l *ledger) keepSince() error {
	if err := l.db.exec("CREATE TABLE IF NOT EXISTS marks (name TEXT PRIMARY KEY, at INTEGER NOT NULL)"); err != nil {
		return err
	}
	var saved int64
	read := func() error {
		return l.db.query("SELECT at FROM marks WHERE name = 'every_key'", func(r sqliteRow) { saved = r.int(0) })
	}
	err := read()
	if err == nil && saved == 0 {
		err = l.db.query("INSERT OR IGNORE INTO marks (name, at) VALUES ('every_key', ?)", func(sqliteRow) {}, l.since)
		if err == nil {
			err = read()
		}
	}
	if err == nil {
		l.since = saved
	}
	return err
}

// peopleLine keeps ledger.added in the lines file. It has no time, so older
// versions skip it.
type peopleLine struct {
	People map[string]int64 `json:"people,omitempty"`
}

// loadPeople reads the times savePeople saved. Without any, added stays nil.
func (l *ledger) loadPeople() error {
	return l.db.query("SELECT name, at FROM marks WHERE name = 'people' OR name LIKE 'person:%'", func(r sqliteRow) {
		if l.added == nil {
			l.added = map[string]int64{}
		}
		if name, ok := strings.CutPrefix(r.text(0), "person:"); ok {
			l.added[name] = r.int(1)
		}
	})
}

// savePeople saves added in the marks table, or in the lines file without a
// SQLite library. The people mark says that the list was saved, even an empty
// one.
func (l *ledger) savePeople(now time.Time) error {
	if l.db == nil {
		return l.appendLine(peopleLine{l.added})
	}
	return l.db.transaction(func() error {
		if err := l.db.exec("DELETE FROM marks WHERE name LIKE 'person:%'"); err != nil {
			return err
		}
		insert, err := l.db.prepare("INSERT OR IGNORE INTO marks (name, at) VALUES (?, ?)")
		if err != nil {
			return err
		}
		defer insert.close()
		err = insert.run("people", now.UnixMilli())
		for name, at := range l.added {
			if err == nil {
				err = insert.run("person:"+name, at)
			}
		}
		return err
	})
}

// setPeople follows the people list. The database knows people by name only, so
// a new person would get the requests of someone who had the name before.
// Whoever was on the list when 0.20.0 first ran keeps theirs. A name added
// later starts anew: its limits and reports begin at that moment.
func (l *ledger) setPeople(users []*user, now time.Time) {
	added := make(map[string]int64, len(users))
	for _, u := range users {
		at, ok := l.added[u.Name]
		if !ok && l.added != nil {
			at = now.UnixMilli()
			// The clock may have been ahead when someone else had the name.
			if evs := l.events[u.Name]; len(evs) > 0 {
				at = max(at, evs[len(evs)-1].T)
			}
		}
		added[u.Name] = at
	}
	save := l.added == nil || l.unsaved || !maps.Equal(l.added, added)
	l.added = added
	for name := range added {
		l.part(name)
	}
	if !save || l.badMarks {
		return
	}
	err := l.savePeople(now)
	if l.unsaved = err != nil; l.unsaved {
		fmt.Fprintf(os.Stderr, "fairshare: save when people were added: %v. The next change of the config tries again\n", err)
	}
}

// earlier is the name for what someone else did under a name before it was last
// added to the people list. Nobody on the list can have it, because names have
// no spaces.
func earlier(name string) string { return name + " " }

// currentName is the name that an earlier name belongs to. It leaves other
// names as they are.
func currentName(name string) string { return strings.TrimSuffix(name, " ") }

// part moves the events from before a name was last added to its earlier name.
func (l *ledger) part(name string) {
	if at, ok := l.first[name]; ok && at <= l.added[name] {
		delete(l.first, name)
		l.sent(earlier(name), at)
	}
	evs := l.events[name]
	i := sort.Search(len(evs), func(i int) bool { return evs[i].T > l.added[name] })
	if i == 0 {
		return
	}
	l.events[earlier(name)] = append(l.events[earlier(name)], evs[:i]...)
	if l.events[name] = evs[i:]; i == len(evs) {
		delete(l.events, name)
	}
}

const insertRequest = "INSERT INTO requests (" + requestColumns + ", " + hourColumn + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

func (e event) row() []any {
	return []any{e.T, e.User, e.Model, e.Cost, e.In, e.Out, e.CR, e.CW, e.Provider, e.Account, e.CW1h}
}

// eventOf reads requestColumns and hourColumn.
func eventOf(r sqliteRow) event {
	return event{T: r.int(0), User: r.text(1), Model: r.text(2), Cost: r.float(3), In: r.int(4), Out: r.int(5),
		CR: r.int(6), CW: r.int(7), Provider: r.text(8), Account: r.text(9), CW1h: r.int(10)}
}

// readLines reads the events in a lines file and the last people line, if it
// has one. It skips lines cut short by a crash. A missing file has no events.
func readLines(path string) (evs []event, people map[string]int64, err error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var line struct {
			event
			peopleLine
		}
		if json.Unmarshal(sc.Bytes(), &line) != nil {
			continue
		}
		if line.T > 0 {
			evs = append(evs, line.event)
		} else if line.People != nil {
			people = line.People
		}
	}
	return evs, people, sc.Err()
}

// importEvents adds the events the database doesn't have. It counts equal
// events, so two identical requests both stay, and importing the same file on
// every load adds nothing. CW1h doesn't count, because a version before 0.20.0
// may have imported the event without it.
func importEvents(db *sqliteDB, evs []event) error {
	if len(evs) == 0 {
		return nil
	}
	from, to := evs[0].T, evs[0].T
	for _, e := range evs {
		from, to = min(from, e.T), max(to, e.T)
	}
	return db.transaction(func() error {
		have := map[event]int{}
		err := db.query("SELECT "+requestColumns+", 0 FROM requests WHERE at BETWEEN ? AND ?", func(r sqliteRow) {
			have[eventOf(r)]++
		}, from, to)
		if err != nil {
			return err
		}
		var missing []event
		for _, e := range evs {
			known := e
			known.CW1h = 0
			if have[known] > 0 {
				have[known]--
				continue
			}
			missing = append(missing, e)
		}
		if len(missing) == 0 {
			return nil
		}
		insert, err := db.prepare(insertRequest)
		if err != nil {
			return err
		}
		defer insert.close()
		for _, e := range missing {
			if err := insert.run(e.row()...); err != nil {
				return err
			}
		}
		return nil
	})
}

// sent keeps the time of a request if it is the first under that name.
func (l *ledger) sent(name string, at int64) {
	if first, ok := l.first[name]; !ok || at < first {
		l.first[name] = at
	}
}

// firstRequest is when the first request under any of these names finished, in
// unix milliseconds. It is 0 if there is none, and nil if the database couldn't
// be read. Without a database only the last 7 days are left.
func (l *ledger) firstRequest(names ...string) *int64 {
	if l.db != nil && !l.learned {
		return nil
	}
	var first int64
	for _, name := range names {
		at := l.first[name]
		if evs := l.events[name]; l.db == nil {
			at = 0
			if len(evs) > 0 {
				at = evs[0].T
			}
		}
		if at > 0 && (first == 0 || at < first) {
			first = at
		}
	}
	return &first
}

// names are all names with a request, earlier ones and the empty one included.
func (l *ledger) names() []string {
	if l.db == nil {
		return slices.Collect(maps.Keys(l.events))
	}
	return slices.Collect(maps.Keys(l.first))
}

func (l *ledger) add(e event, now time.Time) error {
	l.sent(e.User, e.T)
	evs := append(l.events[e.User], e)
	if n := len(evs); n > 1 && evs[n-1].T < evs[n-2].T {
		// In a new list, because a history read may be using this one.
		evs = slices.Clone(evs)
		sort.SliceStable(evs, func(i, j int) bool { return evs[i].T < evs[j].T })
	}
	l.events[e.User] = evs
	l.forget(now)
	if l.insert != nil {
		err := l.insert.run(e.row()...)
		if err == nil {
			return nil
		}
		fmt.Fprintf(os.Stderr, "fairshare: write usage database: %v. The request goes to %s until the next start\n", err, l.lines)
	}
	return l.appendLine(e)
}

func (l *ledger) appendLine(v any) error {
	line, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(l.lines, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("fairshare: append usage: %w", err)
	}
	_, werr := f.Write(append(line, '\n'))
	cerr := f.Close()
	if werr != nil {
		return fmt.Errorf("fairshare: append usage: %w", werr)
	}
	return cerr
}

// close closes the database. A late event still reaches the lines file.
func (l *ledger) close() {
	if l == nil || l.closed {
		return
	}
	l.closed = true
	if l.refused.timer != nil {
		l.refused.timer.Stop()
		l.refused.timer = nil
	}
	if l.insert != nil {
		l.insert.close()
		l.insert = nil
	}
	if l.db != nil {
		l.db.close()
		l.db = nil
	}
}

// forget drops events older than 7 days from memory. They stay in the
// database.
func (l *ledger) forget(now time.Time) {
	cutoff := now.Add(-window7d).UnixMilli()
	for name, evs := range l.events {
		i := sort.Search(len(evs), func(i int) bool { return evs[i].T >= cutoff })
		if i == len(evs) {
			delete(l.events, name)
		} else if i > 0 {
			l.events[name] = append([]event(nil), evs[i:]...)
		}
	}
}

// window returns the events in (now-duration, now]. An event can arrive
// between taking the report timestamp and acquiring the lock.
func (l *ledger) window(name string, duration time.Duration, now time.Time) []event {
	return between(l.events[name], now.Add(-duration).UnixMilli(), now.UnixMilli())
}

// between returns the events in (from, to] of a list in time order.
func between(evs []event, from, to int64) []event {
	i := sort.Search(len(evs), func(i int) bool { return evs[i].T > from })
	j := sort.Search(len(evs), func(i int) bool { return evs[i].T > to })
	return evs[i:max(i, j)]
}

// spend sums a person's cost and request count over the window ending now.
func (l *ledger) spend(name string, window time.Duration, now time.Time) (cost float64, requests int) {
	return l.spendOn(name, window, now, nil)
}

// spendOn is spend for the models match accepts. A nil match takes every model.
func (l *ledger) spendOn(name string, window time.Duration, now time.Time, match func(string) bool) (cost float64, requests int) {
	for _, e := range l.window(name, window, now) {
		if match == nil || match(e.Model) {
			cost += e.Cost
			requests++
		}
	}
	return cost, requests
}

// hourlyRate counts the last hour only while the person is still spending.
func (l *ledger) hourlyRate(name string, now time.Time) float64 {
	evs := l.window(name, time.Hour, now)
	idle := now.Add(-15 * time.Minute).UnixMilli()
	var rate float64
	for i := len(evs) - 1; i >= 0; i-- {
		if rate == 0 && evs[i].T <= idle {
			return 0
		}
		rate += evs[i].Cost
	}
	return rate
}

// projected5h returns the first millisecond at the limit, or zero.
// Between expirations only projected spend grows. A hit at the exact
// expiry does not count because the old cost has already left the window.
func (l *ledger) projected5h(name string, now time.Time, spend, limit, rate float64) int64 {
	if rate <= 0 || limit <= 0 || spend >= limit {
		return 0
	}
	from := now.Add(-window5h).UnixMilli()
	for _, e := range l.window(name, window5h, now) {
		delay := math.Ceil((limit - spend) * float64(time.Hour.Milliseconds()) / rate)
		if delay < float64(e.T-from) {
			return now.UnixMilli() + int64(delay)
		}
		spend -= e.Cost
	}
	// After the last expiry, only projected spend remains. It stops
	// growing at five hours, even if the person keeps spending.
	if rate*window5h.Hours() >= limit {
		return now.UnixMilli() + int64(math.Ceil(limit*float64(time.Hour.Milliseconds())/rate))
	}
	return 0
}

const bucketWidth = 10 * time.Minute

type bucket struct {
	Cost     float64 `json:"cost"`
	Requests int     `json:"requests"`
}

// seriesEnd is the end of the newest bucket: now rounded up to a whole
// bucket of Unix time, so buckets sit on the clock (:00, :10, ...) and keep
// their contents between refreshes. The newest bucket is still filling.
func seriesEnd(now time.Time) int64 {
	w := bucketWidth.Milliseconds()
	return (now.UnixMilli() + w - 1) / w * w
}

// series counts the same events as spend over 5 hours, (now-5h, now], in
// clock-aligned buckets ending at seriesEnd. One bucket more than 5 hours
// holds so that the whole window fits, so the oldest bucket is partial.
// All users share one end time, so clients can add buckets by index.
func (l *ledger) series(name string, now time.Time) []bucket {
	bins := make([]bucket, window5h/bucketWidth+1)
	evs := l.events[name]
	from, to, end := now.Add(-window5h).UnixMilli(), now.UnixMilli(), seriesEnd(now)
	for i := len(evs) - 1; i >= 0; i-- {
		e := evs[i]
		if e.T <= from {
			break
		}
		if e.T > to {
			continue
		}
		b := &bins[len(bins)-1-int((end-e.T)/bucketWidth.Milliseconds())]
		b.Cost += e.Cost
		b.Requests++
	}
	return bins
}

const quarter = 15 * time.Minute

// quarters splits the last day at quarter hours so browsers can group
// costs and request counts by local hour even at UTC+5:45.
func (l *ledger) quarters(name string, now time.Time) (costs []float64, requests []int) {
	return l.split(name, window24h, quarter, now)
}

// split divides the span ending now at whole multiples of width in Unix time,
// oldest first. Like series, each bucket excludes its start and includes its
// end. The first and last share one width.
func (l *ledger) split(name string, span, width time.Duration, now time.Time) (costs []float64, requests []int) {
	costs = make([]float64, span/width+1)
	requests = make([]int, len(costs))
	last := (now.UnixMilli() - 1) / width.Milliseconds()
	for _, e := range l.window(name, span, now) {
		b := len(costs) - 1 - int(last-(e.T-1)/width.Milliseconds())
		costs[b] += e.Cost
		requests[b]++
	}
	return costs, requests
}

// rolling5h is what the 5-hour limit counted at the end of each of the last
// day's quarters. The last value is the spend in the window ending now.
func (l *ledger) rolling5h(name string, now time.Time) []float64 {
	out := make([]float64, window24h/quarter+1)
	evs := l.window(name, window24h+window5h, now)
	width := quarter.Milliseconds()
	last := (now.UnixMilli() - 1) / width
	for i := range out {
		end := min((last-int64(len(out)-1-i)+1)*width, now.UnixMilli())
		for _, e := range between(evs, end-window5h.Milliseconds(), end) {
			out[i] += e.Cost
		}
	}
	return out
}

// modelUse adds up the requests to one model.
type modelUse struct {
	cost            float64
	requests        int
	in, read, write int64 // tokens: input, cache reads and cache writes
	write1h         int64 // the cache writes that last an hour
	first           int64 // when the oldest request finished, in unix milliseconds
}

// perModel adds up each model's requests over the window, for the people match
// accepts. A nil match takes every request, with or without a person.
func (l *ledger) perModel(window time.Duration, now time.Time, match func(person string) bool) map[string]modelUse {
	out := map[string]modelUse{}
	for name := range l.events {
		if match != nil && !match(name) {
			continue
		}
		for _, e := range l.window(name, window, now) {
			m := out[e.Model]
			if m.requests == 0 || e.T < m.first {
				m.first = e.T
			}
			m.cost += e.Cost
			m.requests++
			m.in += e.In
			m.read += e.CR
			m.write += e.CW
			m.write1h += e.CW1h
			out[e.Model] = m
		}
	}
	return out
}

const accountHours = 168

// accountCosts is what one account's requests cost in each of 168 hours,
// oldest first.
type accountCosts struct {
	ID       string    `json:"id"`
	Provider string    `json:"provider"`
	Costs1h  []float64 `json:"costs_1h"`
}

// perAccount splits each account's cost by UTC hour. The first hour starts at
// from. The last one is the current hour, which is still filling. Like split,
// each hour excludes its start and includes its end.
func (l *ledger) perAccount(now time.Time) (from int64, list []accountCosts) {
	hour := time.Hour.Milliseconds()
	first := (now.UnixMilli()-1)/hour - accountHours + 1
	costs, newest := map[string]*accountCosts{}, map[string]int64{}
	for name := range l.events {
		for _, e := range l.window(name, window7d, now) {
			i := (e.T-1)/hour - first
			if e.Account == "" || i < 0 {
				continue
			}
			a := costs[e.Account]
			if a == nil {
				a = &accountCosts{ID: e.Account, Costs1h: make([]float64, accountHours)}
				costs[e.Account] = a
			}
			if e.T >= newest[e.Account] {
				newest[e.Account], a.Provider = e.T, e.Provider
			}
			a.Costs1h[i] += e.Cost
		}
	}
	list = make([]accountCosts, 0, len(costs))
	for _, a := range costs {
		list = append(list, *a)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return first * hour, list
}

// monthCost is what the requests of the last 30 days cost. Its lock lets one
// report ask the database, and the others wait for that answer. Take it before
// st, never after.
type monthCost struct {
	sync.Mutex
	asked time.Time // when the database answered
	cost  float64
	from  int64 // when the first of them finished, 0 if there is nothing to report
}

// sumRequests is served by the requests_at index.
const sumRequests = "SELECT total(cost), min(at) FROM requests WHERE at > ? AND at <= ?"

// last30d asks the database at most once a minute. st must not be locked, and
// l can be nil.
func (l *ledger) last30d(now time.Time) (cost float64, from int64) {
	st.Lock()
	open := l != nil && l.db != nil
	st.Unlock()
	if !open {
		return 0, 0
	}
	m := &l.month
	m.Lock()
	defer m.Unlock()
	if age := now.Sub(m.asked); age >= 0 && age < time.Minute {
		return m.cost, m.from
	}
	m.asked, m.cost, m.from = now, 0, 0
	err := readFile(l.file, func(db *sqliteDB) error {
		return db.query(sumRequests, func(r sqliteRow) { m.cost, m.from = r.float(0), r.int(1) },
			now.Add(-30*window24h).UnixMilli(), now.UnixMilli())
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "fairshare: add up the last 30 days: %v\n", err)
		m.cost, m.from = 0, 0
	}
	return m.cost, m.from
}

// freesUpAt is when enough old usage of the models match accepts leaves the
// window for spend to drop below limit. A nil match takes every model.
func (l *ledger) freesUpAt(name string, window time.Duration, limit float64, now time.Time, match func(string) bool) time.Time {
	total, _ := l.spendOn(name, window, now, match)
	for _, e := range l.window(name, window, now) {
		if match != nil && !match(e.Model) {
			continue
		}
		total -= e.Cost
		if total < limit {
			return time.UnixMilli(e.T).Add(window)
		}
	}
	return now
}
