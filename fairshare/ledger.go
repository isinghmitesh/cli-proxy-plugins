package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	window5h  = 5 * time.Hour
	window24h = 24 * time.Hour
	window7d  = 7 * 24 * time.Hour
)

// event is one finished model call by a team member. Cost is US dollars.
type event struct {
	T        int64   `json:"t"` // unix milliseconds
	User     string  `json:"u"`
	Model    string  `json:"m"`
	Cost     float64 `json:"c"`
	In       int64   `json:"in,omitempty"`
	Out      int64   `json:"out,omitempty"`
	CR       int64   `json:"cr,omitempty"`
	CW       int64   `json:"cw,omitempty"`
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
	lines  string
	db     *sqliteDB // nil without a SQLite library, and once closed
	insert *sqliteStmt
	closed bool
	events map[string][]event // by user name, oldest first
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
	account TEXT NOT NULL -- the same
);
CREATE INDEX IF NOT EXISTS requests_at ON requests (at);`

const requestColumns = "at, person, model, cost, input, output, cache_read, cache_write, provider, account"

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
	l := &ledger{path: path, lines: lines}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("fairshare: create data folder: %w", err)
	}
	old, err := readLines(lines)
	if err != nil {
		return nil, fmt.Errorf("fairshare: read usage file: %w", err)
	}
	cutoff := now.Add(-window7d).UnixMilli()
	l.db, err = sqliteStore(dbPath, ledgerSchema, func(db *sqliteDB) error {
		if err := importEvents(db, old); err != nil {
			return err
		}
		l.events = map[string][]event{}
		return db.query("SELECT "+requestColumns+" FROM requests WHERE at >= ? ORDER BY at, id", func(r sqliteRow) {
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
		return l, nil
	}
	if err != nil {
		return nil, fmt.Errorf("fairshare: open usage database: %w", err)
	}
	if l.insert, err = l.db.prepare(insertRequest); err != nil {
		l.db.close()
		return nil, fmt.Errorf("fairshare: open usage database: %w", err)
	}
	return l, nil
}

const insertRequest = "INSERT INTO requests (" + requestColumns + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

func (e event) row() []any {
	return []any{e.T, e.User, e.Model, e.Cost, e.In, e.Out, e.CR, e.CW, e.Provider, e.Account}
}

func eventOf(r sqliteRow) event {
	return event{T: r.int(0), User: r.text(1), Model: r.text(2), Cost: r.float(3), In: r.int(4), Out: r.int(5),
		CR: r.int(6), CW: r.int(7), Provider: r.text(8), Account: r.text(9)}
}

// readLines reads a lines file, skipping lines cut short by a crash. A
// missing file has no events.
func readLines(path string) ([]event, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []event
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.User != "" {
			out = append(out, e)
		}
	}
	return out, sc.Err()
}

// importEvents adds the events the database doesn't have. It counts equal
// events, so two identical requests both stay, and importing the same file on
// every load adds nothing.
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
		err := db.query("SELECT "+requestColumns+" FROM requests WHERE at BETWEEN ? AND ?", func(r sqliteRow) {
			have[eventOf(r)]++
		}, from, to)
		if err != nil {
			return err
		}
		insert, err := db.prepare(insertRequest)
		if err != nil {
			return err
		}
		defer insert.close()
		for _, e := range evs {
			if have[e] > 0 {
				have[e]--
				continue
			}
			if err := insert.run(e.row()...); err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *ledger) add(e event, now time.Time) error {
	evs := append(l.events[e.User], e)
	if n := len(evs); n > 1 && evs[n-1].T < evs[n-2].T {
		sort.SliceStable(evs, func(i, j int) bool { return evs[i].T < evs[j].T })
	}
	l.events[e.User] = evs
	l.forget(now)
	if l.db != nil {
		err := l.insert.run(e.row()...)
		if err == nil {
			return nil
		}
		fmt.Fprintf(os.Stderr, "fairshare: write usage database: %v. The request goes to %s until the next start\n", err, l.lines)
	}
	return l.appendLine(e)
}

func (l *ledger) appendLine(e event) error {
	line, err := json.Marshal(e)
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
	if l.db != nil {
		l.insert.close()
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

// models counts requests per model over the window, for everyone.
func (l *ledger) models(window time.Duration, now time.Time) map[string]int {
	since := now.Add(-window).UnixMilli()
	out := map[string]int{}
	for _, evs := range l.events {
		i := sort.Search(len(evs), func(i int) bool { return evs[i].T > since })
		for _, e := range evs[i:] {
			if e.T <= now.UnixMilli() {
				out[e.Model]++
			}
		}
	}
	return out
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
