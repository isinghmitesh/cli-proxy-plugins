package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// schemaVersion is the database layout this plugin writes. A newer layout,
// from a later version, is moved aside rather than read.
const schemaVersion = 1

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
CREATE TABLE IF NOT EXISTS chat_tools (
  chat TEXT NOT NULL, tool TEXT NOT NULL, detail TEXT NOT NULL, calls INTEGER NOT NULL, last INTEGER NOT NULL,
  PRIMARY KEY (chat, tool, detail)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS toolsets (
  id TEXT NOT NULL, pos INTEGER NOT NULL, tool TEXT NOT NULL, bytes INTEGER NOT NULL,
  PRIMARY KEY (id, pos)) WITHOUT ROWID;

-- Hashes of call IDs already counted, and when.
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
}

func newDirtySet() dirtySet {
	return dirtySet{hours: map[aggKey]bool{}, plugins: map[pluginKey]bool{}, denials: map[denyKey]bool{}, chats: map[string]bool{},
		toolsets: map[string]bool{}, seen: map[string]bool{}, rtk: map[rtkKey]bool{}, saved: map[savedKey]bool{}, ctx: map[ctxKey]bool{},
		rtkSeen: map[string]bool{}, reported: map[string]bool{}}
}

func (s dirtySet) empty() bool {
	return !s.meta && len(s.hours)+len(s.plugins)+len(s.denials)+len(s.chats)+len(s.toolsets)+len(s.seen)+
		len(s.rtk)+len(s.saved)+len(s.ctx)+len(s.rtkSeen)+len(s.reported) == 0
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
	s.meta = s.meta || o.meta
	return s
}

// batch is one write: the rows that changed, copied out of the maps, and
// the cutoffs for old rows.
type batch struct {
	keys    dirtySet
	cut     int64 // drop hours and chats before this Unix time
	seenCut int64
	since   int64
	rows    map[string][][]any // by insert statement
	chats   map[string][][]any // a chat's chat_tools rows, which replace its old ones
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
)

// takeBatch prunes old data and copies out what changed, for writeBatch.
// The caller holds st. It returns nil when there is nothing to write.
func (d *db) takeBatch(now time.Time, keep time.Duration) *batch {
	d.prune(now, keep)
	cut := now.Add(-keep).Unix()
	b := &batch{keys: d.dirty, cut: cut, seenCut: now.Add(-seenTTL).Unix(), since: d.since, rows: map[string][][]any{}, chats: map[string][][]any{}}
	d.dirty = newDirtySet()
	if d.store == nil {
		return nil
	}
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
		c := d.chats[id]
		if c == nil {
			continue
		}
		add(insChats, id, c.Person, c.Client, c.First, c.Last, c.Requests, c.Toolset, c.Tools, c.RTK[0], c.RTK[1])
		tools := [][]any{}
		for k, u := range c.Used {
			tool, detail, _ := strings.Cut(k, "\x00")
			tools = append(tools, []any{id, tool, detail, u[0], u[1]})
		}
		b.chats[id] = tools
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
	return b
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
	prune := []string{
		fmt.Sprintf("DELETE FROM tool_calls WHERE hour + 3599 < %d", b.cut),
		fmt.Sprintf("DELETE FROM plugin_usage WHERE hour + 3599 < %d", b.cut),
		fmt.Sprintf("DELETE FROM denials WHERE hour + 3599 < %d", b.cut),
		fmt.Sprintf("DELETE FROM rtk_commands WHERE hour + 3599 < %d", b.cut),
		fmt.Sprintf("DELETE FROM rtk_savings WHERE hour + 3599 < %d", b.cut),
		fmt.Sprintf("DELETE FROM ctx_savings WHERE hour + 3599 < %d", b.cut),
		fmt.Sprintf("DELETE FROM chats WHERE last < %d", b.cut),
		"DELETE FROM chat_tools WHERE chat NOT IN (SELECT id FROM chats)",
		"DELETE FROM toolsets WHERE id NOT IN (SELECT toolset FROM chats)",
		fmt.Sprintf("DELETE FROM seen WHERE at < %d", b.seenCut),
		fmt.Sprintf("DELETE FROM rtk_seen WHERE at < %d", b.cut),
		fmt.Sprintf("DELETE FROM reporters WHERE at < %d", b.cut),
	}
	for _, q := range prune {
		if err := s.exec(q); err != nil {
			return err
		}
	}
	if err := s.exec(fmt.Sprintf("INSERT OR REPLACE INTO meta VALUES ('since', '%d')", b.since)); err != nil {
		return err
	}
	if len(b.chats) > 0 {
		del, err := s.prepare("DELETE FROM chat_tools WHERE chat = ?")
		if err != nil {
			return err
		}
		for id, tools := range b.chats {
			if err := del.run(id); err != nil {
				del.close()
				return err
			}
			b.rows[insChatTools] = append(b.rows[insChatTools], tools...)
		}
		del.close()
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
	return s.exec("COMMIT")
}

// openDB opens the database at path and reads it into memory. A file the
// plugin can't read, for example one cut short by a crash or written by a
// newer version, is renamed aside and the plugin starts empty, so it never
// keeps the plugin from loading. The returned note says what happened.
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
	if err := load(s, d); err != nil {
		s.close()
		aside := fmt.Sprintf("%s.unreadable-%d", path, now.Unix())
		for _, ext := range []string{"", "-wal", "-shm"} {
			if _, serr := os.Stat(path + ext); serr == nil {
				if rerr := os.Rename(path+ext, aside+ext); rerr != nil {
					return nil, "", fmt.Errorf("%w, and moving it aside failed: %v", err, rerr)
				}
			}
		}
		d = newDB(path)
		if s, err = sqliteOpen(path); err != nil {
			return nil, "", err
		}
		if err := load(s, d); err != nil {
			s.close()
			return nil, "", err
		}
		d.store = s
		return d, fmt.Sprintf("pullsweight: %s couldn't be read (%v). The plugin moved it to %s and started a new database", path, err, aside), nil
	}
	d.store = s
	_ = os.Chmod(path, 0o600)
	return d, "", nil
}

// load creates the tables if needed and reads them into d.
func load(s *sqliteDB, d *db) error {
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
	case fmt.Sprint(schemaVersion):
	default:
		return fmt.Errorf("it has database version %s, and this plugin reads version %d", version, schemaVersion)
	}
	steps := []struct {
		q   string
		row func(r sqliteRow)
	}{
		{"SELECT value FROM meta WHERE key = 'since'", func(r sqliteRow) { fmt.Sscan(r.text(0), &d.since) }},
		{"SELECT hour, person, agent, tool, detail, calls, errors, bytes, denied FROM tool_calls", func(r sqliteRow) {
			d.hours[aggKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3), r.text(4)}] = &agg{r.int(5), r.int(6), r.int(7), r.int(8)}
		}},
		{"SELECT hour, person, agent, kind, name, calls, errors, bytes, denied FROM plugin_usage", func(r sqliteRow) {
			d.plugins[pluginKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3), r.text(4)}] = &agg{r.int(5), r.int(6), r.int(7), r.int(8)}
		}},
		{"SELECT hour, person, agent, tool, detail, reason, calls FROM denials", func(r sqliteRow) {
			d.denials[denyKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3), r.text(4), r.text(5)}] = r.int(6)
		}},
		{"SELECT hour, person, program, rewritten, passed FROM rtk_commands", func(r sqliteRow) {
			d.rtk[rtkKey{r.int(0) / 3600, r.text(1), r.text(2)}] = &rtkCount{r.int(3), r.int(4)}
		}},
		{"SELECT hour, person, tokens, commands FROM rtk_savings", func(r sqliteRow) {
			d.saved[savedKey{r.int(0) / 3600, r.text(1)}] = rtkCount{r.int(2), r.int(3)}
		}},
		{"SELECT hour, person, session, kind, events, bytes_kept_out, bytes_returned FROM ctx_savings", func(r sqliteRow) {
			d.ctx[ctxKey{r.int(0) / 3600, r.text(1), r.text(2), r.text(3)}] = ctxCount{r.int(4), r.int(5), r.int(6)}
		}},
		{"SELECT id, person, agent, first, last, requests, toolset, tools, rtk_rewritten, rtk_last FROM chats", func(r sqliteRow) {
			d.chats[r.text(0)] = &chat{Person: r.text(1), Client: r.text(2), First: r.int(3), Last: r.int(4), Requests: r.int(5),
				Toolset: r.text(6), Tools: int(r.int(7)), RTK: use{r.int(8), r.int(9)}}
		}},
		{"SELECT chat, tool, detail, calls, last FROM chat_tools", func(r sqliteRow) {
			if c := d.chats[r.text(0)]; c != nil {
				if c.Used == nil {
					c.Used = map[string]use{}
				}
				c.Used[r.text(1)+"\x00"+r.text(2)] = use{r.int(3), r.int(4)}
			}
		}},
		{"SELECT id, tool, bytes FROM toolsets ORDER BY id, pos", func(r sqliteRow) {
			d.toolsets[r.text(0)] = append(d.toolsets[r.text(0)], offered{Name: r.text(1), Bytes: int(r.int(2))})
		}},
		{"SELECT id, at FROM seen", func(r sqliteRow) { d.seen[r.text(0)] = r.int(1) }},
		{"SELECT id, at FROM rtk_seen", func(r sqliteRow) { d.rtkSeen[r.text(0)] = r.int(1) }},
		{"SELECT person, at FROM reporters", func(r sqliteRow) { d.reported[r.text(0)] = r.int(1) }},
	}
	for _, x := range steps {
		if err := s.query(x.q, x.row); err != nil {
			return err
		}
	}
	return nil
}
