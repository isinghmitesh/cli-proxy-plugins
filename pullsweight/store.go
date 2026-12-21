package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// seenTTL is how long the plugin remembers a call ID. A client resends the
// same tail when it retries a request or counts tokens, and the plugin counts
// the call once. The IDs are kept as short hashes, since a busy team makes
// thousands of calls an hour.
const seenTTL = 24 * time.Hour

// aggKey is one hour of one person's calls to one tool from one agent.
type aggKey struct {
	Hour   int64 // Unix time / 3600
	Person string
	Client string
	Tool   string
	Detail string
}

// agg counts calls. Denied calls are calls the agent didn't run, and they
// aren't among Errors.
type agg struct{ Calls, Errors, Bytes, Denied int64 }

// pluginKey is one hour of one person's calls to one plugin, MCP server or
// set of built-in tools from one agent: the same calls as aggKey, added up
// the way the page groups them.
type pluginKey struct {
	Hour                       int64
	Person, Client, Kind, Name string
}

// denyKey is one hour of one person's calls to one tool that an agent didn't
// run, for one reason.
type denyKey struct {
	Hour                         int64
	Person, Client, Tool, Detail string
	Reason                       string
}

// rtkKey is one hour of rtk's hook decisions for one person and program.
type rtkKey struct {
	Hour    int64
	Person  string
	Program string
}

// rtkCount is [commands rtk rewrote, commands it passed through unchanged].
type rtkCount [2]int64

// savedKey is one hour of one person's rtk savings.
type savedKey struct {
	Hour   int64
	Person string
}

// ctxKey is one hour of one context-mode tool or event type in one chat.
type ctxKey struct {
	Hour                  int64
	Person, Session, Kind string
}

// ctxCount is [events, bytes context-mode kept out of the model's context,
// bytes its tools returned].
type ctxCount [3]int64

// chat is one client session: a Claude Code or Codex conversation with its
// subagents.
type chat struct {
	Person   string
	Client   string
	First    int64
	Last     int64
	Requests int64
	Toolset  string         // the largest set of tool definitions it sent
	Tools    int            // how many tools that set has
	Used     map[string]use // by tool + "\x00" + detail
	RTK      use            // commands rtk rewrote in it, and when it last did
}

// use is how often a chat did something, and when it last did, as
// [count, Unix time].
type use [2]int64

// db is everything the plugin keeps, in memory for the page, and in SQLite
// for restarts and for anyone who wants to chart it another way. The caller
// holds st.
type db struct {
	path     string
	store    *sqliteDB // nil when the system has no SQLite library
	since    int64     // Unix time of the oldest data kept
	hours    map[aggKey]*agg
	plugins  map[pluginKey]*agg
	denials  map[denyKey]int64
	chats    map[string]*chat
	toolsets map[string][]offered
	seen     map[string]int64
	rtk      map[rtkKey]*rtkCount
	saved    map[savedKey]rtkCount // [tokens saved, commands]
	ctx      map[ctxKey]ctxCount
	rtkSeen  map[string]int64 // rtk's tool call IDs, kept as long as the data
	reported map[string]int64 // each person's last local report
	dirty    dirtySet
}

func newDB(path string) *db {
	return &db{path: path, hours: map[aggKey]*agg{}, plugins: map[pluginKey]*agg{}, denials: map[denyKey]int64{}, chats: map[string]*chat{},
		toolsets: map[string][]offered{}, seen: map[string]int64{}, rtk: map[rtkKey]*rtkCount{}, saved: map[savedKey]rtkCount{},
		ctx: map[ctxKey]ctxCount{}, rtkSeen: map[string]int64{}, reported: map[string]int64{}, dirty: newDirtySet()}
}

// chatKey is a chat's key: a hash of the person and the agent's session ID.
func chatKey(person, session string) string { return shortHash([]byte(person + "\x00" + session)) }

// record adds one request's findings.
func (d *db) record(now time.Time, person, client string, s scanned) {
	t := now.Unix()
	d.start(t)
	session := s.Session
	if session == "" {
		// A client that sends no session ID counts as one chat per person.
		session = "none:" + client
	}
	key := chatKey(person, session)
	c := d.chats[key]
	if c == nil {
		c = &chat{Person: person, Client: client, First: t}
		d.chats[key] = c
	}
	c.Last = t
	c.Requests++
	d.dirty.chats[key] = true
	// Subagents share the chat's session ID and get fewer tools, and Claude
	// Code adds tools as it loads them, so the largest set stands for the chat.
	if len(s.Tools) > 0 && len(s.Tools) >= c.Tools {
		h := toolsetHash(s.Tools)
		if _, ok := d.toolsets[h]; !ok {
			d.toolsets[h] = s.Tools
			d.dirty.toolsets[h] = true
		}
		c.Toolset, c.Tools = h, len(s.Tools)
	}
	add := func(id, tool, detail string, bytes int, failed bool, denied string) {
		id = shortHash([]byte(key + "\x00" + id))
		if _, dup := d.seen[id]; dup {
			return
		}
		d.seen[id] = t
		d.dirty.seen[id] = true
		k := aggKey{Hour: t / 3600, Person: person, Client: client, Tool: tool, Detail: detail}
		r := place(tool, detail)
		g := groupKind(r.Group)
		pk := pluginKey{k.Hour, person, client, g.kind, g.name}
		for _, a := range []*agg{d.agg(k), d.pluginAgg(pk)} {
			a.Calls++
			a.Bytes += int64(bytes)
			if failed {
				a.Errors++
			}
			if denied != "" {
				a.Denied++
			}
		}
		d.dirty.hours[k] = true
		d.dirty.plugins[pk] = true
		if denied != "" {
			dk := denyKey{k.Hour, person, client, tool, detail, denied}
			d.denials[dk]++
			d.dirty.denials[dk] = true
		}
		if c.Used == nil {
			c.Used = map[string]use{}
		}
		u := c.Used[tool+"\x00"+detail]
		c.Used[tool+"\x00"+detail] = use{u[0] + 1, t}
	}
	for _, x := range s.Calls {
		if x.ID == "" || x.Name == "" {
			continue
		}
		add(x.ID, x.Name, x.Detail, x.Bytes, x.Error, x.Denied)
	}
	for i, cmd := range s.Commands {
		add(fmt.Sprintf("cmd:%s:%d", s.CommandsKey, i), cmd, "", 0, false, "")
	}
}

func (d *db) start(t int64) {
	if d.since == 0 {
		d.since = t
		d.dirty.meta = true
	}
}

func (d *db) agg(k aggKey) *agg {
	a := d.hours[k]
	if a == nil {
		a = &agg{}
		d.hours[k] = a
	}
	return a
}

func (d *db) pluginAgg(k pluginKey) *agg {
	a := d.plugins[k]
	if a == nil {
		a = &agg{}
		d.plugins[k] = a
	}
	return a
}

// groupInfo is a group ID taken apart: plugin:context-mode is kind plugin,
// name context-mode.
type groupInfo struct{ kind, name string }

func groupKind(id string) groupInfo {
	switch {
	case strings.HasPrefix(id, "plugin:"):
		return groupInfo{"plugin", id[len("plugin:"):]}
	case strings.HasPrefix(id, "mcp:"):
		return groupInfo{"mcp", id[len("mcp:"):]}
	case id == groupCommands:
		return groupInfo{"commands", "Slash commands"}
	}
	return groupInfo{"builtin", "Built-in tools"}
}

// localReport is what local-report.sh sends from a teammate's computer, read
// from logs that only exist there.
//
// D holds one row per command rtk's hook saw: [Unix time, agent session ID,
// 1 if rtk rewrote it, the start of the command, the tool call ID]. Each
// counts once, by its tool call ID.
//
// S holds rtk's savings for each hour that has new commands:
// [hour start, tokens saved, commands].
//
// C holds what context-mode kept out of the model's context:
// [hour start, session ID, tool or event type, events, bytes kept out, bytes returned].
//
// S and C carry each hour's full totals, so sending an hour again replaces it.
type localReport struct {
	V int               `json:"v"`
	D []json.RawMessage `json:"d"`
	S []json.RawMessage `json:"s"`
	C []json.RawMessage `json:"c"`
}

// recordReport adds a local report. Nothing in it counts twice, so a
// reporter that sends rows again after a reinstall changes nothing.
func (d *db) recordReport(now time.Time, person string, r localReport) error {
	if r.V != 1 {
		return fmt.Errorf("report version %d, and this plugin reads version 1", r.V)
	}
	t := now.Unix()
	d.start(t)
	for _, raw := range r.D {
		var at, rewritten int64
		var session, cmd, id string
		if err := json.Unmarshal(raw, &[]any{&at, &session, &rewritten, &cmd, &id}); err != nil {
			return fmt.Errorf("rtk row %s: %w", clip(string(raw), 80), err)
		}
		if id == "" || at <= 0 {
			continue
		}
		seen := shortHash([]byte(person + "\x00rtk\x00" + id))
		if _, dup := d.rtkSeen[seen]; dup {
			continue
		}
		d.rtkSeen[seen] = at
		d.dirty.rtkSeen[seen] = true
		p := program(cmd)
		if p == "" {
			p = "other"
		}
		k := rtkKey{Hour: at / 3600, Person: person, Program: strings.TrimPrefix(p, "rtk ")}
		n := d.rtk[k]
		if n == nil {
			n = &rtkCount{}
			d.rtk[k] = n
		}
		d.dirty.rtk[k] = true
		if rewritten == 1 {
			n[0]++
			key := chatKey(person, session)
			if c := d.chats[key]; c != nil {
				c.RTK = use{c.RTK[0] + 1, max(c.RTK[1], at)}
				d.dirty.chats[key] = true
			}
		} else {
			n[1]++
		}
	}
	for _, raw := range r.S {
		var hour, tokens, commands int64
		if err := json.Unmarshal(raw, &[]any{&hour, &tokens, &commands}); err != nil {
			return fmt.Errorf("rtk savings %s: %w", clip(string(raw), 80), err)
		}
		if hour > 0 {
			k := savedKey{hour / 3600, person}
			d.saved[k] = rtkCount{tokens, commands}
			d.dirty.saved[k] = true
		}
	}
	for _, raw := range r.C {
		var hour, events, kept, returned int64
		var session, kind string
		if err := json.Unmarshal(raw, &[]any{&hour, &session, &kind, &events, &kept, &returned}); err != nil {
			return fmt.Errorf("context-mode row %s: %w", clip(string(raw), 80), err)
		}
		if hour > 0 && session != "" && kind != "" {
			k := ctxKey{hour / 3600, person, session, clip(kind, 40)}
			d.ctx[k] = ctxCount{events, kept, returned}
			d.dirty.ctx[k] = true
		}
	}
	d.reported[person] = t
	d.dirty.reported[person] = true
	return nil
}

func toolsetHash(tools []offered) string {
	var b strings.Builder
	for _, t := range tools {
		fmt.Fprintf(&b, "%s\x00%d\x00", t.Name, t.Bytes)
	}
	return shortHash([]byte(b.String()))
}

// prune drops data older than the retention window and call IDs older than
// seenTTL. The database drops the same rows when the next batch is written.
func (d *db) prune(now time.Time, keep time.Duration) {
	cut := now.Add(-keep).Unix()
	old := func(hour int64) bool { return hour*3600+3599 < cut }
	for k := range d.hours {
		if old(k.Hour) {
			delete(d.hours, k)
		}
	}
	for k := range d.plugins {
		if old(k.Hour) {
			delete(d.plugins, k)
		}
	}
	for k := range d.denials {
		if old(k.Hour) {
			delete(d.denials, k)
		}
	}
	for k := range d.rtk {
		if old(k.Hour) {
			delete(d.rtk, k)
		}
	}
	for k := range d.saved {
		if old(k.Hour) {
			delete(d.saved, k)
		}
	}
	for k := range d.ctx {
		if old(k.Hour) {
			delete(d.ctx, k)
		}
	}
	for id, t := range d.rtkSeen {
		if t < cut {
			delete(d.rtkSeen, id)
		}
	}
	for p, t := range d.reported {
		if t < cut {
			delete(d.reported, p)
		}
	}
	used := map[string]bool{}
	for k, c := range d.chats {
		if c.Last < cut {
			delete(d.chats, k)
			continue
		}
		used[c.Toolset] = true
	}
	for h := range d.toolsets {
		if !used[h] {
			delete(d.toolsets, h)
		}
	}
	seenCut := now.Add(-seenTTL).Unix()
	for id, t := range d.seen {
		if t < seenCut {
			delete(d.seen, id)
		}
	}
	if d.since != 0 && d.since < cut {
		d.since = cut
		d.dirty.meta = true
	}
}
