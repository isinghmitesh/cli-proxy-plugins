package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// This file records the requests that Fair Share refused. Agents try again by
// themselves, some of them many times a minute, so refused requests are counted
// in rows of five minutes and put together into blocks: one stretch of time in
// which one thing kept one person out.

// Why a request was refused. The dollar limits, which are the first four, have
// the names of their settings.
const (
	whyLimit5h      = "limit_5h"
	whyLimit7d      = "limit_7d"
	whyFableLimit5h = "fable_limit_5h"
	whyFableLimit7d = "fable_limit_7d"
	whyRPM          = "rpm"
	whyRunning      = "max_concurrent"
	whyModel        = "models"
	whyFable        = "fable"
	whyDisabled     = "disabled"
)

const (
	refusalRow   = 5 * time.Minute  // every time zone's quarter hours and the charts' ten minutes are whole rows
	refusalGap   = 15 * time.Minute // a refusal this long after a block starts a new one
	refusalSave  = time.Minute
	maxRefusals  = 5000 // rows in memory for each person, more than two weeks of one reason without a pause
	refusalsMark = "refusals"
)

// refusal is one row: what one person was refused for one reason in five
// minutes. Times are unix milliseconds.
type refusal struct {
	person, why string
	block       int64 // when the block it belongs to began
	at, last    int64 // the first and the last refused request in it
	until       int64 // when the limit has room again, or last if the reason isn't a dollar limit
	requests    int64
}

type refusalKey struct{ person, why string }

// refusals holds the last 7 days and what isn't saved yet. st guards it, and
// nothing here touches the disk while st is locked.
type refusals struct {
	stored bool // whether the database keeps them. Without a SQLite library only memory does
	since  int64
	loaded bool // whether since and the rows from before this start are known
	rows   map[string][]*refusal
	newest map[refusalKey]*refusal
	dirty  map[*refusal]bool
	timer  *time.Timer
	failed bool // whether the last save failed, so that only the first failure is logged

	saving sync.Mutex // one save at a time. Take it before st, never after
}

func newRefusals(stored bool, now time.Time) *refusals {
	return &refusals{stored: stored, since: now.UnixMilli(), loaded: !stored, rows: map[string][]*refusal{},
		newest: map[refusalKey]*refusal{}, dirty: map[*refusal]bool{}}
}

// refuse counts a refused request. until is when the limit has room again, or
// zero if the reason isn't a dollar limit. It needs st locked.
func (l *ledger) refuse(person, why string, now, until time.Time) {
	r, t := l.refused, now.UnixMilli()
	key := refusalKey{person, why}
	row := r.newest[key]
	// Someone else had the name before, or the block is over.
	if row != nil && (row.block <= l.added[person] || t >= row.until+refusalGap.Milliseconds()) {
		row = nil
	}
	width := refusalRow.Milliseconds()
	if row == nil || t/width > row.at/width {
		next := &refusal{person: person, why: why, block: t, at: t, last: t}
		if row != nil {
			next.block = row.block
		}
		row = next
		r.newest[key] = row
		r.rows[person] = append(r.rows[person], row)
		if rows := r.rows[person]; len(rows) > maxRefusals {
			delete(r.dirty, rows[0])
			r.rows[person] = slices.Clone(rows[1:])
		}
	}
	row.requests++
	row.last = max(row.last, t)
	row.until = row.last
	if !until.IsZero() {
		row.until = max(row.last, until.UnixMilli())
	}
	l.changed(row)
}

// changed has a row saved within a minute.
func (l *ledger) changed(row *refusal) {
	if l.refused.stored {
		l.refused.dirty[row] = true
		l.saveSoon()
	}
}

// saveSoon needs st locked.
func (l *ledger) saveSoon() {
	if l.refused.timer != nil || l.closed {
		return
	}
	l.refused.timer = time.AfterFunc(refusalSave, func() {
		// A panic here would end the proxy.
		defer func() {
			if p := recover(); p != nil {
				fmt.Fprintf(os.Stderr, "fairshare: save refused requests: panic: %v\n", p)
			}
		}()
		l.saveRefusals()
	})
}

// freed ends a block now, if the limit was still expected to be full. That
// happens when somebody raises it. It needs st locked.
func (l *ledger) freed(person, why string, now time.Time) { l.fullUntil(person, why, now, now) }

func (l *ledger) fullUntil(person, why string, now, until time.Time) {
	row := l.refused.newest[refusalKey{person, why}]
	if row == nil || row.until <= now.UnixMilli() {
		return
	}
	if at := max(row.last, until.UnixMilli()); at != row.until {
		row.until = at
		l.changed(row)
	}
}

// settle follows a change of the config: a higher limit, or none, can end a
// block, and so does removing the person. It needs st locked.
func (l *ledger) settle(cfg *parsedConfig, now time.Time) {
	listed := map[string]*user{}
	for _, u := range cfg.users {
		listed[u.Name] = u
	}
	for key, row := range l.refused.newest {
		if row.until <= now.UnixMilli() {
			continue
		}
		u := listed[key.person]
		if u == nil {
			l.freed(key.person, key.why, now)
			continue
		}
		for _, b := range budgetsOf(u, true) {
			if b.why != key.why {
				continue
			}
			until := now
			if used, _ := l.spendOn(u.Name, b.window, now, b.match); b.limit > 0 && used >= b.limit {
				until = l.freesUpAt(u.Name, b.window, b.limit, now, b.match)
			}
			l.fullUntil(key.person, key.why, now, until)
		}
	}
}

// ---------- the database ----------

const refusalSchema = `
CREATE TABLE IF NOT EXISTS marks (name TEXT PRIMARY KEY, at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS refusals (
	person TEXT NOT NULL,
	reason TEXT NOT NULL,
	at INTEGER NOT NULL, -- unix milliseconds, the first refused request of these five minutes
	last INTEGER NOT NULL, -- the last one
	until INTEGER NOT NULL, -- when the limit has room again, or last if the reason isn't a dollar limit
	block INTEGER NOT NULL, -- at of the first row of the same block
	requests INTEGER NOT NULL,
	PRIMARY KEY (person, reason, at)
);
CREATE INDEX IF NOT EXISTS refusals_at ON refusals (at);`

const (
	refusalColumns = "person, reason, block, at, last, until, requests"
	// Two versions can write the same row while one replaces the other.
	putRefusal = "INSERT INTO refusals (" + refusalColumns + ") VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT (person, reason, at) DO UPDATE SET " +
		"last = max(last, excluded.last), until = excluded.until, block = min(block, excluded.block), requests = max(requests, excluded.requests)"
)

func refusalOf(r sqliteRow) refusal {
	return refusal{person: r.text(0), why: r.text(1), block: r.int(2), at: r.int(3), last: r.int(4), until: r.int(5), requests: r.int(6)}
}

// saveRefusals writes what isn't saved yet, on a connection of its own and
// without st, so no request waits for the disk. The first time it also reads
// the last days. What fails is tried again a minute later.
func (l *ledger) saveRefusals() {
	if l == nil || !l.refused.stored {
		return
	}
	r := l.refused
	r.saving.Lock()
	defer r.saving.Unlock()

	st.Lock()
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
	now, since, loaded := time.Now(), r.since, r.loaded
	unsaved := make(map[*refusal]refusal, len(r.dirty))
	for row := range r.dirty {
		unsaved[row] = *row
	}
	st.Unlock()
	if loaded && len(unsaved) == 0 {
		return
	}

	var old []refusal
	err := l.writeRefusals(unsaved, &since)
	if err == nil && !loaded {
		old, err = l.recentRefusals(now)
	}

	st.Lock()
	defer st.Unlock()
	if err != nil {
		if !r.failed {
			fmt.Fprintf(os.Stderr, "fairshare: save refused requests: %v. It tries again every minute\n", err)
		}
		r.failed = true
		l.saveSoon()
		return
	}
	r.failed = false
	for row, was := range unsaved {
		if *row == was {
			delete(r.dirty, row)
		}
	}
	if !loaded {
		r.since, r.loaded = since, true
		l.addOld(old)
		// The config may have changed while the plugin didn't run.
		if st.led == l && st.cfg != nil {
			l.settle(st.cfg, now)
		}
	}
	l.forgetRefusals(now)
	if len(r.dirty) > 0 {
		l.saveSoon()
	}
}

// writeRefusals saves rows, and when the database started to get them. since
// becomes the time that an earlier start saved, if there is one.
func (l *ledger) writeRefusals(rows map[*refusal]refusal, since *int64) error {
	db, err := sqliteOpen(l.file, true)
	if err != nil {
		return err
	}
	defer db.close()
	// As the other connection. Waiting for the disk here would keep requests from
	// being written.
	if err := db.exec("PRAGMA synchronous = NORMAL"); err != nil {
		return err
	}
	return db.transaction(func() error {
		if err := db.exec(refusalSchema); err != nil {
			return err
		}
		if err := db.query("INSERT OR IGNORE INTO marks (name, at) VALUES (?, ?)", func(sqliteRow) {}, refusalsMark, *since); err != nil {
			return err
		}
		if err := db.query("SELECT at FROM marks WHERE name = ?", func(r sqliteRow) { *since = r.int(0) }, refusalsMark); err != nil {
			return err
		}
		put, err := db.prepare(putRefusal)
		if err != nil {
			return err
		}
		defer put.close()
		for _, row := range rows {
			if err := put.run(row.person, row.why, row.block, row.at, row.last, row.until, row.requests); err != nil {
				return err
			}
		}
		return nil
	})
}

// recentRefusals reads what the reports of the last 7 days need. A block can
// last 7 days after its last refusal.
func (l *ledger) recentRefusals(now time.Time) (rows []refusal, err error) {
	err = readFile(l.file, func(db *sqliteDB) error {
		return db.query("SELECT "+refusalColumns+" FROM refusals WHERE at >= ? AND until >= ? ORDER BY at", func(r sqliteRow) { rows = append(rows, refusalOf(r)) },
			now.Add(-2*window7d).UnixMilli(), now.Add(-window7d).UnixMilli())
	})
	return rows, err
}

// addOld puts the rows from before this start in front of the others. It needs
// st locked.
func (l *ledger) addOld(old []refusal) {
	r, have, last := l.refused, map[refusal]bool{}, map[refusalKey]*refusal{}
	for person, rows := range r.rows {
		for _, row := range rows {
			have[refusal{person: person, why: row.why, at: row.at}] = true
		}
	}
	before := map[string][]*refusal{}
	for i := range old {
		row := &old[i]
		if have[refusal{person: row.person, why: row.why, at: row.at}] {
			continue
		}
		before[row.person] = append(before[row.person], row)
		key := refusalKey{row.person, row.why}
		last[key] = row
		if now := r.newest[key]; now == nil || now.at < row.at {
			r.newest[key] = row
		}
	}
	// Someone who was refused before this read may have begun a block that goes on
	// with an old one.
	for key, row := range last {
		if row.block <= l.added[key.person] {
			continue
		}
		begun := int64(0)
		for _, next := range r.rows[key.person] {
			if next.why != key.why || begun != 0 && next.block != begun {
				continue
			}
			if begun = next.block; begun >= row.until+refusalGap.Milliseconds() {
				break
			}
			if next.block != row.block {
				next.block = row.block
				l.changed(next)
			}
		}
	}
	for person, rows := range before {
		rows = append(rows, r.rows[person]...)
		r.rows[person] = rows[max(0, len(rows)-maxRefusals):]
	}
}

// forgetRefusals drops what is saved and older than 7 days from memory. It needs
// st locked.
func (l *ledger) forgetRefusals(now time.Time) {
	r, cutoff := l.refused, now.Add(-window7d).UnixMilli()
	for person, rows := range r.rows {
		rows = slices.DeleteFunc(rows, func(row *refusal) bool { return row.until < cutoff && !r.dirty[row] })
		if len(rows) == 0 {
			delete(r.rows, person)
		} else {
			r.rows[person] = rows
		}
	}
	for key, row := range r.newest {
		if row.until < cutoff {
			delete(r.newest, key)
		}
	}
}

// ---------- reports ----------

// refusedBlock is one stretch of time in which one thing kept a person out.
// Agents that try again don't make it another one, and neither does a refusal
// less than 15 minutes after its end. Times are unix seconds.
type refusedBlock struct {
	Reason   string `json:"reason"`
	From     int64  `json:"from"`     // the first refused request, also when that was before the window
	Until    int64  `json:"until"`    // when the limit has room again, or the last refused request
	Requests int64  `json:"requests"` // refused in the window
	// The times inside it when the dollar limit was full. It is absent if that is
	// all of it.
	Full [][2]int64 `json:"full,omitempty"`
}

// blocksOf puts rows in the order of their times together, by person. It keeps
// the blocks that have a refusal in the window [from, to), and those of a dollar
// limit that was full in it.
func blocksOf(rows []refusal, from, to int64) map[string][]refusedBlock {
	type blockKey struct {
		refusalKey
		block int64
	}
	at := map[blockKey]*refusedBlock{}
	var order []blockKey
	for _, row := range rows {
		key := blockKey{refusalKey{row.person, row.why}, row.block}
		b := at[key]
		if b == nil {
			b = &refusedBlock{Reason: row.why, From: row.block / 1000}
			at[key] = b
			order = append(order, key)
		}
		b.Until = row.until
		// Each refusal knows better than the one before when the limit has room.
		if n := len(b.Full); n > 0 && row.at <= b.Full[n-1][1] {
			b.Full[n-1][1] = row.until
		} else {
			b.Full = append(b.Full, [2]int64{row.at, row.until})
		}
		if row.at >= from && row.at < to {
			b.Requests += row.requests
		}
	}
	out := map[string][]refusedBlock{}
	for _, key := range order {
		b := *at[key]
		dollars := strings.Contains(b.Reason, "limit_")
		full := dollars && slices.ContainsFunc(b.Full, func(f [2]int64) bool { return f[0] < to && f[1] > from })
		if b.Requests == 0 && !full {
			continue
		}
		b.Until /= 1000
		for i := range b.Full {
			b.Full[i][0] /= 1000
			b.Full[i][1] /= 1000
		}
		if !dollars || len(b.Full) == 1 && b.Full[0][0] == b.From {
			b.Full = nil
		}
		out[key.person] = append(out[key.person], b)
	}
	return out
}

// refusedLately is what one person was refused in the last 7 days, and since
// when that is recorded. since is 0 while the plugin doesn't know. It needs st
// locked.
func (l *ledger) refusedLately(person string, now time.Time) (blocks []refusedBlock, since int64) {
	if !l.refused.loaded {
		return nil, 0
	}
	var rows []refusal
	for _, row := range l.refused.rows[person] {
		if row.block > l.added[person] {
			rows = append(rows, *row)
		}
	}
	return blocksOf(rows, now.Add(-window7d).UnixMilli(), now.UnixMilli()+1)[person], l.refused.since / 1000
}

// takeRefusals copies the refusals that a history read can't find in the
// database. It needs st locked.
func (h *historyRead) takeRefusals(l *ledger) {
	r := l.refused
	if !r.loaded {
		return
	}
	h.refusedSince = r.since
	mine := func(row *refusal) bool {
		return h.everyone || row.person == h.me.Name && row.block > h.added[row.person]
	}
	if r.stored {
		for row := range r.dirty {
			if mine(row) {
				h.refusals = append(h.refusals, *row)
			}
		}
		return
	}
	for _, rows := range r.rows {
		for _, row := range rows {
			if mine(row) {
				h.refusals = append(h.refusals, *row)
			}
		}
	}
}

// readRefusals adds what the database has. The rows of a block that go on after
// the window say when it ended. The rest of the history doesn't depend on it, so
// a failure only leaves the refusals out.
func (h *historyRead) readRefusals(db *sqliteDB) {
	if h.refusedSince == 0 {
		return
	}
	only, args := "", []any{h.from - window7d.Milliseconds(), h.end}
	if !h.everyone {
		only, args = " AND person = ? AND block > ?", append(args, h.me.Name, h.added[h.me.Name])
	}
	newer := map[refusal]bool{}
	for _, row := range h.refusals {
		newer[refusal{person: row.person, why: row.why, at: row.at}] = true
	}
	err := db.query("SELECT "+refusalColumns+" FROM refusals WHERE at >= ? AND block < ?"+only, func(r sqliteRow) {
		if row := refusalOf(r); !newer[refusal{person: row.person, why: row.why, at: row.at}] {
			h.refusals = append(h.refusals, row)
		}
	}, args...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fairshare: read refused requests: %v\n", err)
		h.refusals, h.refusedSince = nil, 0
	}
}

// refusedIn puts the refusals of the window together.
func (h *historyRead) refusedIn() map[string][]refusedBlock {
	slices.SortFunc(h.refusals, func(a, b refusal) int { return cmp.Compare(a.at, b.at) })
	return blocksOf(h.refusals, h.from, h.end)
}
