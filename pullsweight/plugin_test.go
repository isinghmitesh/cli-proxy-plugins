package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type env struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
	Error  *struct{ Code, Message string }
}

func invoke(t *testing.T, method string, body any) env {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	out, err := safeHandle(method, raw)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	var e env
	if err := json.Unmarshal(out, &e); err != nil {
		t.Fatalf("%s: %v: %s", method, err, out)
	}
	return e
}

// register configures the plugin with a data file in a temporary folder and
// returns its path.
func register(t *testing.T, extra string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "usage.db")
	t.Cleanup(func() {
		stopWorker()
		closeStore()
		st.Lock()
		st.configured, st.scanned, st.failed, st.lastErr, st.saveErr = false, 0, 0, "", ""
		st.Unlock()
		dropped.Store(0)
	})
	e := invoke(t, "plugin.register", map[string]any{"schema_version": 16, "config_yaml": []byte("data_file: " + path + "\n" + extra)})
	if !e.OK {
		t.Fatalf("register: %+v", e.Error)
	}
	return path
}

func TestRegistration(t *testing.T) {
	if _, err := safeHandle("plugin.register", []byte(`{"schema_version": 12}`)); err == nil || !strings.Contains(err.Error(), "schema version 13") {
		t.Errorf("schema 12 should be refused: %v", err)
	}
	if _, err := safeHandle("plugin.register", []byte(`{"schema_version": 16, "config_yaml": "ZGF0YV9maWxlOiBbMV0="}`)); err == nil || !strings.Contains(err.Error(), "pullsweight config") {
		t.Errorf("a list as data_file should be refused: %v", err)
	}
	register(t, "")
	e := invoke(t, "plugin.register", map[string]any{"schema_version": 20})
	var reg struct {
		SchemaVersion int             `json:"schema_version"`
		Capabilities  map[string]bool `json:"capabilities"`
		Metadata      struct{ Name, Logo string }
	}
	if err := json.Unmarshal(e.Result, &reg); err != nil {
		t.Fatal(err)
	}
	if reg.SchemaVersion != maxSchema || reg.Metadata.Name != "Pulls Weight" || !strings.HasSuffix(reg.Metadata.Logo, "/pullsweight/logo.svg") {
		t.Errorf("registration: %+v", reg)
	}
	for _, c := range []string{"request_interceptor", "request_interceptor_omit_body_after", "response_interceptor", "response_interceptor_omit_request_bodies", "management_api"} {
		if !reg.Capabilities[c] {
			t.Errorf("capability %s missing", c)
		}
	}
	if e := invoke(t, "no.such.method", nil); e.OK || e.Error.Code != "unknown_method" {
		t.Errorf("unknown method: %+v", e)
	}
}

// intercept sends a request through request.intercept_before the way the
// core does, with the body in base64.
func intercept(t *testing.T, body, scope, path string, h http.Header) {
	t.Helper()
	e := invoke(t, "request.intercept_before", map[string]any{
		"RequestID": "r1", "SourceFormat": "claude", "Headers": h, "Body": []byte(body), "CallerScope": scope,
		"Metadata": map[string]any{"request_path": path, "caller_scope": scope},
	})
	if !e.OK || string(e.Result) != "{}" {
		t.Fatalf("the plugin must pass every request through unchanged: %s", e.Result)
	}
}

func TestRequestsBecomeCounts(t *testing.T) {
	path := register(t, "")
	h := http.Header{"User-Agent": {"claude-cli/2.3.1"}}
	alice := callerScopeFor("fairshare:alice")
	intercept(t, claudeBody, alice, "/v1/messages", h)
	// A retry and a token count resend the same tail. Neither counts again.
	intercept(t, claudeBody, alice, "/v1/messages", h)
	intercept(t, claudeBody, alice, "/v1/messages/count_tokens", h)
	intercept(t, `{"messages": [`, alice, "/v1/messages", h)
	stopWorker() // reads the queue and saves

	st.Lock()
	scanned, failed, lastErr := st.scanned, st.failed, st.lastErr
	st.Unlock()
	if scanned != 2 || failed != 1 || lastErr == "" {
		t.Errorf("scanned %d, failed %d (%q)", scanned, failed, lastErr)
	}
	r := buildReport(url.Values{"name": {"alice", "bob"}}, time.Now())
	if r.Totals.Calls != 2 || r.Totals.Errors != 1 || r.Totals.Chats != 1 || r.Totals.ToolChats != 1 {
		t.Errorf("totals: %+v", r.Totals)
	}
	if len(r.People) != 1 || r.People[0].Name != "alice" || !r.People[0].Known {
		t.Errorf("people: %+v", r.People)
	}
	if len(r.Clients) != 1 || r.Clients[0].Name != "Claude Code" {
		t.Errorf("clients: %+v", r.Clients)
	}
	if len(r.Shell) != 1 || r.Shell[0].Name != "rtk go" || r.Shell[0].Errors != 1 {
		t.Errorf("shell: %+v", r.Shell)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("stopping should save the database: %v", err)
	}
	wal, _ := os.ReadFile(path + "-wal")
	raw = append(raw, wal...)
	if !strings.Contains(string(raw), "ctx_execute") {
		t.Error("the database should hold the tool names")
	}
	for _, secret := range []string{"FAIL", "cd /repo", "12 lines", "fix the build"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("the database holds request content %q", secret)
		}
	}
}

func TestQueueFullDropsInsteadOfWaiting(t *testing.T) {
	register(t, "")
	// Hold st so the worker can't record, fill the queue, then one more.
	st.Lock()
	for i := 0; i < queueSize+3; i++ {
		_, _ = interceptBefore(mustJSON(t, map[string]any{"Body": []byte(claudeBody)}), time.Now())
	}
	st.Unlock()
	if dropped.Load() == 0 {
		t.Error("a full queue should drop requests")
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// persist writes what changed, the way the worker does once a minute.
func persist(t *testing.T, d *db, now time.Time) {
	t.Helper()
	if b := d.takeBatch(now); b != nil {
		err := writeBatch(d.store, b)
		d.finish(b, err, now)
		if err != nil {
			t.Fatal(err)
		}
	}
}

// count runs a query that returns one number.
func count(t *testing.T, d *db, q string) int64 {
	t.Helper()
	var n int64
	if err := d.store.query(q, func(r sqliteRow) { n = r.int(0) }); err != nil {
		t.Fatal(err)
	}
	return n
}

func reopen(t *testing.T, path string, now time.Time) *db {
	t.Helper()
	d, note, err := openDB(path, now)
	if err == nil && d.store == nil {
		t.Skip("this system has no SQLite library")
	}
	if err != nil || note != "" {
		t.Fatal(err, note)
	}
	t.Cleanup(d.store.close)
	return d
}

func TestDatabaseRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	d := reopen(t, path, now)
	d.record(now.Add(-20*24*time.Hour), "p1", "Claude Code", mustScan(t, claudeBody, http.Header{"X-Claude-Code-Session-Id": {"s1"}}))
	d.record(now, "p1", "Claude Code", mustScan(t, strings.ReplaceAll(claudeBody, "toolu_", "new_"), http.Header{"X-Claude-Code-Session-Id": {"s2"}}))
	hour := now.Unix() / 3600 * 3600
	if err := d.recordReport(now, "p1", localReport{V: 1,
		D: []json.RawMessage{json.RawMessage(fmt.Sprintf(`[%d, "s2", 1, "git status", "toolu_r1"]`, now.Unix()))},
		S: []json.RawMessage{json.RawMessage(fmt.Sprintf(`[%d, 900, 2]`, hour))},
		C: []json.RawMessage{json.RawMessage(fmt.Sprintf(`[%d, "s2", "read-redirected", 3, 120000, 0]`, hour))},
	}); err != nil {
		t.Fatal(err)
	}
	persist(t, d, now)

	back := reopen(t, path, now)
	same := func(what string, a, b any) {
		t.Helper()
		if fmt.Sprint(a) != fmt.Sprint(b) {
			t.Errorf("%s: read back\n%v\nwant\n%v", what, b, a)
		}
	}
	deref := func(m map[aggKey]*agg) map[aggKey]agg {
		out := map[aggKey]agg{}
		for k, v := range m {
			out[k] = *v
		}
		return out
	}
	same("hours", deref(d.hours), deref(back.hours))
	same("denials", d.denials, back.denials)
	same("toolsets", d.toolsets, back.toolsets)
	same("seen", d.seen, back.seen)
	same("saved", d.saved, back.saved)
	same("ctx", d.ctx, back.ctx)
	same("rtk seen", d.rtkSeen, back.rtkSeen)
	same("reported", d.reported, back.reported)
	same("since", d.since, back.since)
	for id, c := range d.chats {
		same("chat "+id, *c, *back.chats[id])
	}
	if len(back.plugins) != len(d.plugins) || len(back.rtk) != 1 || len(back.chats) != 2 {
		t.Errorf("plugins %d, rtk %d, chats %d", len(back.plugins), len(back.rtk), len(back.chats))
	}
	// plugin_usage answers per-plugin questions without the plugin's code.
	var byPlugin []string
	if err := back.store.query("SELECT kind, name, sum(calls) FROM plugin_usage GROUP BY kind, name ORDER BY kind, name", func(r sqliteRow) {
		byPlugin = append(byPlugin, fmt.Sprintf("%s/%s=%d", r.text(0), r.text(1), r.int(2)))
	}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(byPlugin, " ") != "builtin/Built-in tools=2 plugin/context-mode=2" {
		t.Errorf("plugin_usage: %v", byPlugin)
	}

	// Two weeks on, the older chat is past memorySpan. It leaves memory, now
	// and after a restart, and every table still has its rows.
	tables := []string{"tool_calls", "plugin_usage", "denials", "rtk_commands", "rtk_savings", "ctx_savings", "chats", "chat_tools", "chat_hours", "toolsets", "rtk_seen", "reporters"}
	rows := func(d *db) (out []int64) {
		for _, name := range tables {
			out = append(out, count(t, d, "SELECT count(*) FROM "+name))
		}
		return out
	}
	before := rows(back)
	later := now.Add(14 * 24 * time.Hour)
	persist(t, back, later)
	for _, d := range []*db{back, reopen(t, path, later)} {
		if len(d.chats) != 1 || len(d.seen) != 0 || d.since != now.Add(-20*24*time.Hour).Unix() {
			t.Errorf("memory has %d chats, %d seen, since %d", len(d.chats), len(d.seen), d.since)
		}
		for k := range d.hours {
			if k.Hour < d.from {
				t.Errorf("memory has an old hour: %+v", k)
			}
		}
		same("rows of "+strings.Join(tables, ", "), before, rows(d))
	}
	// Years later memory is empty and the database is not.
	last := reopen(t, path, now.Add(3*365*24*time.Hour))
	persist(t, last, now.Add(3*365*24*time.Hour))
	if len(last.chats)+len(last.hours)+len(last.rtk)+len(last.toolsets) != 0 {
		t.Errorf("memory still has %d chats and %d hours", len(last.chats), len(last.hours))
	}
	same("rows after three years", before, rows(last))
}

// A chat that comes back after its first part left memory keeps both parts,
// and writing it again adds nothing.
func TestChatResumedAfterMonths(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	h := http.Header{"X-Claude-Code-Session-Id": {"s1"}}
	key := chatKey("p1", "s1")
	d := reopen(t, path, now)
	d.record(now, "p1", "Claude Code", mustScan(t, claudeBody, h))
	d.chats[key].Used["OldTool\x00"] = use{4, now.Unix()}
	d.chats[key].RTK = use{2, now.Unix()}
	persist(t, d, now)
	first := *d.chats[key]
	calls := count(t, d, "SELECT sum(calls) FROM tool_calls")

	later := now.Add(90 * 24 * time.Hour)
	persist(t, d, later)
	if d.chats[key] != nil {
		t.Fatal("the chat should have left memory")
	}
	d.record(later, "p1", "Claude Code", mustScan(t, strings.ReplaceAll(claudeBody, "toolu_", "new_"), h))
	if err := d.store.exec("ALTER TABLE chat_tools RENAME TO gone"); err != nil {
		t.Fatal(err)
	}
	b := d.takeBatch(later)
	err := writeBatch(d.store, b)
	d.finish(b, err, later)
	if err == nil || d.chats[key].Stored {
		t.Fatalf("the write should have failed: %v", err)
	}
	if err := d.store.exec("ALTER TABLE gone RENAME TO chat_tools"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		d.dirty.chats[key] = true
		persist(t, d, later)
	}
	for _, d := range []*db{d, reopen(t, path, later)} {
		c := d.chats[key]
		if c.First != now.Unix() || c.Last != later.Unix() || c.Requests != 2 || c.RTK != first.RTK || c.Used["OldTool\x00"] != (use{4, now.Unix()}) {
			t.Errorf("resumed chat: %+v", *c)
		}
		for k, u := range first.Used {
			if k != "OldTool\x00" && c.Used[k] != (use{2 * u[0], later.Unix()}) {
				t.Errorf("%q: %v, want twice %v", k, c.Used[k], u)
			}
		}
		if len(d.toolsets[c.Toolset]) != c.Tools {
			t.Errorf("the chat's %d tools: %v", c.Tools, d.toolsets[c.Toolset])
		}
	}
	if n := count(t, d, "SELECT sum(calls) FROM tool_calls"); n != 2*calls {
		t.Errorf("%d calls in the database, want %d", n, 2*calls)
	}
}

// Commands from a local report that are older than memory add to the totals
// in the database, and count once however often they are sent.
func TestLateReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	d := reopen(t, path, now)
	d.record(now, "p1", "Claude Code", mustScan(t, claudeBody, http.Header{"X-Claude-Code-Session-Id": {"s1"}}))
	send := func(d *db, when time.Time, ids ...string) {
		t.Helper()
		r := localReport{V: 1, S: []json.RawMessage{json.RawMessage(fmt.Sprintf(`[%d, 900, 2]`, now.Unix()/3600*3600))}}
		for _, id := range ids {
			r.D = append(r.D, json.RawMessage(fmt.Sprintf(`[%d, "s1", 1, "git status", %q]`, now.Unix(), id)))
		}
		if err := d.recordReport(when, "p1", r); err != nil {
			t.Fatal(err)
		}
	}
	check := func(d *db, want int64) {
		t.Helper()
		if n := count(t, d, "SELECT sum(rewritten) FROM rtk_commands"); n != want {
			t.Errorf("%d commands in rtk_commands, want %d", n, want)
		}
		if n := count(t, d, "SELECT rtk_rewritten FROM chats"); n != want {
			t.Errorf("%d commands in the chat, want %d", n, want)
		}
		if n := count(t, d, "SELECT tokens FROM rtk_savings"); n != 900 {
			t.Errorf("%d tokens saved, want 900", n)
		}
	}
	send(d, now, "a", "b")
	persist(t, d, now)
	check(d, 2)

	later := now.Add(60 * 24 * time.Hour)
	persist(t, d, later)
	send(d, later, "a", "b", "c", "c")
	persist(t, d, later)
	check(d, 3)
	d = reopen(t, path, later)
	send(d, later, "a", "c", "d")
	persist(t, d, later)
	check(d, 4)
	if len(d.rtk)+len(d.rtkSeen)+len(d.saved)+len(d.late) != 0 {
		t.Errorf("memory has old rows: %v %v %v %v", d.rtk, d.rtkSeen, d.saved, d.late)
	}
}

// A database from before version 2 is read, and marked so that a plugin that
// deletes old rows moves it aside instead of opening it.
func TestOldDatabaseVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	d := reopen(t, path, now)
	d.record(now, "p1", "Claude Code", mustScan(t, claudeBody, http.Header{"X-Claude-Code-Session-Id": {"s1"}}))
	persist(t, d, now)
	if err := d.store.exec("UPDATE meta SET value = '1' WHERE key = 'schema'; DROP INDEX chats_last"); err != nil {
		t.Fatal(err)
	}
	d.store.close()
	d = reopen(t, path, now)
	if len(d.chats) != 1 || count(t, d, "SELECT value FROM meta WHERE key = 'schema'") != schemaVersion {
		t.Errorf("%d chats after the update", len(d.chats))
	}
}

// chat_hours has a row for each chat, hour and tool, and one for each hour in
// which the chat sent a request.
func TestChatHours(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	d, noon := reopen(t, path, now), now.Unix()-1800
	if d.exact != noon {
		t.Errorf("a new database counts chats from this hour on: %d, want %d", d.exact, noon)
	}
	turn := func(at time.Time, id, name, input string, tools ...string) {
		t.Helper()
		d.record(at, "ann", "Claude Code", mustScan(t, claudeTurn(id, name, input, 5, tools...), http.Header{"X-Claude-Code-Session-Id": {"s"}}))
	}
	rewrote := func(at time.Time, ids ...string) {
		t.Helper()
		for _, id := range ids {
			row := json.RawMessage(fmt.Sprintf(`[%d, "s", 1, "git status", %q]`, at.Unix(), id))
			if err := d.recordReport(now, "ann", localReport{V: 1, D: []json.RawMessage{row}}); err != nil {
				t.Fatal(err)
			}
		}
	}
	turn(now, "1", "Bash", `{"command": "git status"}`, "Bash")
	rewrote(now, "a", "b")

	// A save that fails keeps the rows for the next one. Meanwhile the chat
	// gets a tool more.
	if err := d.store.exec("ALTER TABLE reporters RENAME TO gone"); err != nil {
		t.Fatal(err)
	}
	b := d.takeBatch(now)
	turn(now, "2", "Bash", `{"command": "git diff"}`, "Bash", "Read")
	turn(now.Add(time.Hour), "", "", "", "Bash") // a subagent has fewer
	err := writeBatch(d.store, b)
	d.finish(b, err, now)
	if err == nil || count(t, d, "SELECT count(*) FROM chat_hours") != 0 {
		t.Fatalf("the save should have failed: %v", err)
	}
	if err := d.store.exec("ALTER TABLE gone RENAME TO reporters"); err != nil {
		t.Fatal(err)
	}
	turn(now.Add(time.Hour), "3", "Read", `{}`, "Bash", "Read")
	persist(t, d, now)
	small, big := toolsetHash(mustScan(t, claudeTurn("", "", "", 0, "Bash"), nil).Tools), d.chats[chatKey("ann", "s")].Toolset
	rows := func() string {
		t.Helper()
		var out []string
		if err := d.store.query("SELECT hour, tool, detail, toolset FROM chat_hours ORDER BY hour, tool, detail", func(r sqliteRow) {
			set := map[string]string{small: "small", big: "big", "": "-"}[r.text(3)]
			out = append(out, strings.TrimSpace(fmt.Sprintf("%+d %s %s", (r.int(0)-noon)/3600, r.text(1)+"/"+r.text(2), set)))
		}); err != nil {
			t.Fatal(err)
		}
		return strings.Join(out, ", ")
	}
	want := "+0 / big, +0 /rtk -, +0 Bash/git -, +1 / big, +1 Read/ -"
	if got := rows(); got != want {
		t.Errorf("rows: %s\nwant  %s", got, want)
	}

	// The same version goes on where it was.
	since := d.exact
	now = now.Add(60 * 24 * time.Hour)
	if d = reopen(t, path, now); d.exact != since {
		t.Errorf("after a restart chats are exact since %d, want %d", d.exact, since)
	}
	// A command from two months ago, which only a report could tell. The chat
	// has left memory.
	rewrote(now.Add(-60*24*time.Hour+3*time.Hour), "late")
	persist(t, d, now)
	if got := rows(); got != want+", +3 /rtk -" {
		t.Errorf("rows after a late report: %s", got)
	}

	// An older version saved, so its requests are missing. Counting starts over
	// with the next full hour.
	if err := d.store.exec(fmt.Sprintf("INSERT OR REPLACE INTO meta VALUES ('since', '%d')", d.since)); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time after a save
		if d = reopen(t, path, now); d.exact != now.Unix()+1800 {
			t.Errorf("after an older version chats are exact since %d, want %d", d.exact, now.Unix()+1800)
		}
		persist(t, d, now)
	}
	// The clock was a day ahead.
	if d = reopen(t, path, now.Add(-24*time.Hour)); d.exact != now.Unix()+1800-86400 {
		t.Errorf("with the clock set right chats are exact since %d, want %d", d.exact, now.Unix()+1800-86400)
	}
}

func TestUnreadableDatabaseIsMovedAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	// A file that isn't a database, and one from a newer version.
	newer := filepath.Join(dir, "newer.db")
	d := reopen(t, newer, now)
	if err := d.store.exec("UPDATE meta SET value = '99' WHERE key = 'schema'"); err != nil {
		t.Fatal(err)
	}
	d.store.close()
	if err := os.WriteFile(path, []byte("not a database at all, and long enough to look like a header......"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{path, newer} {
		d, note, err := openDB(p, now)
		if err != nil || d.store == nil || !strings.Contains(note, ".unreadable-") || strings.Contains(note, "nil") {
			t.Fatalf("%s: %v, note %q", p, err, note)
		}
		d.store.close()
		if _, err := os.Stat(p + fmt.Sprintf(".unreadable-%d", now.Unix())); err != nil {
			t.Errorf("%s should have been moved aside: %v", p, err)
		}
	}
}

// The first start after an update adds a table. A disk that is full at that
// moment, or another program that has the database locked, must not cost the
// team its counts.
func TestDatabaseThatCannotBeWrittenStays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	d := reopen(t, path, now)
	// As version 0.4.0 left it.
	if err := d.store.exec("DROP TRIGGER chat_hours_gap; DROP TABLE chat_hours; PRAGMA journal_mode = DELETE"); err != nil {
		t.Fatal(err)
	}
	fails := func(why string) {
		t.Helper()
		d, note, err := openDB(path, now)
		if err == nil {
			d.store.close()
			t.Errorf("%s: the database opened, note %q", why, note)
		}
		if aside, _ := filepath.Glob(path + ".unreadable-*"); len(aside) > 0 {
			t.Fatalf("%s: the database was moved to %s", why, aside)
		}
	}
	if err := d.store.exec("BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	fails("locked")
	d.store.close()
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	fails("read-only")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if d, note, err := openDB(path, now); err != nil || note != "" {
		t.Errorf("with the database free again: %v, note %q", err, note)
	} else {
		d.store.close()
	}
}

func TestRegisterWithBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	if err := os.WriteFile(path, []byte("this is not a SQLite database, it is just some text............"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stopWorker()
		closeStore()
		st.Lock()
		st.configured, st.lastErr = false, ""
		st.Unlock()
	})
	if e := invoke(t, "plugin.register", map[string]any{"schema_version": 16, "config_yaml": []byte("data_file: " + path + "\n")}); !e.OK {
		t.Fatalf("a broken data file must not stop the plugin: %+v", e.Error)
	}
	if r := buildReport(nil, time.Now()); !strings.Contains(r.Health.LastError, "moved it to") {
		t.Errorf("the page should say what happened: %q", r.Health.LastError)
	}
}

func TestChatCounting(t *testing.T) {
	register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	h := http.Header{"X-Claude-Code-Session-Id": {"s"}}
	rec := func(at time.Time, body string) {
		t.Helper()
		st.Lock()
		st.db.record(at, "p", "Claude Code", mustScan(t, body, h))
		st.Unlock()
	}
	big := `"tools": [{"name": "Bash"}, {"name": "Read"}, {"name": "mcp__github__get_issue"}]`
	small := `"tools": [{"name": "Read"}]`
	cmd := func(prior string) string {
		return `{` + big + `, "messages": [` + prior + `{"role": "user", "content": "<command-name>/review</command-name>"}]}`
	}
	// Two days ago the chat ran Bash. Today a subagent with fewer tools sends
	// requests, and the user runs /review twice.
	rec(now.Add(-48*time.Hour), `{`+big+`, "messages": [{"role": "assistant", "content": [{"type": "tool_use", "id": "b1", "name": "Bash", "input": {"command": "ls"}}]},
	  {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "b1", "content": "x"}]}]}`)
	rec(now.Add(-time.Hour), cmd(""))
	rec(now.Add(-time.Hour), cmd("")) // a retry
	rec(now.Add(-50*time.Minute), `{`+small+`, "messages": [{"role": "user", "content": "find it"}]}`)
	rec(now.Add(-40*time.Minute), cmd(`{"role": "user", "content": "x"}, {"role": "assistant", "content": "y"}, `))
	r := buildReport(nil, now)
	if r.Totals.Calls != 2 || r.Totals.Chats != 1 || r.Totals.ToolChats != 1 {
		t.Errorf("totals: %+v", r.Totals)
	}
	if len(r.Commands) != 1 || r.Commands[0].Calls != 2 {
		t.Errorf("/review twice in one chat counts twice, its retry once: %+v", r.Commands)
	}
	var builtin *groupRow
	for _, g := range r.Groups {
		if g.ID == "builtin" {
			builtin = g
		}
	}
	if builtin == nil || builtin.Offered != 1 || builtin.Chats != 0 {
		t.Fatalf("the subagent's smaller set must not replace the chat's, and Bash two days ago is outside 24 hours: %+v", builtin)
	}
	for _, row := range builtin.Rows {
		if row.Name == "Bash" && (row.Offered != 1 || row.Calls != 0 || row.Chats != 0) {
			t.Errorf("Bash: %+v", row)
		}
	}
}

func TestNonTurnRequestsAreSkipped(t *testing.T) {
	register(t, "")
	invoke(t, "request.intercept_before", map[string]any{"Body": nil, "Metadata": map[string]any{}})
	intercept(t, "--boundary\r\nimage bytes", "p", "/v1/images/edits", nil)
	intercept(t, claudeBody, "p", "/v1/responses/compact", nil)
	stopWorker()
	st.Lock()
	defer st.Unlock()
	if st.failed != 0 || st.scanned != 0 || queued.Load() != 0 {
		t.Errorf("failed %d, scanned %d, queued %d", st.failed, st.scanned, queued.Load())
	}
}

func TestReport(t *testing.T) {
	register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	alice, bob := callerScopeFor("fairshare:alice"), callerScopeFor("fairshare:bob")
	tools := `"tools": [{"name": "Bash", "input_schema": {}}, {"name": "Skill", "input_schema": {}},
	  {"name": "mcp__plugin_context-mode_context-mode__ctx_execute", "description": "` + strings.Repeat("x", 500) + `"},
	  {"name": "mcp__github__get_issue", "description": "` + strings.Repeat("y", 900) + `"},
	  {"name": "mcp__github__list_prs", "description": "` + strings.Repeat("z", 700) + `"}]`
	turn := func(id, name, input, result string) string {
		return `{` + tools + `, "messages": [
		  {"role": "assistant", "content": [{"type": "tool_use", "id": "` + id + `", "name": "` + name + `", "input": ` + input + `}]},
		  {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "` + id + `", "content": "` + result + `"}]}]}`
	}
	rec := func(at time.Time, person, session, body string) {
		t.Helper()
		s := mustScan(t, body, http.Header{"X-Claude-Code-Session-Id": {session}})
		st.Lock()
		st.db.record(at, person, "Claude Code", s)
		st.Unlock()
	}
	rec(now.Add(-10*time.Minute), alice, "a1", turn("1", "Bash", `{"command": "git status"}`, "clean"))
	rec(now.Add(-9*time.Minute), alice, "a1", turn("2", "mcp__plugin_context-mode_context-mode__ctx_execute", `{}`, "1234567890"))
	rec(now.Add(-8*time.Minute), alice, "a1", turn("3", "Skill", `{"skill": "context-mode:ctx-stats"}`, "ok"))
	rec(now.Add(-2*time.Hour), bob, "b1", turn("4", "Bash", `{"command": "go test ./..."}`, "ok"))
	rec(now.Add(-2*time.Hour), bob, "b1", `{`+tools+`, "messages": [{"role": "user", "content": "<command-name>/model</command-name>"}]}`)
	rec(now.Add(-3*24*time.Hour), bob, "b2", turn("5", "Bash", `{"command": "ls"}`, "a b c"))

	r := buildReport(url.Values{"name": {"alice"}}, now)
	if r.Totals.Calls != 5 || r.Totals.Chats != 2 || r.Totals.Bytes != int64(len("clean")+10+2+2) {
		t.Errorf("24h totals: %+v", r.Totals)
	}
	if !r.From.Equal(time.Date(2026, 12, 19, 13, 0, 0, 0, time.UTC)) {
		t.Errorf("24h starts on the hour 23 hours back: %v", r.From)
	}
	byID := map[string]*groupRow{}
	for _, g := range r.Groups {
		byID[g.ID] = g
	}
	cm := byID["plugin:context-mode"]
	if cm == nil || cm.Calls != 2 || cm.Chats != 1 || cm.Offered != 2 || len(cm.Rows) != 2 {
		t.Fatalf("context-mode counts its MCP tool and its skill: %+v", cm)
	}
	gh := byID["mcp:github"]
	if gh == nil || gh.Calls != 0 || gh.Offered != 2 || gh.Defs < 1600 || len(gh.Rows) != 2 || gh.Rows[0].Name != "get_issue" {
		t.Errorf("github was offered in both chats and never called: %+v", gh)
	}
	if r.Groups[len(r.Groups)-1].ID != "mcp:github" {
		t.Errorf("unused groups sort last: %v", r.Groups[len(r.Groups)-1].ID)
	}
	if b := byID["builtin"]; b == nil || b.Calls != 2 || b.Rows[0].Name != "Bash" || b.Rows[0].Chats != 2 {
		t.Errorf("built-in: %+v", b)
	}
	if c := byID["commands"]; c == nil || c.Calls != 1 || len(r.Commands) != 1 || r.Commands[0].Name != "/model" || r.Commands[0].Chats != 1 {
		t.Errorf("commands: %+v %+v", c, r.Commands)
	}
	if len(r.Skills) != 1 || r.Skills[0].Name != "context-mode:ctx-stats" {
		t.Errorf("skills: %+v", r.Skills)
	}
	if len(r.Shell) != 2 || r.Shell[0].Name != "git" && r.Shell[0].Name != "go" {
		t.Errorf("shell: %+v", r.Shell)
	}
	if len(r.People) != 2 || r.People[0].Name != "alice" || r.People[1].Name != "Key "+bob[:8] || r.People[1].Known {
		t.Errorf("people: %+v", r.People)
	}
	if len(r.Series.Hours) != 2 || len(r.Series.Hours[0]) != len(r.Series.Groups)+2 {
		t.Errorf("series: %+v", r.Series)
	}
	var sum int64
	for _, h := range r.Series.Hours {
		for _, n := range h[1:] {
			sum += n
		}
	}
	if sum != r.Totals.Calls {
		t.Errorf("the chart adds up to %d calls, the totals to %d", sum, r.Totals.Calls)
	}

	one := buildReport(url.Values{"person": {alice}}, now)
	if one.Totals.Calls != 3 || one.Totals.Chats != 1 || len(one.People) != 2 {
		t.Errorf("alice only: %+v, people %d", one.Totals, len(one.People))
	}
	week := buildReport(url.Values{"range": {"7d"}, "tz": {"330"}}, now)
	if week.Totals.Calls != 6 || week.Totals.Chats != 3 {
		t.Errorf("7 days: %+v", week.Totals)
	}
	// 12:30 UTC is 18:00 in India. Six days before that local midnight is
	// Dec 14, 00:00 IST, which is Dec 13, 18:30 UTC.
	if !week.From.Equal(time.Date(2026, 12, 13, 18, 30, 0, 0, time.UTC)) {
		t.Errorf("7 days start at local midnight: %v", week.From.UTC())
	}
	if bad := buildReport(url.Values{"range": {"1y"}, "tz": {"9999"}}, now); bad.Range != "24h" {
		t.Errorf("an unknown range falls back to 24h: %s", bad.Range)
	}
}

func TestManagement(t *testing.T) {
	register(t, "")
	e := invoke(t, "management.register", nil)
	if !strings.Contains(string(e.Result), `"pullsweight/report"`) || !strings.Contains(string(e.Result), `"Menu":"Pulls Weight"`) {
		t.Errorf("routes: %s", e.Result)
	}
	var resp struct {
		StatusCode int
		Headers    http.Header
		Body       []byte
	}
	get := func(path string, q url.Values) {
		t.Helper()
		e := invoke(t, "management.handle", map[string]any{"Method": "GET", "Path": path, "Query": q})
		resp.Body = nil
		if err := json.Unmarshal(e.Result, &resp); err != nil {
			t.Fatal(err)
		}
	}
	get("/v0/management/pullsweight/report", url.Values{"range": {"7d"}})
	var r report
	if err := json.Unmarshal(resp.Body, &r); err != nil || resp.StatusCode != 200 || r.Range != "7d" || r.Groups == nil {
		t.Errorf("report: %d %v %s", resp.StatusCode, err, resp.Body)
	}
	get("/v0/resource/plugins/pullsweight/usage", nil)
	if resp.StatusCode != 200 || !strings.Contains(string(resp.Body), "<title>Pulls Weight</title>") || strings.Contains(string(resp.Body), "{{version}}") ||
		!strings.Contains(resp.Headers.Get("Content-Security-Policy"), "connect-src 'self'") {
		t.Errorf("page: %d %v", resp.StatusCode, resp.Headers)
	}
	get("/v0/management/pullsweight/other", nil)
	if resp.StatusCode != 404 {
		t.Errorf("unknown route: %d", resp.StatusCode)
	}
}

func TestReconfigureMovesDataFile(t *testing.T) {
	first := register(t, "")
	h := http.Header{"X-Claude-Code-Session-Id": {"s"}}
	s := mustScan(t, claudeBody, h)
	st.Lock()
	st.db.record(time.Now(), "p", "Claude Code", s)
	st.Unlock()
	second := filepath.Join(t.TempDir(), "other.db")
	// Versions that deleted old data had retention_days. It has no effect now.
	if e := invoke(t, "plugin.reconfigure", map[string]any{"schema_version": 16, "config_yaml": []byte("data_file: " + second + "\nretention_days: 7\n")}); !e.OK {
		t.Fatal(e.Error)
	}
	if _, err := os.Stat(first); err != nil {
		t.Errorf("moving to a new file saves the old one first: %v", err)
	}
	r := buildReport(nil, time.Now())
	if r.Totals.Calls != 0 || r.Health.DataFile != second {
		t.Errorf("after the move: %+v %+v", r.Totals, r.Health)
	}
}

func TestBadManagementRequest(t *testing.T) {
	if _, err := safeHandle("management.handle", []byte(`{"Path": 5}`)); err == nil {
		t.Error("a malformed request should be an error, not a page")
	}
}

func TestWorkerPanicIsContained(t *testing.T) {
	register(t, "")
	scan = func([]byte, http.Header) (scanned, error) { panic("boom") }
	defer func() { scan = scanRequest }()
	intercept(t, claudeBody, "p", "/v1/messages", nil)
	stopWorker()
	st.Lock()
	defer st.Unlock()
	if st.failed != 1 || !strings.Contains(st.lastErr, "boom") {
		t.Errorf("a panic should count as a failed read: %d %q", st.failed, st.lastErr)
	}
}

// quiesceable registers the plugin, skips without SQLite, and returns the
// database's path and a function that sends the plugin a turn of two calls.
func quiesceable(t *testing.T) (path string, turn func(id string)) {
	t.Helper()
	path = register(t, "")
	st.Lock()
	defer st.Unlock()
	if st.db.store == nil {
		t.Skip("this system has no SQLite library")
	}
	return path, func(id string) {
		t.Helper()
		intercept(t, strings.ReplaceAll(claudeBody, "toolu_", id), "alice", "/v1/messages", http.Header{"X-Claude-Code-Session-Id": {"s1"}})
	}
}

// When the core loads another version, this one leaves every count in the
// database and never writes there again.
func TestQuiesce(t *testing.T) {
	path, turn := quiesceable(t)
	st.Lock()
	store := st.db.store
	st.Unlock()
	for i := range 20 {
		turn(fmt.Sprintf("old%d_", i))
	}
	if e := invoke(t, "plugin.quiesce", nil); !e.OK {
		t.Fatalf("quiesce: %+v", e.Error)
	}
	if running() || store.p != nil {
		t.Errorf("worker running: %v, database open: %v", running(), store.p != nil)
	}

	// The next version reads the counts and adds its own.
	now := time.Now()
	next := reopen(t, path, now)
	next.record(now, "alice", "Claude Code", mustScan(t, strings.ReplaceAll(claudeBody, "toolu_", "next_"), http.Header{"X-Claude-Code-Session-Id": {"s1"}}))
	persist(t, next, now)

	// Late calls go through as if the plugin weren't there.
	turn("late_")
	for _, header := range []string{"probe", reportPayload(t, map[string]any{"v": 1})} {
		if got := modelList(t, "alice", header); got != "" {
			t.Errorf("a late local report got %q, and the reporter would not send it again", got)
		}
	}
	var resp struct{ StatusCode int }
	e := invoke(t, "management.handle", map[string]any{"Method": "GET", "Path": "/v0/management/pullsweight/report"})
	if err := json.Unmarshal(e.Result, &resp); err != nil || resp.StatusCode != 503 {
		t.Errorf("a late report request got %d, %v", resp.StatusCode, err)
	}
	// The core calls shutdown on a replaced version when it exits.
	for _, method := range []string{"plugin.quiesce", "plugin.shutdown"} {
		if e := invoke(t, method, nil); !e.OK {
			t.Errorf("a late %s: %+v", method, e.Error)
		}
	}
	if calls, requests := count(t, next, "SELECT sum(calls) FROM tool_calls"), count(t, next, "SELECT requests FROM chats"); calls != 42 || requests != 21 {
		t.Errorf("the database has %d calls in %d requests, want 42 in 21", calls, requests)
	}
}

// If the new version doesn't load, the core registers this one again.
func TestRegisterAfterQuiesce(t *testing.T) {
	for _, inMemory := range []bool{false, true} {
		path, turn := quiesceable(t)
		if inMemory { // as on a system without SQLite
			st.Lock()
			st.db.store.close()
			st.db.store = nil
			st.Unlock()
		}
		turn("a_")
		invoke(t, "plugin.quiesce", nil)
		turn("late_")
		if e := invoke(t, "plugin.reconfigure", map[string]any{"schema_version": 16, "config_yaml": []byte("data_file: " + path)}); !e.OK {
			t.Fatal(e.Error)
		}
		turn("b_")
		if got := modelList(t, "alice", "probe"); !strings.HasPrefix(got, "ok ") {
			t.Errorf("probe: %q", got)
		}
		stopWorker()
		if r := buildReport(nil, time.Now()); r.Totals.Calls != 4 || r.Totals.Chats != 1 {
			t.Errorf("in memory %v: %+v", inMemory, r.Totals)
		}
	}
}

// A version that can't save says so and goes on counting. The core then
// keeps it, and the counts reach the database later.
func TestQuiesceThatCantSave(t *testing.T) {
	path, turn := quiesceable(t)
	other := reopen(t, path, time.Now())
	storeMu.Lock()
	err := st.db.store.exec("PRAGMA busy_timeout = 1")
	storeMu.Unlock()
	if err == nil {
		err = other.store.exec("BEGIN IMMEDIATE") // another program is writing
	}
	if err != nil {
		t.Fatal(err)
	}
	turn("a_")
	if _, err := safeHandle("plugin.quiesce", nil); err == nil || !strings.Contains(err.Error(), "locked") {
		t.Errorf("quiesce with a locked database: %v", err)
	}
	turn("b_")
	if err := other.store.exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if e := invoke(t, "plugin.quiesce", nil); !e.OK {
		t.Fatal(e.Error)
	}
	if n := count(t, other, "SELECT sum(calls) FROM tool_calls"); n != 4 {
		t.Errorf("%d calls in the database, want 4", n)
	}
}

// An error that waiting doesn't fix must not keep every new version out. A lost
// table is one, and the next version makes it again.
func TestQuiesceWithABrokenDatabase(t *testing.T) {
	path, _ := quiesceable(t)
	other := reopen(t, path, time.Now())
	if err := other.store.exec("DROP TABLE meta"); err != nil { // every save writes to it
		t.Fatal(err)
	}
	flush(time.Now())
	if st.saveErr == "" {
		t.Fatal("the save worked without the table")
	}
	if e := invoke(t, "plugin.quiesce", nil); !e.OK || running() {
		t.Errorf("quiesce: %+v, worker running: %v", e.Error, running())
	}
	next := reopen(t, path, time.Now())
	persist(t, next, time.Now())
}

// Every request that makes it into the queue is read, also while the plugin
// stops.
func TestStopWhileRequestsArrive(t *testing.T) {
	quiesceable(t)
	st.Lock() // without a database a stop takes microseconds
	st.db.store.close()
	st.db.store = nil
	st.Unlock()
	body := mustJSON(t, map[string]any{"Body": []byte("{}")})
	var senders sync.WaitGroup
	var end atomic.Bool
	for range 8 {
		senders.Go(func() {
			for !end.Load() {
				_, _ = interceptBefore(body, time.Now())
			}
		})
	}
	for range 5000 {
		stopWorker()
		startWorker()
	}
	end.Store(true)
	senders.Wait()
	stopWorker()
	if n := queued.Load(); n != 0 {
		t.Errorf("%d bytes were left in a queue nobody reads", n)
	}
}

// modelList sends a model list response through response.intercept_after the
// way the core does, and returns the header the plugin answers with.
func modelList(t *testing.T, scope, header string) string {
	t.Helper()
	h := http.Header{}
	if header != "" {
		h.Set(reportHeader, header)
	}
	// The core sends Kind first, which the plugin's quick check relies on.
	e := invoke(t, "response.intercept_after", struct {
		Kind           string
		RequestHeaders http.Header
		Body           []byte
		StatusCode     int
		Metadata       map[string]any
	}{"model_list", h, []byte(`{"data":[]}`), 200, map[string]any{"caller_scope": scope}})
	var r struct {
		Headers http.Header
		Body    []byte
	}
	if err := json.Unmarshal(e.Result, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Body) != 0 {
		t.Errorf("the plugin must never change the model list: %s", r.Body)
	}
	return r.Headers.Get(reportHeader)
}

func reportPayload(t *testing.T, v any) string {
	t.Helper()
	return base64.RawURLEncoding.EncodeToString(mustJSON(t, v))
}

func TestRTKReports(t *testing.T) {
	register(t, "")
	alice := callerScopeFor("fairshare:alice")
	now := time.Now()
	// Alice's chat, as the proxy saw it.
	st.Lock()
	st.db.record(now, alice, "Claude Code", mustScan(t, claudeBody, http.Header{"X-Claude-Code-Session-Id": {"chat-1"}}))
	st.Unlock()

	if got := modelList(t, alice, ""); got != "" {
		t.Errorf("a plain model list gets no answer: %q", got)
	}
	if got := modelList(t, alice, "probe"); got != "ok "+pluginVersion {
		t.Errorf("probe: %q", got)
	}
	ts := now.Unix()
	hour := ts / 3600 * 3600
	report := map[string]any{"v": 1,
		"d": [][]any{
			{ts, "chat-1", 1, "cd /repo && git status", "toolu_a"},
			{ts, "chat-1", 1, "git diff --stat", "toolu_b"},
			{ts, "chat-1", 0, "make build", "toolu_c"},
			{ts, "other-chat", 1, "ls -la", "toolu_d"},
		},
		"s": [][]any{{hour, 1500, 3}},
	}
	if got := modelList(t, alice, reportPayload(t, report)); got != "ok "+pluginVersion {
		t.Fatalf("report: %q", got)
	}
	// The reporter sends the same rows again, and the hour's savings grew.
	report["s"] = [][]any{{hour, 2000, 4}}
	modelList(t, alice, reportPayload(t, report))

	r := buildReport(url.Values{"name": {"alice"}}, now)
	if r.RTK.Rewritten != 3 || r.RTK.Passed != 1 || r.RTK.Saved != 2000 || r.RTK.Chats != 1 {
		t.Errorf("rtk: %+v", r.RTK)
	}
	if len(r.RTK.Programs) != 3 || r.RTK.Programs[0].Name != "git" || r.RTK.Programs[0].Rewritten != 2 {
		t.Errorf("programs: %+v", r.RTK.Programs)
	}
	if len(r.People) != 1 || r.People[0].RTKReport.IsZero() || r.People[0].RTKShare != 0.75 {
		t.Errorf("people: %+v", r.People)
	}

	for _, bad := range []string{"%%%", base64.RawURLEncoding.EncodeToString([]byte("[1,2]")), reportPayload(t, map[string]any{"v": 2})} {
		if got := modelList(t, alice, bad); !strings.HasPrefix(got, "error ") {
			t.Errorf("%q should be refused: %q", bad, got)
		}
	}
	// Execution responses are left alone without reading them.
	e := invoke(t, "response.intercept_after", struct {
		Kind           string
		RequestHeaders http.Header
	}{"execution", http.Header{reportHeader: {"probe"}}})
	if string(e.Result) != "{}" {
		t.Errorf("execution response: %s", e.Result)
	}
}

func TestDeniedCalls(t *testing.T) {
	register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	turn := func(id, name, input, result string, isError bool) string {
		return `{"messages": [
		  {"role": "assistant", "content": [{"type": "tool_use", "id": "` + id + `", "name": "` + name + `", "input": ` + input + `}]},
		  {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "` + id + `", "is_error": ` + fmt.Sprint(isError) + `, "content": "` + result + `"}]}]}`
	}
	rec := func(client, body string) {
		t.Helper()
		st.Lock()
		st.db.record(now, "p", client, mustScan(t, body, http.Header{"X-Claude-Code-Session-Id": {"s"}}))
		st.Unlock()
	}
	rec("Claude Code", turn("1", "Bash", `{"command": "git push"}`, "The user doesn't want to proceed with this tool use. The tool use was rejected (eg. if it was a file edit, the new_string was NOT written to the file)", true))
	rec("Claude Code", turn("2", "Bash", `{"command": "ssh prod"}`, "Permission for this action was denied by the Claude Code auto mode classifier. Reason: [Production Deploy].", true))
	rec("Claude Code", turn("3", "mcp__github__merge_pr", `{}`, "Permission to use mcp__github__merge_pr has been denied because of a rule in your settings.", true))
	rec("Claude Code", turn("4", "Bash", `{"command": "curl x"}`, "PreToolUse:Bash hook error: context-mode: curl/wget redirected.", true))
	rec("Claude Code", turn("5", "Bash", `{"command": "false"}`, "Exit code 1", true))
	rec("Claude Code", turn("6", "Bash", `{"command": "echo The user doesn't want to proceed with this tool use"}`, "The user doesn't want to proceed with this tool use", false))
	rec("Codex", `{"input": [{"type": "message", "role": "user", "content": []},
	  {"type": "function_call", "name": "shell", "arguments": "{\"command\": [\"bash\", \"-lc\", \"git push\"]}", "call_id": "c1"},
	  {"type": "function_call_output", "call_id": "c1", "output": "exec command rejected by user"},
	  {"type": "custom_tool_call", "name": "apply_patch", "input": "x", "call_id": "c2"},
	  {"type": "custom_tool_call_output", "call_id": "c2", "output": [{"type": "input_text", "text": "Script error:\npatch rejected: writing outside of the project; rejected by user approval settings"}]}]}`)

	r := buildReport(nil, now)
	if r.Totals.Calls != 8 || r.Totals.Denied != 6 || r.Totals.Errors != 1 {
		t.Errorf("totals: %+v", r.Totals)
	}
	got := map[string]deniedRow{}
	for _, d := range r.Denied {
		got[d.Agent+" "+d.Tool+" "+d.Detail] = d
	}
	want := map[string]deniedRow{
		"Claude Code Bash git":         {Prompt: 1, Total: 1},
		"Claude Code Bash ssh":         {Auto: 1, Total: 1},
		"Claude Code Bash curl":        {Hook: 1, Total: 1},
		"Claude Code github merge_pr ": {Rule: 1, Total: 1},
		"Codex shell git":              {Prompt: 1, Total: 1},
		"Codex apply_patch ":           {Rule: 1, Total: 1},
	}
	if len(got) != len(want) {
		t.Errorf("denied rows: %+v", r.Denied)
	}
	for k, w := range want {
		g := got[k]
		if g.Prompt != w.Prompt || g.Auto != w.Auto || g.Rule != w.Rule || g.Hook != w.Hook || g.Total != w.Total {
			t.Errorf("%s: %+v, want %+v", k, g, w)
		}
	}
	for _, g := range r.Groups {
		if g.ID == "mcp:github" && g.Denied != 1 {
			t.Errorf("github group: %+v", g)
		}
	}
}
