package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// stored returns every request in the ledger's database, oldest first.
func stored(t *testing.T, l *ledger) []event {
	t.Helper()
	if l.db == nil {
		t.Skip("this system has no SQLite library")
	}
	var out []event
	if err := l.db.query("SELECT "+requestColumns+" FROM requests ORDER BY at, id", func(r sqliteRow) { out = append(out, eventOf(r)) }); err != nil {
		t.Fatal(err)
	}
	return out
}

func openLedger(t *testing.T, path string, now time.Time) *ledger {
	t.Helper()
	l, err := loadLedger(path, now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.close)
	return l
}

func TestLedgerFiles(t *testing.T) {
	for in, want := range map[string][2]string{
		"/d/usage.jsonl":   {"/d/usage.db", "/d/usage.jsonl"},
		"/d/usage.db":      {"/d/usage.db", "/d/usage.jsonl"},
		"/d/team.sqlite3":  {"/d/team.sqlite3", "/d/team.jsonl"},
		"/d.x/usage":       {"/d.x/usage.db", "/d.x/usage"},
		"/d/usage.txt.log": {"/d/usage.txt.db", "/d/usage.txt.log"},
	} {
		if db, lines := ledgerFiles(in); db != want[0] || lines != want[1] {
			t.Errorf("%s: %s and %s, want %v", in, db, lines, want)
		}
	}
}

// The first start on the database copies the whole old usage file, including
// what is past 7 days and two equal requests, and leaves the file alone.
func TestLedgerImportsOldFile(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "usage.jsonl")
	at := func(ago time.Duration, cost float64) event {
		return event{T: now.Add(-ago).UnixMilli(), User: "alice", Model: "claude-sonnet-5-5", Cost: cost, In: 10}
	}
	twin := at(time.Hour, 0.1+0.2)
	var raw []byte
	for _, e := range []event{at(30*window24h, 1), at(8*window24h, 2), twin, twin} {
		line, _ := json.Marshal(e)
		raw = append(append(raw, line...), '\n')
	}
	raw = append(raw, `{"t":17,"u":"ali`...)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	for start := 1; start <= 2; start++ {
		l := openLedger(t, path, now)
		if got := stored(t, l); len(got) != 4 || got[2] != twin || got[3] != twin {
			t.Fatalf("start %d: the database holds %+v", start, got)
		}
		if _, n := l.spend("alice", window7d, now); n != 2 || len(l.events["alice"]) != 2 {
			t.Errorf("start %d: %d requests count toward the limit, %d in memory, want 2", start, n, len(l.events["alice"]))
		}
		l.close()
	}
	if after, _ := os.ReadFile(path); string(after) != string(raw) {
		t.Error("the old usage file changed")
	}
	info, err := os.Stat(filepath.Join(filepath.Dir(path), "usage.db"))
	if err != nil || os.PathSeparator == '/' && info.Mode().Perm() != 0o600 {
		t.Errorf("database file: %v %v", info, err)
	}
}

// Requests older than 7 days leave memory and stay in the database.
func TestLedgerKeepsEverything(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	start := time.Now()
	l := openLedger(t, path, start)
	const weeks = 60
	for i := range weeks {
		now := start.Add(time.Duration(i) * window7d * 2)
		if err := l.add(event{T: now.UnixMilli(), User: "alice", Model: "m", Cost: float64(i)}, now); err != nil {
			t.Fatal(err)
		}
		if n := len(l.events["alice"]); n != 1 {
			t.Fatalf("%d requests in memory, want 1", n)
		}
	}
	l.close()
	l = openLedger(t, path, start.Add(weeks*window7d*2))
	if got := stored(t, l); len(got) != weeks || len(l.events) != 0 {
		t.Errorf("%d requests in the database and %d people in memory, want %d and 0", len(got), len(l.events), weeks)
	}
}

// A request the database can't take waits in the lines file, and the next
// start moves it to the database.
func TestLedgerWriteFails(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "usage.db")
	l := openLedger(t, path, now)
	stored(t, l)
	add := func(cost float64) {
		t.Helper()
		if err := l.add(event{T: now.UnixMilli(), User: "alice", Model: "m", Cost: cost, Provider: "claude", Account: "x.json"}, now); err != nil {
			t.Fatal(err)
		}
	}
	add(1)
	if err := l.db.exec("ALTER TABLE requests RENAME TO gone"); err != nil {
		t.Fatal(err)
	}
	add(2)
	if err := l.db.exec("DROP INDEX requests_at; ALTER TABLE gone RENAME TO requests"); err != nil {
		t.Fatal(err)
	}
	l.close()
	add(3) // after shutdown
	l = openLedger(t, path, now)
	got := stored(t, l)
	if len(got) != 3 || got[0].Cost+got[1].Cost+got[2].Cost != 6 || got[2].Account != "x.json" {
		t.Errorf("the database holds %+v", got)
	}
}

// A damaged database is renamed, never deleted, and usage starts again.
func TestLedgerDamagedDatabase(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "usage.db")
	junk := "this is not a database, but it is long enough to be read as one's header.........................."
	if err := os.WriteFile(path, []byte(junk), 0o600); err != nil {
		t.Fatal(err)
	}
	l := openLedger(t, path, now)
	if got := stored(t, l); len(got) != 0 {
		t.Errorf("the new database holds %+v", got)
	}
	kept, _ := filepath.Glob(path + ".unreadable-*")
	if len(kept) != 1 {
		t.Fatalf("renamed files: %v", kept)
	}
	if raw, _ := os.ReadFile(kept[0]); string(raw) != junk {
		t.Errorf("the renamed file holds %q", raw)
	}
}

// Without a SQLite library every request goes to the lines file, which is
// never cut, and a later start with the library copies it over.
func TestLedgerWithoutSQLite(t *testing.T) {
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	sqliteAvailable = false
	defer func() { sqliteAvailable = true }()
	now := time.Now()
	path := filepath.Join(t.TempDir(), "usage.db")
	l := openLedger(t, path, now)
	for i, when := range []time.Time{now, now.Add(window7d * 2)} {
		if err := l.add(event{T: when.UnixMilli(), User: "alice", Model: "m", Cost: float64(i)}, when); err != nil {
			t.Fatal(err)
		}
	}
	l = openLedger(t, path, now.Add(window7d*2))
	if n := len(l.events["alice"]); n != 1 {
		t.Errorf("%d requests in memory, want 1", n)
	}
	sqliteAvailable = true
	if got := stored(t, openLedger(t, path, now)); len(got) != 2 {
		t.Errorf("the database holds %+v", got)
	}
}

// Each stored request names the provider and the account that answered, and
// a core that shuts the plugin down and registers it again loses nothing.
func TestUsageStored(t *testing.T) {
	setup(t, "")
	handle := func(id string) {
		call(t, "usage.handle", map[string]any{"RequestID": id, "APIKey": "fairshare:alice", "Provider": "claude", "AuthID": "claude-a@example.com.json",
			"Model": "claude-sonnet-5-5", "Detail": map[string]any{"InputTokens": 100, "OutputTokens": 5}})
	}
	handle("r1")
	path := st.led.path
	call(t, "plugin.shutdown", map[string]any{})
	handle("r2")
	call(t, "plugin.register", map[string]any{"config_yaml": []byte("price_sync: false\napp_prices_db: off\ndata_file: " + path + "\nusers: [{name: alice, key: " + aliceKey + "}]"), "schema_version": 13})
	stopPriceSync()
	got := stored(t, st.led)
	if len(got) != 2 {
		t.Fatalf("the database holds %+v", got)
	}
	for _, e := range got {
		if e.Provider != "claude" || e.Account != "claude-a@example.com.json" || e.User != "alice" || e.In != 100 || e.Out != 5 {
			t.Errorf("stored %+v", e)
		}
	}
}

// The database keeps the time it started to get every key's requests, so a
// restart doesn't move it.
func TestLedgerSince(t *testing.T) {
	now := time.Now()
	later := now.Add(48 * time.Hour)
	path := filepath.Join(t.TempDir(), "usage.db")
	l := openLedger(t, path, now)
	stored(t, l)
	if l.since != now.UnixMilli() {
		t.Errorf("first start: %d, want %d", l.since, now.UnixMilli())
	}
	l.close()
	l = openLedger(t, path, later)
	if l.since != now.UnixMilli() {
		t.Errorf("second start: %d, want %d", l.since, now.UnixMilli())
	}
	// A database that can't take the time still opens, and the start stands in.
	if err := l.db.exec("DROP TABLE marks; CREATE VIEW marks AS SELECT 'other' AS name, 1 AS at"); err != nil {
		t.Fatal(err)
	}
	l.close()
	if l = openLedger(t, path, later); l.since != later.UnixMilli() {
		t.Errorf("without a place to save it: %d, want %d", l.since, later.UnixMilli())
	}
}

// Requests without a person survive the lines file too.
func TestLinesFileKeepsUnlisted(t *testing.T) {
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	sqliteAvailable = false
	defer func() { sqliteAvailable = true }()
	now := time.Now()
	path := filepath.Join(t.TempDir(), "usage.db")
	e := event{T: now.UnixMilli(), Model: "m", Cost: 2, Provider: "claude", Account: "a.json"}
	if err := openLedger(t, path, now).add(e, now); err != nil {
		t.Fatal(err)
	}
	if l := openLedger(t, path, now); len(l.events[""]) != 1 || l.events[""][0] != e || l.last30d(now).from != 0 {
		t.Errorf("without SQLite: %+v", l.events)
	}
	sqliteAvailable = true
	for start := 1; start <= 2; start++ {
		l := openLedger(t, path, now)
		if got := stored(t, l); len(got) != 1 || got[0] != e || len(l.events[""]) != 1 {
			t.Errorf("start %d: the database holds %+v and memory %+v", start, got, l.events)
		}
		l.close()
	}
}

func TestLast30Days(t *testing.T) {
	now := time.Now()
	l := openLedger(t, filepath.Join(t.TempDir(), "usage.db"), now)
	stored(t, l)
	if m := l.last30d(now); m.from != 0 {
		t.Errorf("without requests: %+v", m)
	}
	add := func(ago time.Duration, person string, cost float64) int64 {
		t.Helper()
		e := event{T: now.Add(-ago).UnixMilli(), User: person, Model: "m", Cost: cost}
		if err := l.add(e, now); err != nil {
			t.Fatal(err)
		}
		return e.T
	}
	add(31*window24h, "alice", 100)
	first := add(29*window24h, "", 2)
	add(time.Hour, "alice", 3)
	if m := l.last30d(now.Add(59 * time.Second)); m.from != 0 {
		t.Errorf("the database was asked twice within a minute: %+v", m)
	}
	if m := l.last30d(now.Add(time.Minute)); m.cost != 5 || m.from != first {
		t.Errorf("got %+v, want 5 dollars from %d", m, first)
	}
	plan := ""
	if err := l.db.query("EXPLAIN QUERY PLAN "+sumRequests, func(r sqliteRow) { plan += r.text(3) }, int64(0), int64(1)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan, "requests_at") {
		t.Errorf("no index serves the 30-day sum: %s", plan)
	}
}

func TestPerAccount(t *testing.T) {
	const h = int64(3600000)
	for _, now := range []int64{1700000250000, 1700002800000} { // within an hour, and on the hour
		end := (now + h - 1) / h * h
		start := end - 168*h
		l := ledger{events: map[string][]event{
			"alice": {
				{T: start, Account: "a", Provider: "old", Cost: 99}, {T: start + 1, Account: "a", Provider: "old", Cost: 1},
				{T: now, Account: "a", Provider: "claude", Cost: 2}, {T: now + 1, Account: "a", Cost: 99},
			},
			"": {{T: start + h, Account: "b", Provider: "codex", Cost: 4}, {T: end - h, Cost: 99}, {T: now, Account: "a", Provider: "claude", Cost: 8}},
		}}
		from, list := l.perAccount(time.UnixMilli(now))
		if from != start || len(list) != 2 {
			t.Fatalf("now %d: from %d, want %d, with %+v", now, from, start, list)
		}
		for i, want := range []struct {
			id, provider string
			costs        map[int]float64
		}{{"a", "claude", map[int]float64{0: 1, 167: 10}}, {"b", "codex", map[int]float64{0: 4}}} {
			a := list[i]
			if a.ID != want.id || a.Provider != want.provider || len(a.Costs1h) != 168 {
				t.Fatalf("now %d: got %s from %s with %d hours", now, a.ID, a.Provider, len(a.Costs1h))
			}
			for hour, cost := range a.Costs1h {
				if cost != want.costs[hour] {
					t.Errorf("now %d, %s, hour %d: got %v, want %v", now, a.ID, hour, cost, want.costs[hour])
				}
			}
		}
	}
}
