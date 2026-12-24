package main

import (
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"
)

// This file reads more of the database than the last 7 days, which are in
// memory. With a million requests that takes a second or two, so it never
// happens under st, which every proxied request waits for.

// readFile runs f on a connection of its own. The ledger's connection must not
// be used without st, and a crash inside the SQLite library would take the
// proxy down. A read-only connection never writes, so it can't collide with the
// ledger's, and requests are recorded while it reads.
func readFile(path string, f func(*sqliteDB) error) error {
	db, err := sqliteOpen(path, false)
	if err != nil {
		return err
	}
	defer db.close()
	// In one transaction, so all queries see the same requests.
	if err := db.exec("BEGIN"); err != nil {
		return err
	}
	return f(db)
}

// learnNames finds out who sent requests and since when. It goes through the
// whole database, so it does that once and without st.
func learnNames() {
	st.Lock()
	l := st.led
	if l.db == nil || l.learned {
		st.Unlock()
		return
	}
	added := maps.Clone(l.added)
	st.Unlock()

	type request struct {
		name string
		at   int64
	}
	var firsts []request
	err := readFile(l.file, func(db *sqliteDB) error {
		row := func(r sqliteRow) {
			if r.int(1) > 0 {
				firsts = append(firsts, request{r.text(0), r.int(1)})
			}
		}
		err := db.query("SELECT person, min(at) FROM requests GROUP BY person", row)
		for _, f := range firsts {
			// Someone else had this name before. Look for the first one since.
			if at := added[f.name]; err == nil && f.at <= at {
				err = db.query("SELECT ?1, min(at) FROM requests WHERE person = ?1 AND at > ?2", row, f.name, at)
			}
		}
		return err
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "fairshare: look up the first requests: %v. The next change of the config tries again\n", err)
		return
	}
	st.Lock()
	defer st.Unlock()
	for _, f := range firsts {
		if f.at <= l.added[f.name] {
			f.name = earlier(f.name)
		}
		l.sent(f.name, f.at)
	}
	l.learned = true
}

// ---------- windows ----------

const (
	maxWindow = 32 * window24h // a month, a 31st day and the hour a clock change adds
	maxReads  = 8              // reads that one person can have waiting
)

// historyError is an HTTP status and a sentence for people.
type historyError struct {
	status int
	text   string
}

func badWindow(text string) *historyError { return &historyError{http.StatusBadRequest, text} }
func notNow(text string) *historyError    { return &historyError{http.StatusServiceUnavailable, text} }

// window is a stretch of time in unix milliseconds. to isn't part of it, so
// windows side by side count nothing twice.
type window struct{ from, to int64 }

// parseWindow reads from and to, in unix seconds.
func parseWindow(q url.Values, now time.Time) (window, *historyError) {
	from, errFrom := strconv.ParseInt(q.Get("from"), 10, 64)
	to, errTo := strconv.ParseInt(q.Get("to"), 10, 64)
	switch {
	case errFrom != nil || errTo != nil || from < 0:
		return window{}, badWindow("from and to must be whole unix seconds.")
	case to <= from:
		return window{}, badWindow("to must be after from.")
	case from > now.Unix():
		return window{}, badWindow("from can't be in the future.")
	case to-from > int64(maxWindow/time.Second):
		return window{}, badWindow("A window can't be longer than 32 days.")
	}
	return window{from * 1000, to * 1000}, nil
}

// step is the length of a bucket. Buckets count from the start of the window,
// which is a round local time for the viewer. So they sit on local hours in
// every time zone, and the plugin doesn't need to know the zone.
func (w window) step() time.Duration {
	switch long := time.Duration(w.to-w.from) * time.Millisecond; {
	case long <= 6*time.Hour:
		return 10 * time.Minute
	case long <= 2*window24h:
		return 15 * time.Minute
	default:
		return time.Hour
	}
}

// before is where the window of the same length just before this one starts.
func (w window) before() int64 { return 2*w.from - w.to }

// historyRead is one read of a window. It starts with copies of what it needs
// from st, so no request waits for the rest.
type historyRead struct {
	window
	now   time.Time
	start int64 // 7 days before the window, which the 7-day limit looks back on
	end   int64 // the window's, or now if that is earlier
	width int64 // of a step, in milliseconds
	lead  int   // steps before the window
	steps int   // steps in it. The last one can be cut short

	everyone bool  // only for the management route
	me       *user // whose requests to read, unless it is everyone's

	cfg    *parsedConfig // replaced on a change, never edited
	file   string        // the database's, empty without a SQLite library
	hour   string
	since  int64            // when every key's requests started to be recorded
	added  map[string]int64 // the ledger's
	first  map[string]int64 // when the first request under each name finished
	events map[string][]event

	costs    map[string]*stepCosts // by name, and by earlier name
	models   map[string]map[string]modelUse
	previous map[string]bucket // the window before
}

// stepCosts adds up the requests under one name for each step from 7 days
// before the window on.
type stepCosts struct {
	cost           []float64
	requests       []int
	last5h, last7d float64 // what the limits count at historyRead.end
}

// startRead needs st locked.
func startRead(q url.Values) (*historyRead, *historyError) {
	now := time.Now()
	w, bad := parseWindow(q, now)
	if bad != nil {
		return nil, bad
	}
	l := st.led
	if st.cfg == nil || l == nil || l.closed {
		return nil, notNow("Fair Share is stopping. Try again in a moment.")
	}
	h := &historyRead{window: w, now: now, start: w.from - window7d.Milliseconds(), end: min(w.to, now.UnixMilli()+1), width: w.step().Milliseconds(),
		cfg: st.cfg, hour: l.hour, since: l.since, added: maps.Clone(l.added), first: map[string]int64{},
		costs: map[string]*stepCosts{}, models: map[string]map[string]modelUse{}, previous: map[string]bucket{}}
	h.steps = int((w.to - w.from + h.width - 1) / h.width)
	h.lead = int(window7d.Milliseconds() / h.width)
	if l.db != nil {
		h.file = l.file
	} else if w.from < now.Add(-window7d).UnixMilli() {
		return nil, badWindow("This system has no SQLite library, so Fair Share only has the last 7 days.")
	}
	return h, nil
}

// startTeam starts an admin's read.
func startTeam(q url.Values) (*historyRead, *historyError) {
	st.Lock()
	defer st.Unlock()
	h, failed := startRead(q)
	if failed != nil {
		return nil, failed
	}
	h.everyone = true
	if h.file == "" {
		h.events = maps.Clone(st.led.events)
	}
	for _, name := range st.led.names() {
		at := st.led.firstRequest(name)
		if name = currentName(name); at != nil && (h.first[name] == 0 || *at < h.first[name]) {
			h.first[name] = *at
		}
	}
	return h, nil
}

// startOwn starts a teammate's read. The core made the scope from the key it
// checked, and nothing else says whose requests to read. It returns nil for a
// key that isn't a teammate's.
func startOwn(scope string, q url.Values) (*historyRead, *historyError) {
	st.Lock()
	defer st.Unlock()
	me := st.byScope[scope]
	if me == nil {
		return nil, nil
	}
	h, failed := startRead(q)
	if failed != nil {
		return nil, failed
	}
	h.me = me
	if h.file == "" {
		h.events = map[string][]event{me.Name: st.led.events[me.Name]}
	}
	if at := st.led.firstRequest(me.Name); at != nil {
		h.first[me.Name] = *at
	}
	return h, nil
}

// reading lets one window be read at a time, so many of them take no more than
// one of the computer's cores. st must not be locked with it.
var reading sync.Mutex

// turns counts the reads that run or wait, by who asked.
var turns = struct {
	sync.Mutex
	by map[string]int
}{by: map[string]int{}}

// takeTurn says whether someone can have one more read. Each holds a thread of
// the core until its turn comes, and the core dies at 10,000 threads.
func takeTurn(who string) bool {
	turns.Lock()
	defer turns.Unlock()
	if turns.by[who] >= maxReads {
		return false
	}
	turns.by[who]++
	return true
}

func endTurn(who string) {
	turns.Lock()
	defer turns.Unlock()
	if turns.by[who]--; turns.by[who] == 0 {
		delete(turns.by, who)
	}
}

// read adds up the window. st must not be locked.
func (h *historyRead) read() *historyError {
	who := "" // an admin
	if !h.everyone {
		who = h.me.Name
	}
	if !takeTurn(who) {
		return notNow("Fair Share is still reading what you asked for before. Try again in a moment.")
	}
	defer endTurn(who)
	reading.Lock()
	defer reading.Unlock()
	if h.file == "" {
		h.fromMemory()
	} else if err := readFile(h.file, h.fromFile); err != nil {
		fmt.Fprintf(os.Stderr, "fairshare: read history: %v\n", err)
		return notNow("The usage database can't be read right now. Try again in a moment.")
	}
	return nil
}

// fromFile lets SQL add up the requests, so a month of them never gets here.
func (h *historyRead) fromFile(db *sqliteDB) error {
	only, onlyArgs := "", []any(nil)
	if !h.everyone {
		only, onlyArgs = " AND person = ? AND at > ?", []any{h.me.Name, h.added[h.me.Name]}
	}
	name, nameArgs := h.nameSQL()
	err := db.query("SELECT "+name+", (at - ?) / ?, (at >= ?) + (at >= ?), total(cost), count(*) FROM requests WHERE at >= ? AND at < ?"+only+" GROUP BY 1, 2, 3",
		func(r sqliteRow) { h.addStep(r.text(0), r.int(1), r.int(2), r.float(3), int(r.int(4))) },
		slices.Concat(nameArgs, []any{h.start, h.width, h.end - window7d.Milliseconds(), h.end - window5h.Milliseconds(), h.start, h.end}, onlyArgs)...)
	if err != nil {
		return err
	}
	err = db.query("SELECT person, model, total(cost), count(*), sum(cache_read), sum(cache_write), sum("+h.hour+") FROM requests WHERE at >= ? AND at < ?"+only+" GROUP BY 1, 2",
		func(r sqliteRow) {
			h.addModel(r.text(0), r.text(1), modelUse{cost: r.float(2), requests: int(r.int(3)), read: r.int(4), write: r.int(5), write1h: r.int(6)})
		}, slices.Concat([]any{h.from, h.end}, onlyArgs)...)
	if err != nil {
		return err
	}
	return db.query("SELECT person, total(cost), count(*) FROM requests WHERE at >= ? AND at < ?"+only+" GROUP BY 1",
		func(r sqliteRow) { h.addPrevious(r.text(0), r.float(1), int(r.int(2))) },
		slices.Concat([]any{h.before(), h.from}, onlyArgs)...)
}

// nameSQL is the name a request counts under for the limits, with its
// arguments: the earlier name for one from before the name was last added.
func (h *historyRead) nameSQL() (sql string, args []any) {
	for name, at := range h.added {
		if first := h.first[name]; h.everyone && first > 0 && first <= at && h.start < at && at < h.end {
			sql += " WHEN person = ? AND at <= ? THEN person || ' '"
			args = append(args, name, at)
		}
	}
	if sql == "" {
		return "person", nil
	}
	return "CASE" + sql + " ELSE person END", args
}

// fromMemory is fromFile without a SQLite library.
func (h *historyRead) fromMemory() {
	for name, evs := range h.events {
		person := currentName(name)
		for _, e := range evs {
			if e.T >= h.start && e.T < h.end {
				limits := int64(0)
				for _, span := range []time.Duration{window7d, window5h} {
					if e.T >= h.end-span.Milliseconds() {
						limits++
					}
				}
				h.addStep(name, (e.T-h.start)/h.width, limits, e.Cost, 1)
			}
			if e.T >= h.from && e.T < h.end {
				h.addModel(person, e.Model, modelUse{cost: e.Cost, requests: 1, read: e.CR, write: e.CW, write1h: e.CW1h})
			}
			if e.T >= h.before() && e.T < h.from {
				h.addPrevious(person, e.Cost, 1)
			}
		}
	}
}

// addStep adds requests in one step. limits is how many of the two limits count
// them at the end: none, the 7-day limit, or both.
func (h *historyRead) addStep(name string, step, limits int64, cost float64, requests int) {
	c := h.costs[name]
	if c == nil {
		c = &stepCosts{cost: make([]float64, h.lead+h.steps), requests: make([]int, h.lead+h.steps)}
		h.costs[name] = c
	}
	c.cost[step] += cost
	c.requests[step] += requests
	if limits >= 1 {
		c.last7d += cost
	}
	if limits == 2 {
		c.last5h += cost
	}
}

func (h *historyRead) addModel(person, model string, u modelUse) {
	if h.models[person] == nil {
		h.models[person] = map[string]modelUse{}
	}
	m := h.models[person][model]
	m.cost += u.cost
	m.requests += u.requests
	m.read += u.read
	m.write += u.write
	m.write1h += u.write1h
	h.models[person][model] = m
}

func (h *historyRead) addPrevious(person string, cost float64, requests int) {
	b := h.previous[person]
	h.previous[person] = bucket{b.Cost + cost, b.Requests + requests}
}

// ---------- answers ----------

// windowReport is the answer for a window. A teammate gets this much, with one
// person in it. Dollars are rounded to 4 decimals and times are unix seconds.
type windowReport struct {
	Version string          `json:"version"`
	Now     int64           `json:"now"`
	From    int64           `json:"from"`
	To      int64           `json:"to"`
	Step    int64           `json:"step"`
	Since   int64           `json:"since"` // the first request ever, 0 without any
	People  []personHistory `json:"people"`
}

// teamWindow is what an admin gets.
type teamWindow struct {
	windowReport
	CompleteSince int64   `json:"complete_since"`
	Before        *bucket `json:"before,omitempty"`
}

// personHistory is one person in a window. Someone who isn't on the list has no
// order and no limits.
type personHistory struct {
	Name           string         `json:"name"`
	Listed         bool           `json:"listed"`
	Order          *int           `json:"order,omitempty"` // only for admins
	Since          int64          `json:"since"`
	Limit5h        *float64       `json:"limit_5h,omitempty"`
	Limit7d        *float64       `json:"limit_7d,omitempty"`
	Cost           float64        `json:"cost"`
	Requests       int            `json:"requests"`
	CachingSaved   float64        `json:"caching_saved"`
	Before         *bucket        `json:"before,omitempty"` // absent if records don't cover it
	ByModel        []modelHistory `json:"by_model"`
	CostsByStep    []float64      `json:"costs_by_step"`
	RequestsByStep []int          `json:"requests_by_step"`
	Used5h         []float64      `json:"used_5h"`
	Used7d         []float64      `json:"used_7d,omitempty"` // absent without a SQLite library
}

type modelHistory struct {
	Model    string  `json:"model"`
	Cost     float64 `json:"cost"`
	Requests int     `json:"requests"`
}

// teamHistory answers an admin.
func teamHistory(q url.Values) (*teamWindow, *historyError) {
	h, failed := startTeam(q)
	if failed == nil {
		failed = h.read()
	}
	if failed != nil {
		return nil, failed
	}
	order := map[string]int{}
	for i, u := range h.cfg.users {
		order[u.Name] = i
	}
	seen := map[string]bool{}
	people := []personHistory{}
	for name := range h.costs {
		if name = currentName(name); seen[name] {
			continue
		}
		seen[name] = true
		i, listed := order[name]
		if !listed {
			people = append(people, h.person(name, nil))
			continue
		}
		p := h.person(name, h.cfg.users[i])
		p.Order = &i
		people = append(people, p)
	}
	sort.Slice(people, func(i, j int) bool {
		a, b := people[i], people[j]
		return a.Cost > b.Cost || a.Cost == b.Cost && a.Name < b.Name
	})
	var since int64
	for _, at := range h.first {
		if since == 0 || at < since {
			since = at
		}
	}
	out := &teamWindow{windowReport: h.report(since, people), CompleteSince: h.since / 1000}
	if since > 0 && max(since, h.since) <= h.before() {
		out.Before = &bucket{}
		for _, b := range h.previous {
			out.Before.Cost += b.Cost
			out.Before.Requests += b.Requests
		}
		out.Before.Cost = round4(out.Before.Cost)
	}
	return out, nil
}

// ownHistory answers a teammate, about them alone. It returns nil for a key
// that isn't a teammate's.
func ownHistory(scope string, q url.Values) (*windowReport, *historyError) {
	h, failed := startOwn(scope, q)
	if h == nil {
		return nil, failed
	}
	if failed = h.read(); failed != nil {
		return nil, failed
	}
	out := h.report(h.first[h.me.Name], []personHistory{h.person(h.me.Name, h.me)})
	return &out, nil
}

func (h *historyRead) report(since int64, people []personHistory) windowReport {
	return windowReport{Version: pluginVersion, Now: h.now.Unix(), From: h.from / 1000, To: h.to / 1000, Step: h.width / 1000,
		Since: since / 1000, People: people}
}

// person puts together one person's part. u is nil for someone who isn't on the
// list.
func (h *historyRead) person(name string, u *user) personHistory {
	c := h.costs[name]
	if c == nil {
		c = &stepCosts{cost: make([]float64, h.lead+h.steps), requests: make([]int, h.lead+h.steps)}
	}
	p := personHistory{Name: name, Since: h.first[name] / 1000, CachingSaved: round4(cachingSaved(h.cfg, h.models[name])),
		ByModel: []modelHistory{}, CostsByStep: c.cost[h.lead:], RequestsByStep: c.requests[h.lead:]}
	p.Used5h, p.Used7d = h.used(c)
	if old := h.costs[earlier(name)]; old != nil {
		h.addEarlier(&p, old)
	}
	for i, cost := range p.CostsByStep {
		p.Cost += cost
		p.Requests += p.RequestsByStep[i]
	}
	for model, m := range h.models[name] {
		p.ByModel = append(p.ByModel, modelHistory{model, round4(m.cost), m.requests})
	}
	sort.Slice(p.ByModel, func(i, j int) bool {
		a, b := p.ByModel[i], p.ByModel[j]
		return a.Cost > b.Cost || a.Cost == b.Cost && a.Model < b.Model
	})
	if at := h.first[name]; at > 0 && at <= h.before() {
		p.Before = &bucket{round4(h.previous[name].Cost), h.previous[name].Requests}
	}
	if u != nil {
		p.Listed, p.Limit5h, p.Limit7d = true, &u.Limit5h, &u.Limit7d
	}
	if h.file == "" {
		p.Used7d = nil
	}
	p.Cost = round4(p.Cost)
	for _, dollars := range [][]float64{p.CostsByStep, p.Used5h, p.Used7d} {
		for i := range dollars {
			dollars[i] = round4(dollars[i])
		}
	}
	return p
}

// addEarlier adds what someone else did under the name before it was last
// added. From then on the limits don't count it.
func (h *historyRead) addEarlier(p *personHistory, old *stepCosts) {
	used5h, used7d := h.used(old)
	for i := range p.CostsByStep {
		p.CostsByStep[i] += old.cost[h.lead+i]
		p.RequestsByStep[i] += old.requests[h.lead+i]
		if h.endOf(i) <= h.added[p.Name] {
			p.Used5h[i] += used5h[i]
			p.Used7d[i] += used7d[i]
		}
	}
}

// endOf is when a step of the window ends: at h.end if it isn't over by then.
func (h *historyRead) endOf(step int) int64 { return min(h.from+int64(step+1)*h.width, h.end) }

// used is what each limit counted at the end of each step.
func (h *historyRead) used(c *stepCosts) (used5h, used7d []float64) {
	sums := make([]float64, len(c.cost)+1)
	for i, cost := range c.cost {
		sums[i+1] = sums[i] + cost
	}
	used5h, used7d = make([]float64, h.steps), make([]float64, h.steps)
	short := int(window5h.Milliseconds() / h.width)
	for i := range h.steps {
		// Steps are too coarse for an end inside one.
		if used5h[i], used7d[i] = c.last5h, c.last7d; h.endOf(i) == h.from+int64(i+1)*h.width {
			n := h.lead + i + 1
			used5h[i], used7d[i] = sums[n]-sums[n-short], sums[n]-sums[n-h.lead]
		}
	}
	return used5h, used7d
}

func round4(v float64) float64 {
	if v = math.Round(v*1e4) / 1e4; v == 0 {
		return 0 // not -0
	}
	return v
}
