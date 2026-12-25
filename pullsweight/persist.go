package main

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// schemaVersion is the database layout this plugin writes. A newer layout,
// from a later version, is moved aside rather than read. Version 2 has the
// tables of version 1. The number is new because versions of the plugin that
// write 1 delete old rows, so they must not open a database that keeps them.
const schemaVersion = 2

// schema is the plugin's database. Hours are Unix times of the hour's start,
// so datetime(hour, 'unixepoch') reads them. A person is the core's caller
// scope, a SHA-256 hash; the page names Fair Share people by hashing their
// names the same way.
const schema = `
PRAGMA journal_mode = WAL;
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL) WITHOUT ROWID;

-- Every tool call the agents finished, per hour, person, agent, tool and
-- detail (the shell program, skill or subagent type).
CREATE TABLE IF NOT EXISTS tool_calls (
  hour INTEGER NOT NULL, person TEXT NOT NULL, agent TEXT NOT NULL, tool TEXT NOT NULL, detail TEXT NOT NULL,
  calls INTEGER NOT NULL, errors INTEGER NOT NULL, bytes INTEGER NOT NULL, denied INTEGER NOT NULL,
  PRIMARY KEY (hour, person, agent, tool, detail)) WITHOUT ROWID;

-- The same calls added up per plugin: kind is plugin (a Claude Code plugin,
-- with its MCP tools, skills, subagents and commands), mcp (an MCP server),
-- builtin or commands. name is the plugin or server.
CREATE TABLE IF NOT EXISTS plugin_usage (
  hour INTEGER NOT NULL, person TEXT NOT NULL, agent TEXT NOT NULL, kind TEXT NOT NULL, name TEXT NOT NULL,
  calls INTEGER NOT NULL, errors INTEGER NOT NULL, bytes INTEGER NOT NULL, denied INTEGER NOT NULL,
  PRIMARY KEY (hour, person, agent, kind, name)) WITHOUT ROWID;

-- Calls an agent didn't run. reason is prompt, auto, rule or hook.
CREATE TABLE IF NOT EXISTS denials (
  hour INTEGER NOT NULL, person TEXT NOT NULL, agent TEXT NOT NULL, tool TEXT NOT NULL, detail TEXT NOT NULL, reason TEXT NOT NULL,
  calls INTEGER NOT NULL,
  PRIMARY KEY (hour, person, agent, tool, detail, reason)) WITHOUT ROWID;

-- From teammates' local reports: shell commands rtk's hook rewrote or let
-- through, rtk's own token savings, and what context-mode kept out of the
-- model's context, by context-mode's event type.
CREATE TABLE IF NOT EXISTS rtk_commands (
  hour INTEGER NOT NULL, person TEXT NOT NULL, program TEXT NOT NULL,
  rewritten INTEGER NOT NULL, passed INTEGER NOT NULL,
  PRIMARY KEY (hour, person, program)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS rtk_savings (
  hour INTEGER NOT NULL, person TEXT NOT NULL, tokens INTEGER NOT NULL, commands INTEGER NOT NULL,
  PRIMARY KEY (hour, person)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS ctx_savings (
  hour INTEGER NOT NULL, person TEXT NOT NULL, session TEXT NOT NULL, kind TEXT NOT NULL,
  events INTEGER NOT NULL, bytes_kept_out INTEGER NOT NULL, bytes_returned INTEGER NOT NULL,
  PRIMARY KEY (hour, person, session, kind)) WITHOUT ROWID;

-- Chats: one per agent session, keyed by a hash of the person and session
-- ID. toolset is the largest set of tool definitions the chat was offered.
CREATE TABLE IF NOT EXISTS chats (
  id TEXT PRIMARY KEY, person TEXT NOT NULL, agent TEXT NOT NULL, first INTEGER NOT NULL, last INTEGER NOT NULL,
  requests INTEGER NOT NULL, toolset TEXT NOT NULL, tools INTEGER NOT NULL, rtk_rewritten INTEGER NOT NULL, rtk_last INTEGER NOT NULL) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS chats_last ON chats (last);
CREATE TABLE IF NOT EXISTS chat_tools (
  chat TEXT NOT NULL, tool TEXT NOT NULL, detail TEXT NOT NULL, calls INTEGER NOT NULL, last INTEGER NOT NULL,
  PRIMARY KEY (chat, tool, detail)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS toolsets (
  id TEXT NOT NULL, pos INTEGER NOT NULL, tool TEXT NOT NULL, bytes INTEGER NOT NULL,
  PRIMARY KEY (id, pos)) WITHOUT ROWID;

-- Since version 0.5.0: which chats were active in which hour, so that the chats
-- of any time can be counted. A row with a tool says that the chat called it. A
-- row with neither tool nor detail says that it sent a request, and toolset is
-- the set it had by then. A row with the detail rtk and no tool says that rtk
-- rewrote a command of the chat.
CREATE TABLE IF NOT EXISTS chat_hours (
  hour INTEGER NOT NULL, chat TEXT NOT NULL, tool TEXT NOT NULL, detail TEXT NOT NULL, toolset TEXT NOT NULL,
  PRIMARY KEY (hour, chat, tool, detail)) WITHOUT ROWID;
-- chat_hours_since in meta says from when chat_hours has every chat. An older
-- version of the plugin saves without filling it. Every version writes since
-- when it saves, so this makes the next one that fills chat_hours start over.
CREATE TRIGGER IF NOT EXISTS chat_hours_gap AFTER INSERT ON meta WHEN NEW.key = 'since'
BEGIN DELETE FROM meta WHERE key = 'chat_hours_since'; END;

-- Hashes of call IDs already counted, and when. seen is the one table whose
-- rows go, after a day: it only keeps a resent request from counting twice.
CREATE TABLE IF NOT EXISTS seen (id TEXT PRIMARY KEY, at INTEGER NOT NULL) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS rtk_seen (id TEXT PRIMARY KEY, at INTEGER NOT NULL) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS reporters (person TEXT PRIMARY KEY, at INTEGER NOT NULL) WITHOUT ROWID;
`

// dirtySet is what changed since the last write.
type dirtySet struct {
	hours    map[aggKey]bool
	plugins  map[pluginKey]bool
	denials  map[denyKey]bool
	chats    map[string]bool
	toolsets map[string]bool
	seen     map[string]bool
	rtk      map[rtkKey]bool
	saved    map[savedKey]bool
	ctx      map[ctxKey]bool
	rtkSeen  map[string]bool
	reported map[string]bool
	meta     bool
	// Rows of chat_hours. Memory has them only until they are saved, so they
	// are here with their tool sets.
	chatHours map[chatHour]string
}

func newDirtySet() dirtySet {
	return dirtySet{hours: map[aggKey]bool{}, plugins: map[pluginKey]bool{}, denials: map[denyKey]bool{}, chats: map[string]bool{},
		toolsets: map[string]bool{}, seen: map[string]bool{}, rtk: map[rtkKey]bool{}, saved: map[savedKey]bool{}, ctx: map[ctxKey]bool{},
		rtkSeen: map[string]bool{}, reported: map[string]bool{}, chatHours: map[chatHour]string{}}
}

func (s dirtySet) empty() bool {
	return !s.meta && len(s.hours)+len(s.plugins)+len(s.denials)+len(s.chats)+len(s.toolsets)+len(s.seen)+
		len(s.rtk)+len(s.saved)+len(s.ctx)+len(s.rtkSeen)+len(s.reported)+len(s.chatHours) == 0
}

// merge adds o's keys to s, for a batch that failed to write.
func (s dirtySet) merge(o dirtySet) dirtySet {
	for k := range o.hours {
		s.hours[k] = true
	}
	for k := range o.plugins {
		s.plugins[k] = true
	}
	for k := range o.denials {
		s.denials[k] = true
	}
	for k := range o.chats {
		s.chats[k] = true
	}
	for k := range o.toolsets {
		s.toolsets[k] = true
	}
	for k := range o.seen {
		s.seen[k] = true
	}
	for k := range o.rtk {
		s.rtk[k] = true
	}
	for k := range o.saved {
		s.saved[k] = true
	}
	for k := range o.ctx {
		s.ctx[k] = true
	}
	for k := range o.rtkSeen {
		s.rtkSeen[k] = true
	}
	for k := range o.reported {
		s.reported[k] = true
	}
	for k, set := range o.chatHours {
		if _, ok := s.chatHours[k]; !ok { // s has the newer ones
			s.chatHours[k] = set
		}
	}
	s.meta = s.meta || o.meta
	return s
}

// batch is one write: the rows that changed, copied out of the maps. Every
// row replaces the one in the database, so it carries full totals.
type batch struct {
	keys    dirtySet
	seenCut int64
	since   int64
	exact   int64
	rows    map[string][][]any // by insert statement
	chats   map[string]*chat
	late    []lateRow

	// What writeBatch found in the database, for finish to add to memory.
	earlier  map[string]*chat // the stored part of chats that weren't in memory
	toolsets map[string][]offered
	lateRTK  map[string]use // by chat, from late rows that count
}

const (
	insToolCalls = "INSERT OR REPLACE INTO tool_calls VALUES (?,?,?,?,?,?,?,?,?)"
	insPlugins   = "INSERT OR REPLACE INTO plugin_usage VALUES (?,?,?,?,?,?,?,?,?)"
	insDenials   = "INSERT OR REPLACE INTO denials VALUES (?,?,?,?,?,?,?)"
	insRTK       = "INSERT OR REPLACE INTO rtk_commands VALUES (?,?,?,?,?)"
	insSaved     = "INSERT OR REPLACE INTO rtk_savings VALUES (?,?,?,?)"
	insCtx       = "INSERT OR REPLACE INTO ctx_savings VALUES (?,?,?,?,?,?,?)"
	insChats     = "INSERT OR REPLACE INTO chats VALUES (?,?,?,?,?,?,?,?,?,?)"
	insChatTools = "INSERT OR REPLACE INTO chat_tools VALUES (?,?,?,?,?)"
	insToolsets  = "INSERT OR REPLACE INTO toolsets VALUES (?,?,?,?)"
	insSeen      = "INSERT OR REPLACE INTO seen VALUES (?,?)"
	insRTKSeen   = "INSERT OR REPLACE INTO rtk_seen VALUES (?,?)"
	insReporters = "INSERT OR REPLACE INTO reporters VALUES (?,?)"
	insChatHours = "INSERT OR REPLACE INTO chat_hours VALUES (?,?,?,?,?)"
)

// takeBatch copies out what changed, for writeBatch. Pass the outcome to
// finish. The caller holds st. Without a database it only prunes, and returns
// nil.
func (d *db) takeBatch(now time.Time) *batch {
	b := &batch{keys: d.dirty, seenCut: now.Add(-seenTTL).Unix(), since: d.since, exact: d.exact, rows: map[string][][]any{}, chats: map[string]*chat{},
		late: d.late, earlier: map[string]*chat{}, toolsets: map[string][]offered{}, lateRTK: map[string]use{}}
	d.dirty, d.late = newDirtySet(), nil
	if d.store == nil {
		d.prune(now)
		return nil
	}
	d.writing = b.keys
	add := func(stmt string, row ...any) { b.rows[stmt] = append(b.rows[stmt], row) }
	for k := range b.keys.hours {
		if a := d.hours[k]; a != nil {
			add(insToolCalls, k.Hour*3600, k.Person, k.Client, k.Tool, k.Detail, a.Calls, a.Errors, a.Bytes, a.Denied)
		}
	}
	for k := range b.keys.plugins {
		if a := d.plugins[k]; a != nil {
			add(insPlugins, k.Hour*3600, k.Person, k.Client, k.Kind, k.Name, a.Calls, a.Errors, a.Bytes, a.Denied)
		}
	}
	for k := range b.keys.denials {
		if n, ok := d.denials[k]; ok {
			add(insDenials, k.Hour*3600, k.Person, k.Client, k.Tool, k.Detail, k.Reason, n)
		}
	}
	for k := range b.keys.rtk {
		if n := d.rtk[k]; n != nil {
			add(insRTK, k.Hour*3600, k.Person, k.Program, n[0], n[1])
		}
	}
	for k := range b.keys.saved {
		if n, ok := d.saved[k]; ok {
			add(insSaved, k.Hour*3600, k.Person, n[0], n[1])
		}
	}
	for k := range b.keys.ctx {
		if n, ok := d.ctx[k]; ok {
			add(insCtx, k.Hour*3600, k.Person, k.Session, k.Kind, n[0], n[1], n[2])
		}
	}
	for id := range b.keys.chats {
		if c := d.chats[id]; c != nil {
			b.chats[id] = c.clone()
		}
	}
	for h := range b.keys.toolsets {
		for i, t := range d.toolsets[h] {
			add(insToolsets, h, i, t.Name, t.Bytes)
		}
	}
	for id := range b.keys.seen {
		if t, ok := d.seen[id]; ok {
			add(insSeen, id, t)
		}
	}
	for id := range b.keys.rtkSeen {
		if t, ok := d.rtkSeen[id]; ok {
			add(insRTKSeen, id, t)
		}
	}
	for p := range b.keys.reported {
		if t, ok := d.reported[p]; ok {
			add(insReporters, p, t)
		}
	}
	for k, set := range b.keys.chatHours {
		add(insChatHours, k.Hour*3600, k.Chat, k.Tool, k.Detail, set)
	}
	return b
}

// finish brings memory in line with a write: what failed goes in the next
// batch, and after a success memory lets go of what is old. The caller holds
// st.
func (d *db) finish(b *batch, err error, now time.Time) {
	d.writing = dirtySet{}
	if err != nil {
		d.dirty = d.dirty.merge(b.keys)
		d.late = append(b.late, d.late...)
		return
	}
	for id := range b.chats {
		c := d.chats[id]
		if c == nil || c.Stored {
			continue
		}
		if o := b.earlier[id]; o != nil {
			c.absorb(o)
		}
		c.Stored = true
	}
	for h, tools := range b.toolsets {
		d.toolsets[h] = tools
	}
	for id, u := range b.lateRTK {
		// A chat that isn't Stored gets these with its earlier part.
		if c := d.chats[id]; c != nil && c.Stored {
			c.RTK = c.RTK.plus(u)
		}
	}
	d.prune(now)
}

// writeBatch writes a batch in one transaction. It runs without st, under
// storeMu, so the request path and the page never wait for the disk.
func writeBatch(s *sqliteDB, b *batch) (err error) {
	if err := s.exec("BEGIN IMMEDIATE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = s.exec("ROLLBACK")
		}
	}()
	// In this order, because writing since deletes the other one.
	if err := s.exec(fmt.Sprintf("INSERT OR REPLACE INTO meta VALUES ('since', '%d'); INSERT OR REPLACE INTO meta VALUES ('chat_hours_since', '%d')", b.since, b.exact)); err != nil {
		return err
	}
	add := func(stmt string, row ...any) { b.rows[stmt] = append(b.rows[stmt], row) }
	for id, c := range b.chats {
		if !c.Stored {
			o, err := storedChat(s, id)
			if err != nil {
				return err
			}
			if o != nil {
				c.absorb(o)
				b.earlier[id] = o
				if b.toolsets[o.Toolset], err = storedToolset(s, o.Toolset); err != nil {
					return err
				}
			}
		}
		add(insChats, id, c.Person, c.Client, c.First, c.Last, c.Requests, c.Toolset, c.Tools, c.RTK[0], c.RTK[1])
		for k, u := range c.Used {
			tool, detail, _ := strings.Cut(k, "\x00")
			add(insChatTools, id, tool, detail, u[0], u[1])
		}
	}
	for q, rows := range b.rows {
		st, err := s.prepare(q)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if err := st.run(r...); err != nil {
				st.close()
				return err
			}
		}
		st.close()
	}
	if err := writeLate(s, b); err != nil {
		return err
	}
	if err := s.exec(fmt.Sprintf("DELETE FROM seen WHERE at < %d", b.seenCut)); err != nil {
		return err
	}
	return s.exec("COMMIT")
}

// writeLate adds the commands from local reports that are older than memory
// holds and weren't counted before to the totals in the database.
func writeLate(s *sqliteDB, b *batch) error {
	for _, r := range b.late {
		dup := false
		if err := s.query("SELECT 1 FROM rtk_seen WHERE id = ?", func(sqliteRow) { dup = true }, r.seen); err != nil {
			return err
		}
		if dup {
			continue
		}
		rewritten, passed := 0, 1
		if r.rewritten {
			rewritten, passed = 1, 0
			b.lateRTK[r.chat] = b.lateRTK[r.chat].plus(use{1, r.at})
		}
		for _, x := range []struct {
			q    string
			args []any
		}{
			{insRTKSeen, []any{r.seen, r.at}},
			{"INSERT OR IGNORE INTO rtk_commands VALUES (?,?,?,0,0)", []any{r.key.Hour * 3600, r.key.Person, r.key.Program}},
			{"UPDATE rtk_commands SET rewritten = rewritten + ?, passed = passed + ? WHERE hour = ? AND person = ? AND program = ?",
				[]any{rewritten, passed, r.key.Hour * 3600, r.key.Person, r.key.Program}},
			{"UPDATE chats SET rtk_rewritten = rtk_rewritten + ?, rtk_last = max(rtk_last, ?) WHERE id = ? AND ? = 1", []any{rewritten, r.at, r.chat, rewritten}},
			{"INSERT OR REPLACE INTO chat_hours SELECT ?, id, '', ?, '' FROM chats WHERE id = ? AND ? = 1", []any{r.key.Hour * 3600, rtkRewrote, r.chat, rewritten}},
		} {
			st, err := s.prepare(x.q)
			if err != nil {
				return err
			}
			err = st.run(x.args...)
			st.close()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

const chatColumns = "id, person, agent, first, last, requests, toolset, tools, rtk_rewritten, rtk_last"

func chatOf(r sqliteRow) *chat {
	return &chat{Person: r.text(1), Client: r.text(2), First: r.int(3), Last: r.int(4), Requests: r.int(5),
		Toolset: r.text(6), Tools: int(r.int(7)), RTK: use{r.int(8), r.int(9)}, Stored: true}
}

func (c *chat) addTool(tool, detail string, u use) {
	if c.Used == nil {
		c.Used = map[string]use{}
	}
	k := tool + "\x00" + detail
	c.Used[k] = c.Used[k].plus(u)
}

// storedChat reads one chat from the database, or nil.
func storedChat(s *sqliteDB, id string) (*chat, error) {
	var c *chat
	err := s.query("SELECT "+chatColumns+" FROM chats WHERE id = ?", func(r sqliteRow) { c = chatOf(r) }, id)
	if err != nil || c == nil {
		return nil, err
	}
	return c, s.query("SELECT tool, detail, calls, last FROM chat_tools WHERE chat = ?", func(r sqliteRow) {
		c.addTool(r.text(0), r.text(1), use{r.int(2), r.int(3)})
	}, id)
}

func storedToolset(s *sqliteDB, id string) ([]offered, error) {
	var out []offered
	err := s.query("SELECT tool, bytes FROM toolsets WHERE id = ? ORDER BY pos", func(r sqliteRow) {
		out = append(out, offered{Name: r.text(0), Bytes: int(r.int(1))})
	}, id)
	return out, err
}

// errNewer is a database from a later version of the plugin.
var errNewer = errors.New("a newer version of the plugin wrote it")

// openDB opens the database at path and reads its last memorySpan into memory. A
// damaged file, or one from a newer version, is renamed aside and the plugin
// starts empty, so it never keeps the plugin from loading. The returned note says
// what happened. With any other error, such as a lock or a full disk, the file
// stays and the plugin doesn't load, because the counts in it are fine.
// Without a SQLite library the plugin keeps counts in memory only.
func openDB(path string, now time.Time) (*db, string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, "", err
	}
	d := newDB(path)
	s, err := sqliteOpen(path)
	if errors.Is(err, errNoSQLite) {
		return d, err.Error(), nil
	}
	if err != nil {
		return nil, "", err
	}
	if bad := load(s, d, now); bad != nil {
		s.close()
		if !unreadable(bad) && !errors.Is(bad, errNewer) {
			return nil, "", fmt.Errorf("pullsweight: open %s: %w", path, bad)
		}
		aside := fmt.Sprintf("%s.unreadable-%d", path, now.Unix())
		for _, ext := range []string{"", "-wal", "-shm"} {
			if _, serr := os.Stat(path + ext); serr == nil {
				if rerr := os.Rename(path+ext, aside+ext); rerr != nil {
					return nil, "", fmt.Errorf("%w, and moving it aside failed: %v", bad, rerr)
				}
			}
		}
		d = newDB(path)
		if s, err = sqliteOpen(path); err != nil {
			return nil, "", err
		}
		if err := load(s, d, now); err != nil {
			s.close()
			return nil, "", err
		}
		d.store = s
		return d, fmt.Sprintf("pullsweight: %s couldn't be read (%v). The plugin moved it to %s and started a new database", path, bad, aside), nil
	}
	d.store = s
	_ = os.Chmod(path, 0o600)
	return d, "", nil
}

// load creates the tables if needed and reads the last memorySpan into d.
func load(s *sqliteDB, d *db, now time.Time) error {
	if err := s.exec(schema); err != nil {
		return err
	}
	version := ""
	if err := s.query("SELECT value FROM meta WHERE key = 'schema'", func(r sqliteRow) { version = r.text(0) }); err != nil {
		return err
	}
	switch version {
	case "":
		if err := s.exec(fmt.Sprintf("INSERT INTO meta VALUES ('schema', '%d')", schemaVersion)); err != nil {
			return err
		}
	case "1":
		if err := s.exec(fmt.Sprintf("UPDATE meta SET value = '%d' WHERE key = 'schema'", schemaVersion)); err != nil {
			return err
		}
	case fmt.Sprint(schemaVersion):
	default:
		return fmt.Errorf("%w: it has database version %s, and this plugin reads version %d", errNewer, version, schemaVersion)
	}
	if err := s.query("SELECT value FROM meta WHERE key = 'since'", func(r sqliteRow) { fmt.Sscan(r.text(0), &d.since) }); err != nil {
		return err
	}
	if err := s.query("SELECT value FROM meta WHERE key = 'chat_hours_since'", func(r sqliteRow) { fmt.Sscan(r.text(0), &d.exact) }); err != nil {
		return err
	}
	if d.exact == 0 || d.exact > now.Unix()+3600 { // or the clock was ahead
		// An older version may have counted chats in the current hour.
		d.exact = now.Unix() / 3600 * 3600
		if err := s.query("SELECT 1 FROM chats LIMIT 1", func(sqliteRow) { d.exact += 3600 }); err != nil {
			return err
		}
	}
	d.from = now.Add(-memorySpan).Unix() / 3600
	start := d.from * 3600
	if err := readHours(s, d, start, math.MaxInt64); err != nil {
		return err
	}
	if err := readChats(s, d, start, math.MaxInt64); err != nil {
		return err
	}
	if err := s.query("SELECT person, at FROM reporters", func(r sqliteRow) { d.reported[r.text(0)] = r.int(1) }); err != nil {
		return err
	}
	for k := range d.rtk {
		d.reportOn(k.Person, k.Hour)
	}
	for k := range d.saved {
		d.reportOn(k.Person, k.Hour)
	}
	for k := range d.ctx {
		d.reportOn(k.Person, k.Hour)
	}
	err := readRows(s, start, math.MaxInt64, []rowStep{
		{"SELECT hour, person, agent, kind, name, calls, errors, bytes, denied FROM plugin_usage WHERE hour >= ?1 AND hour < ?2", func(r sqliteRow) {
			d.plugins[pluginKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3), r.text(4)}] = &agg{r.int(5), r.int(6), r.int(7), r.int(8)}
		}},
		{"SELECT id, at FROM seen WHERE at >= ?1 AND at < ?2", func(r sqliteRow) { d.seen[r.text(0)] = r.int(1) }},
		{"SELECT id, at FROM rtk_seen WHERE at >= ?1 AND at < ?2", func(r sqliteRow) { d.rtkSeen[r.text(0)] = r.int(1) }},
	})
	if err != nil {
		return err
	}
	return readGrowth(s, d, start)
}

// readGrowth finds the chats whose tool set changed since start, and notes what
// they were offered only later.
func readGrowth(s *sqliteDB, d *db, start int64) error {
	type change struct {
		chat, old, set string
		at             int64
	}
	var changes []change
	sets := map[string]string{} // each chat's set so far
	if err := s.query("SELECT hour, chat, toolset FROM chat_hours WHERE hour >= ? AND tool = '' AND detail = '' ORDER BY hour", func(r sqliteRow) {
		id, set := r.text(1), r.text(2)
		if old, ok := sets[id]; ok && old != set {
			changes = append(changes, change{id, old, set, r.int(0)})
		}
		sets[id] = set
	}, start); err != nil {
		return err
	}
	for _, x := range changes {
		for _, h := range []string{x.old, x.set} {
			if h != "" && d.toolsets[h] == nil {
				tools, err := storedToolset(s, h)
				if err != nil {
					return err
				}
				d.toolsets[h] = tools
			}
		}
		if c := d.chats[x.chat]; c != nil {
			c.grew(d.toolsets[x.old], d.toolsets[x.set], x.at)
		}
	}
	return nil
}

// rowStep reads one table's rows. ?1 is the first moment to read, in Unix
// seconds, and ?2 the one to stop before.
type rowStep struct {
	q   string
	row func(r sqliteRow)
}

func readRows(s *sqliteDB, from, to int64, steps []rowStep) error {
	for _, x := range steps {
		if err := s.query(x.q, x.row, from, to); err != nil {
			return err
		}
	}
	return nil
}

// addMissing puts a row in m unless m has it. A report for the past starts from
// the rows that aren't saved yet, and those are newer.
func addMissing[K comparable, V any](m map[K]V, k K, v V) {
	if _, ok := m[k]; !ok {
		m[k] = v
	}
}

// readHours reads the hourly counts between two moments into d.
func readHours(s *sqliteDB, d *db, from, to int64) error {
	return readRows(s, from, to, []rowStep{
		{"SELECT hour, person, agent, tool, detail, calls, errors, bytes, denied FROM tool_calls WHERE hour >= ?1 AND hour < ?2", func(r sqliteRow) {
			addMissing(d.hours, aggKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3), r.text(4)}, &agg{r.int(5), r.int(6), r.int(7), r.int(8)})
		}},
		{"SELECT hour, person, agent, tool, detail, reason, calls FROM denials WHERE hour >= ?1 AND hour < ?2", func(r sqliteRow) {
			addMissing(d.denials, denyKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3), r.text(4), r.text(5)}, r.int(6))
		}},
		{"SELECT hour, person, program, rewritten, passed FROM rtk_commands WHERE hour >= ?1 AND hour < ?2", func(r sqliteRow) {
			addMissing(d.rtk, rtkKey{r.int(0) / 3600, r.text(1), r.text(2)}, &rtkCount{r.int(3), r.int(4)})
		}},
		{"SELECT hour, person, tokens, commands FROM rtk_savings WHERE hour >= ?1 AND hour < ?2", func(r sqliteRow) {
			addMissing(d.saved, savedKey{r.int(0) / 3600, r.text(1)}, rtkCount{r.int(2), r.int(3)})
		}},
		{"SELECT hour, person, session, kind, events, bytes_kept_out, bytes_returned FROM ctx_savings WHERE hour >= ?1 AND hour < ?2", func(r sqliteRow) {
			addMissing(d.ctx, ctxKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3)}, ctxCount{r.int(4), r.int(5), r.int(6)})
		}},
	})
}

const (
	// chatsBetween are the chats that can have sent a request between ?1 and ?2.
	chatsBetween = "FROM chats WHERE last >= ?1 AND first < ?2"
	// chatsSeen are the chats that chat_hours has between ?1 and ?2.
	chatsSeen = "FROM chats WHERE id IN (SELECT chat FROM chat_hours WHERE hour >= ?1 AND hour < ?2)"
)

// readChats reads the chats that can have sent a request between two moments
// into d, with their tools and tool sets.
func readChats(s *sqliteDB, d *db, from, to int64) error {
	unsaved, parts := maps.Clone(d.chats), map[string]bool{}
	return readRows(s, from, to, []rowStep{
		{"SELECT " + chatColumns + " " + chatsBetween, func(r sqliteRow) {
			id, o := r.text(0), chatOf(r)
			c := unsaved[id]
			switch {
			case c == nil:
				d.chats[id] = o
			case !c.Stored && o.Last < c.Last: // the part from before the chat left memory
				c.absorb(o)
				c.Stored, parts[id] = true, true
			case !c.Stored: // a save has added the two up by now
				d.chats[id] = o
				delete(unsaved, id)
			}
		}},
		{"SELECT chat, tool, detail, calls, last FROM chat_tools WHERE chat IN (SELECT id " + chatsBetween + ")", func(r sqliteRow) {
			id := r.text(0)
			if c := d.chats[id]; c != nil && (unsaved[id] == nil || parts[id]) {
				c.addTool(r.text(1), r.text(2), use{r.int(3), r.int(4)})
			}
		}},
		readToolsets(d, "SELECT toolset "+chatsBetween),
	})
}

// readChatHours reads the rows of chat_hours between two moments into d, with
// their chats and tool sets. These chats come without their tools, which the
// rows have.
func readChatHours(s *sqliteDB, d *db, from, to int64) error {
	return readRows(s, from, to, []rowStep{
		{"SELECT hour, chat, tool, detail, toolset FROM chat_hours WHERE hour >= ?1 AND hour < ?2", func(r sqliteRow) {
			addMissing(d.chatHours, chatHour{r.int(0) / 3600, r.text(1), r.text(2), r.text(3)}, r.text(4))
		}},
		{"SELECT " + chatColumns + " " + chatsSeen, func(r sqliteRow) { addMissing(d.chats, r.text(0), chatOf(r)) }},
		readToolsets(d, "SELECT toolset FROM chat_hours WHERE hour >= ?1 AND hour < ?2"),
	})
}

func readToolsets(d *db, ids string) rowStep {
	return rowStep{"SELECT id, tool, bytes, pos FROM toolsets WHERE id IN (" + ids + ") ORDER BY id, pos", func(r sqliteRow) {
		if id, pos := r.text(0), int(r.int(3)); pos == len(d.toolsets[id]) { // not there yet
			d.toolsets[id] = append(d.toolsets[id], offered{Name: r.text(1), Bytes: int(r.int(2))})
		}
	}}
}
