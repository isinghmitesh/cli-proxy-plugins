package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"time"
)

// GET bestbefore/history answers for any stretch of the past, up to a month.
// Memory holds 7 days, so this reads the database, and it opens a connection
// of its own for each request. SQLite on macOS lets only one thread at a time
// use a connection, so a read over st.historyDB beside a save would crash the
// proxy. Waiting for historyFiles instead would hold up the saves, and a stop
// with them.

// pastLongest is the most one request can cover. A month of 31 days fits, with
// room for a clock change.
const pastLongest = 32 * 24 * time.Hour

// pastReads lets one request read at a time, so that open pages can't use
// every core of the machine. The others wait, but not longer than pastWait.
// Each call that waits holds a thread of the proxy, and behind a disk that
// doesn't answer they would pile up.
var (
	pastReads = make(chan struct{}, 1)
	pastWait  = 10 * time.Second
)

type pastView struct {
	Version  string         `json:"version"`
	Now      time.Time      `json:"now"`
	From     int64          `json:"from"` // all other times are in unix seconds
	To       int64          `json:"to"`
	Since    int64          `json:"since,omitempty"` // the first reading ever
	Step     int64          `json:"step"`            // see thinner
	Rules    map[string]any `json:"rules"`           // today's, because the database has none
	Accounts []pastAccount  `json:"accounts"`
	Weeks    []expiredWeek  `json:"weeks"` // the ones that ended in the window, newest first
	Sessions pastSessions   `json:"sessions"`
}

// pastAccount is an account with samples in the window.
type pastAccount struct {
	poolEntry
	Since       int64   `json:"since"`
	Samples     [][]any `json:"samples"`     // as in place, with one row of nulls in a stretch without readings
	WeekResets  []int64 `json:"week_resets"` // when its weeks ended, see endedAt
	ShortResets []int64 `json:"short_resets"`
}

// poolEntry names an account. One the core no longer lists goes by its ID.
type poolEntry struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Provider string `json:"provider"`
	Listed   bool   `json:"listed"`
	place    int    // in the core's list
}

// pastSessions counts the stored decisions in the window.
type pastSessions struct {
	Since    int64         `json:"since,omitempty"` // the first decision ever
	Total    int64         `json:"total"`
	Core     int64         `json:"core"`     // left to the core
	Accounts []pastSession `json:"accounts"` // most first
}

type pastSession struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Provider string `json:"provider"`
	Count    int64  `json:"count"`
}

// pastRead is one request. It has copies of what it needs from st, so the
// read itself takes no lock.
type pastRead struct {
	path string // of the database
	pool map[string]poolEntry
	gap  int64
	// The gates in percent, which the thinner keeps the edges of.
	gate7d, gate5h float64
	view           pastView
}

func handlePast(q url.Values, now time.Time) ([]byte, error) {
	fail := func(code int, err error) ([]byte, error) {
		return jsonResponse(code, map[string]string{"error": err.Error()})
	}
	from, to, err := pastWindow(q, now)
	if err != nil {
		return fail(http.StatusBadRequest, err)
	}
	select {
	case pastReads <- struct{}{}:
		defer func() { <-pastReads }()
	case <-time.After(pastWait):
		return fail(http.StatusServiceUnavailable, errors.New("The history is still being read for another request. Try again in a moment."))
	}
	p, err := newPast(from, to, now)
	if err != nil {
		return fail(http.StatusServiceUnavailable, err)
	}
	if err := p.read(); err != nil {
		return fail(http.StatusServiceUnavailable, fmt.Errorf("Could not read the history. %w", err))
	}
	return jsonResponse(http.StatusOK, p.view)
}

func pastWindow(q url.Values, now time.Time) (from, to int64, err error) {
	// 63 bits without a sign, so nothing below can overflow.
	f, errFrom := strconv.ParseUint(q.Get("from"), 10, 63)
	t, errTo := strconv.ParseUint(q.Get("to"), 10, 63)
	from, to = int64(f), int64(t)
	switch {
	case errFrom != nil || errTo != nil:
		err = errors.New("from and to have to be times in whole Unix seconds.")
	case to <= from:
		err = errors.New("to has to be later than from.")
	case from > now.Unix():
		err = errors.New("from is in the future, so there is nothing to show yet.")
	case to-from > int64(pastLongest/time.Second):
		err = errors.New("One request can cover 32 days at most.")
	}
	return from, to, err
}

func newPast(from, to int64, now time.Time) (*pastRead, error) {
	st.Lock()
	defer st.Unlock()
	switch {
	case st.stopped || !st.historyOpen:
		return nil, errors.New("Best Before is starting or stopping. Try again in a moment.")
	case st.historyPath == "":
		return nil, errors.New("The core has no home folder, so no history is stored. Set history_file to keep it.")
	case st.historyDB == nil:
		// The next save tries again to open it. Until then its tables may be
		// from an older version.
		return nil, fmt.Errorf("Could not open the history. %s", st.historyErr)
	}
	p := &pastRead{pool: map[string]poolEntry{}, gap: pastGap(st.cfg.refresh), gate7d: st.cfg.rules.gate7d, gate5h: st.cfg.rules.gate5h}
	p.path, _ = historyPaths(st.historyPath)
	if st.snap != nil {
		for i, id := range st.snap.order {
			a := st.snap.accounts[id]
			p.pool[id] = poolEntry{ID: id, Label: a.label, Provider: a.provider, Listed: true, place: i}
		}
	}
	p.view = pastView{
		Version: pluginVersion, Now: now, From: from, To: to, Step: pastStep(to - from),
		Rules:    map[string]any{"gate_5h": st.cfg.rules.gate5h, "gate_7d": st.cfg.rules.gate7d},
		Accounts: []pastAccount{}, Weeks: []expiredWeek{},
		Sessions: pastSessions{Accounts: []pastSession{}},
	}
	return p, nil
}

// pastGap is how far apart, in seconds, two samples have to be for the line
// between them to break. The status page breaks its live charts there too.
func pastGap(refresh time.Duration) int64 {
	return int64(max(45*time.Minute, refresh*3/2) / time.Second)
}

// pastStep is the thinner's step for a window, in seconds. An hour is about
// 1.5 pixels of a month's chart.
func pastStep(span int64) int64 {
	switch day := int64(24 * 60 * 60); {
	case span <= 2*day:
		return 0
	case span <= 8*day:
		return 30 * 60
	}
	return 60 * 60
}

func (p *pastRead) entry(id string) poolEntry {
	if e, ok := p.pool[id]; ok {
		return e
	}
	return poolEntry{ID: id, Label: id}
}

func (p *pastRead) read() error {
	db, err := sqliteOpen(p.path, false)
	if err != nil {
		return err
	}
	defer db.close()
	v := &p.view
	if v.Since, err = firstSample(db); err != nil {
		return err
	}
	// Each step finds the next account with one seek. DISTINCT would read the
	// whole index.
	var ids []string
	err = db.query(`WITH RECURSIVE a(id) AS (
	SELECT min(account) FROM samples
	UNION ALL SELECT (SELECT min(account) FROM samples WHERE account > a.id) FROM a WHERE a.id IS NOT NULL
) SELECT id FROM a WHERE id IS NOT NULL`, func(r sqliteRow) { ids = append(ids, r.text(0)) })
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := p.readAccount(db, id); err != nil {
			return err
		}
	}
	sort.SliceStable(v.Accounts, func(i, j int) bool {
		a, b := v.Accounts[i], v.Accounts[j]
		return a.Listed && (!b.Listed || a.place < b.place)
	})
	sort.SliceStable(v.Weeks, func(i, j int) bool { return v.Weeks[i].ResetAt.After(v.Weeks[j].ResetAt) })
	return p.readSessions(db)
}

// firstSample is when the database's first sample was taken, or 0.
func firstSample(db *sqliteDB) (at int64, err error) {
	err = db.query("SELECT min(at) FROM samples", func(r sqliteRow) { at = r.int(0) })
	return at, err
}

// readAccount adds an account's samples, and the windows that ended. It
// reads one range of the primary key, which needs no sort.
func (p *pastRead) readAccount(db *sqliteDB, id string) error {
	v := &p.view
	a := pastAccount{poolEntry: p.entry(id), WeekResets: []int64{}, ShortResets: []int64{}}
	thin := thinner{step: v.Step, gap: p.gap, gate7d: p.gate7d, gate5h: p.gate5h}
	week, short := newRun(weekLength), newRun(shortLength)
	shown := func(t int64) bool { return t >= v.From && t < v.To && t <= v.Now.Unix() }
	endWeek := func(w windowRun, began int64) {
		if t := w.endedAt(began); t != 0 && shown(t) {
			a.WeekResets = append(a.WeekResets, t)
			if w.ranOut(began) && w.used >= 0 {
				e := w.expired(id)
				e.Label, e.Provider = a.Label, a.Provider
				v.Weeks = append(v.Weeks, e)
			}
		}
	}
	endShort := func(w windowRun, began int64) {
		if t := w.endedAt(began); t != 0 && shown(t) {
			a.ShortResets = append(a.ShortResets, t)
		}
	}
	// A week that ends in the window can have all its samples before it.
	const columns = "SELECT at, COALESCE(week_resets_at, 0), MIN(at, COALESCE(week_read_at, at)), COALESCE(week, -1), COALESCE(short_resets_at, 0), COALESCE(short, -1) FROM samples WHERE account = ? "
	err := db.query(columns+"AND at >= ? AND at < ? ORDER BY at", func(r sqliteRow) {
		at, w, s := r.int(0), r.float(3), r.float(5)
		endWeek(week.next(at, r.int(1), r.int(2), w))
		endShort(short.next(at, r.int(4), at, s))
		if at >= v.From {
			thin.add(pastSample{at, w, s})
		}
	}, id, v.From-int64(weekLongest/time.Second), v.To)
	if err != nil {
		return err
	}
	// Only the week after it shows whether the last one was cut short.
	err = db.query(columns+"AND at >= ? AND at < ? AND week_resets_at IS NOT NULL ORDER BY at LIMIT 1", func(r sqliteRow) {
		endWeek(week.next(r.int(0), r.int(1), r.int(2), r.float(3)))
	}, id, v.To, v.To+int64(weekLongest/time.Second))
	if err != nil {
		return err
	}
	endWeek(week, week.reset)
	endShort(short, short.reset)
	if a.Samples = thin.done(); len(a.Samples) == 0 {
		return nil
	}
	v.Accounts = append(v.Accounts, a)
	return db.query("SELECT min(at) FROM samples WHERE account = ?", func(r sqliteRow) { v.Accounts[len(v.Accounts)-1].Since = r.int(0) }, id)
}

// endedAt is when the window was reset, given when the next one began. A used
// banked reset can begin a new window before the old one's reset time. It is 0
// when the provider only moved the reset time, and when use fell early without
// a new window, because the samples don't say when that was.
func (w windowRun) endedAt(began int64) int64 {
	switch {
	case w.ranOut(began):
		return w.reset
	case w.reset != 0 && !w.gone && w.used > 0 && began >= w.seen-resetDrift:
		return began
	}
	return 0
}

func (p *pastRead) readSessions(db *sqliteDB) error {
	s := &p.view.Sessions
	err := db.query("SELECT COALESCE(picked, ''), COUNT(*) FROM decisions WHERE at >= ? AND at < ? GROUP BY picked ORDER BY COUNT(*) DESC, picked", func(r sqliteRow) {
		id, n := r.text(0), r.int(1)
		s.Total += n
		if id == "" {
			s.Core += n
			return
		}
		e := p.entry(id)
		s.Accounts = append(s.Accounts, pastSession{ID: id, Label: e.Label, Provider: e.Provider, Count: n})
	}, p.view.From, p.view.To)
	if err != nil {
		return err
	}
	return db.query("SELECT min(at) FROM decisions", func(r sqliteRow) { s.Since = r.int(0) })
}

type pastSample struct {
	at          int64
	week, short float64 // negative when unknown
}

// thinner keeps the samples that a chart of the window needs: the first, the
// last of each step, and both sides of every gap, of every fall in a window's
// use and of the moment it reaches a gate. Use only rises until a reset, so no
// peak and no time at a gate gets lost, however short it was. A step of 0
// keeps every sample. A gap gets a row of nulls.
type thinner struct {
	step, gap      int64   // seconds
	gate7d, gate5h float64 // percent
	rows           [][]any
	last           pastSample
	kept           bool // last is in rows
}

func (t *thinner) add(s pastSample) {
	gap := len(t.rows) > 0 && s.at-t.last.at > t.gap
	edge := len(t.rows) == 0 || t.step == 0 || gap || fell(t.last.week, s.week) || fell(t.last.short, s.short) ||
		reached(t.last.week, s.week, t.gate7d) || reached(t.last.short, s.short, t.gate5h)
	if len(t.rows) > 0 && (edge || s.at/t.step != t.last.at/t.step) {
		t.keep()
	}
	if gap {
		t.rows = append(t.rows, []any{t.last.at + (s.at-t.last.at)/2, nil, nil})
	}
	if t.last, t.kept = s, false; edge {
		t.keep()
	}
}

func (t *thinner) keep() {
	if !t.kept {
		t.rows = append(t.rows, []any{t.last.at, percentOrNil(t.last.week), percentOrNil(t.last.short)})
		t.kept = true
	}
}

func (t *thinner) done() [][]any {
	if len(t.rows) > 0 {
		t.keep()
	}
	return t.rows
}

// fell reports whether use fell between two samples. Losing a reading counts,
// and so does getting it back, because the line breaks there.
func fell(before, after float64) bool {
	return after < before || before < 0 && after >= 0
}

// reached reports whether use got to a gate between two samples.
func reached(before, after, gate float64) bool { return before < gate && after >= gate }
