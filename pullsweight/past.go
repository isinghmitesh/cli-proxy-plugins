package main

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Memory holds the last 30 days, and a report for now is built from it under
// st. Any other report comes from the database. The worker saves over its own
// connection under storeMu, and this file reads over another one, so counting
// and saving never wait for a report about the past.

// reading lets one report at a time read the database. A month allocates 8 MB
// for a team of 8 and ten times that for 80, and several open pages would add
// up.
var reading sync.Mutex

var (
	errStopping    = errors.New("the core is loading another version of the plugin")
	errShortMemory = errors.New("this system has no SQLite library, so the plugin only knows the last 30 days")
)

// asked is one request for a report.
type asked struct {
	w       window
	now     time.Time
	recent  int64             // when the last 30 days began, for what the report says about now
	person  string            // the one the viewer picked, or empty
	names   map[string]string // Fair Share people by caller scope
	former  map[string]string // the same for people who left
	health  health
	db      *db      // where the next two are from
	history *history // empty without a database
	before  *db      // the hours just before the window, if memory doesn't have them
	unsaved *db      // the start of a report from the database
}

// answerReport answers GET /v0/management/pullsweight/report. Query: from and
// to are Unix seconds; person is a caller scope from people[].id; each name is a
// Fair Share person, which the core knows only by a hash of their name, and
// each former is one who left. A page older than 0.5.0 sends range and tz
// instead of from and to.
func answerReport(q url.Values, now time.Time) (report, error) {
	w, err := windowOf(q, now)
	if err != nil {
		return report{}, err
	}
	a := &asked{w: w, now: now, recent: now.Add(-memorySpan).Unix(), person: q.Get("person"), names: byScope(q["name"]), former: byScope(q["former"]), history: &history{}}
	if w.rng != "" {
		a.recent = rangeStart("30d", now, q.Get("tz")).Unix() // the days its page shows
	} else {
		a.lookBack()
	}
	if out, ok, err := a.fromMemory(); ok || err != nil {
		return out, err
	}
	return a.fromDatabase()
}

func byScope(names []string) map[string]string {
	out := map[string]string{}
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			out[callerScopeFor("fairshare:"+n)] = n
		}
	}
	return out
}

// fromMemory answers for now, or for any time in the last 30 days on a system
// without SQLite. Otherwise ok is false, and a has the rows that aren't in the
// database yet.
func (a *asked) fromMemory() (out report, ok bool, err error) {
	st.Lock()
	defer st.Unlock()
	d := st.db
	if d == nil {
		// An empty report would look as if the counts were gone.
		return out, false, errStopping
	}
	if a.db != d { // the data file has just changed
		a.history, a.before = &history{}, nil
	}
	a.health = health{Scanned: st.scanned, Dropped: dropped.Load(), Failed: st.failed, LastError: st.lastErr, LastErrorAt: st.lastErrAt, SaveError: st.saveErr, DataFile: st.cfg.dataFile}
	if a.w.rng == "" {
		a.health.StartedAt, a.health.SaveErrorAt = st.started, st.saveErrAt
	}
	held := a.w.rng != "" || a.w.start >= d.from
	switch {
	case a.w.live && (held || d.store == nil), d.store == nil && held:
		return d.report(a), true, nil
	case d.store == nil:
		return out, false, errShortMemory
	}
	a.unsaved = d.unsaved()
	return out, false, nil
}

// fromDatabase answers for a time that memory doesn't hold. It never takes st
// or storeMu.
func (a *asked) fromDatabase() (report, error) {
	reading.Lock()
	defer reading.Unlock()
	d := a.unsaved
	if err := readPast(d, a.w); err != nil {
		return report{}, fmt.Errorf("the plugin couldn't read its database: %w", err)
	}
	return d.report(a), nil
}

// unsaved copies what the database doesn't have yet: what changed since the
// last save, and what a save is writing at this moment. That is a minute's
// worth, so the copy takes microseconds. The caller holds st.
func (d *db) unsaved() *db {
	o := newDB(d.path)
	o.since, o.exact, o.reported, o.reports, o.chatHours = d.since, d.exact, maps.Clone(d.reported), maps.Clone(d.reports), map[chatHour]string{}
	maps.Copy(o.apart, d.sideBySide())
	for _, keys := range []dirtySet{d.writing, d.dirty} {
		copyRows(o.hours, d.hours, keys.hours, func(a *agg) *agg { c := *a; return &c })
		copyRows(o.denials, d.denials, keys.denials, func(n int64) int64 { return n })
		copyRows(o.rtk, d.rtk, keys.rtk, func(n *rtkCount) *rtkCount { c := *n; return &c })
		copyRows(o.saved, d.saved, keys.saved, func(n rtkCount) rtkCount { return n })
		copyRows(o.ctx, d.ctx, keys.ctx, func(n ctxCount) ctxCount { return n })
		copyRows(o.chats, d.chats, keys.chats, func(c *chat) *chat { return c.clone() })
		maps.Copy(o.chatHours, keys.chatHours)
	}
	// Their tool sets too, which can be older. A set never changes, so sharing
	// it is safe.
	for _, c := range o.chats {
		o.toolsets[c.Toolset] = d.toolsets[c.Toolset]
	}
	for _, set := range o.chatHours {
		o.toolsets[set] = d.toolsets[set]
	}
	return o
}

func copyRows[K comparable, V any](to, from map[K]V, keys map[K]bool, clone func(V) V) {
	for k := range keys {
		if v, ok := from[k]; ok {
			to[k] = clone(v)
		}
	}
}

// readPast adds the database's rows of a window to d. One transaction covers
// them all, so a save in the meantime doesn't split the numbers. It is a
// variable so that tests can hold a read up.
var readPast = func(d *db, w window) error {
	s, err := sqliteOpenReader(d.path)
	if err != nil {
		return err
	}
	defer s.close()
	if err := s.exec("BEGIN"); err != nil {
		return err
	}
	from, to := w.start*3600, w.end*3600
	d.from = w.before().start // these hours are for the totals before the window
	if err := readHours(s, d, d.from*3600, to); err != nil {
		return err
	}
	// chat_hours says what a chat did. Before it, and for a report that reaches
	// now, the chat's own totals do.
	until := min(d.exact, to)
	if w.live {
		until = to
	}
	if until > from {
		// rtk can rewrite a command after the last request of its chat, when
		// the agent never sent the result. A day more covers that.
		if err := readChats(s, d, from-86400, until); err != nil {
			return err
		}
	}
	return readChatHours(s, d, from, to)
}
