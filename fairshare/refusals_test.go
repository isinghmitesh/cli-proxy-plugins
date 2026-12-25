package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// savedRefusals reads the table, oldest first.
func savedRefusals(t *testing.T, l *ledger) (rows []refusal) {
	t.Helper()
	if !l.refused.stored {
		t.Skip("this system has no SQLite library")
	}
	err := readFile(l.file, func(db *sqliteDB) error {
		return db.query("SELECT "+refusalColumns+" FROM refusals ORDER BY at, reason", func(r sqliteRow) { rows = append(rows, refusalOf(r)) })
	})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// load reads the config again, with the ledger that is open or a new one.
func load(t *testing.T, path, limits, users string) {
	t.Helper()
	call(t, "plugin.register", map[string]any{"schema_version": 13,
		"config_yaml": []byte("price_sync: false\napp_prices_db: off\ndata_file: " + path + "\n" + limits + "\nusers: [" + users + "]")})
	stopPriceSync()
}

// refusedOf is what the admin's usage answer says about one person.
func refusedOf(t *testing.T, name string) ([]refusedBlock, int64) {
	t.Helper()
	out, _ := admin(t)
	for _, u := range out.Users {
		if u.Name == name {
			return u.Refused, u.RefusedSince
		}
	}
	t.Fatalf("no %s in %+v", name, out.Users)
	return nil, 0
}

// Every way to be refused is counted under its own reason.
func TestRefusalReasons(t *testing.T) {
	setup(t, "  - {name: carl, key: sk-team-cccccccccccccccccccccccc, disabled: true}\n"+
		"  - {name: dora, key: sk-team-dddddddddddddddddddddddd, rpm: 1, fable: false}\n"+
		"  - {name: emil, key: sk-team-eeeeeeeeeeeeeeeeeeeeeeee, limit_5h: 0, limit_7d: 1}\n"+
		"  - {name: fred, key: sk-team-ffffffffffffffffffffffff, limit_5h: 0, fable_limit_5h: 0.5}\n"+
		"  - {name: gina, key: sk-team-gggggggggggggggggggggggg, limit_5h: 0, fable_limit_7d: 0.5}\n")
	refused := func(name, id, model string) {
		t.Helper()
		if r := intercept(t, "fairshare:"+name, id, model); r["Terminate"] != true {
			t.Fatalf("%s wasn't refused %s: %v", name, model, r)
		}
	}
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	usage(t, "fairshare:emil", "u2", "claude-opus-5-5", 300_000, 0)
	usage(t, "fairshare:fred", "u3", "claude-fable-5-2", 100_000, 0)
	usage(t, "fairshare:gina", "u4", "claude-fable-5-2", 100_000, 0)
	refused("alice", "a1", "claude-opus-5-5")
	refused("alice", "a2", "claude-opus-5-5")
	refused("bob", "b1", "gpt-6-luna")
	intercept(t, "fairshare:bob", "b2", "claude-haiku-5-5")
	refused("bob", "b3", "claude-haiku-5-5")
	refused("dora", "d1", "claude-fable-5-2")
	intercept(t, "fairshare:dora", "d2", "claude-haiku-5-5")
	refused("dora", "d3", "claude-haiku-5-5")
	refused("emil", "e1", "claude-haiku-5-5")
	refused("fred", "f1", "claude-fable-5-2")
	refused("gina", "g1", "claude-fable-5-2")
	// The core asks nothing more about a disabled key. Only requests to a model count.
	for _, r := range [][2]string{{"POST", "/v1/messages"}, {"POST", "/v1/messages/count_tokens"}, {"GET", "/v1/models"}, {"GET", "/v1/responses"}, {"POST", "/v1beta/models/x:countTokens"}} {
		call(t, "frontend_auth.authenticate", map[string]any{"Method": r[0], "Path": r[1], "Headers": map[string][]string{"X-Api-Key": {"sk-team-cccccccccccccccccccccccc"}}})
	}
	for name, want := range map[string]map[string]int64{
		"alice": {whyLimit5h: 2}, "bob": {whyModel: 1, whyRunning: 1}, "carl": {whyDisabled: 2}, "dora": {whyFable: 1, whyRPM: 1},
		"emil": {whyLimit7d: 1}, "fred": {whyFableLimit5h: 1}, "gina": {whyFableLimit7d: 1},
	} {
		got, since := refusedOf(t, name)
		n := map[string]int64{}
		for _, b := range got {
			n[b.Reason] += b.Requests
		}
		if fmt.Sprint(n) != fmt.Sprint(want) || len(got) != len(want) || since == 0 {
			t.Errorf("%s: %+v since %d, want %v", name, got, since, want)
		}
	}
}

// Someone over both limits is out until the later one has room, and that is the
// limit to look at. One for every model comes before one for Fable.
func TestRefusalOfTheLongestLimit(t *testing.T) {
	setup(t, "fable_limit_7d: 0.1\n")
	st.led.setPeople(st.cfg.users, time.Now())
	now := time.Now()
	record(t, event{T: now.Add(-6 * time.Hour).UnixMilli(), User: "alice", Model: "m", Cost: 9.5}, event{T: now.Add(-time.Hour).UnixMilli(), User: "alice", Model: "claude-fable-5-2", Cost: 1.5})
	r := intercept(t, "fairshare:alice", "a1", "claude-fable-5-2")
	if !strings.Contains(rejectMessage(t, r), "limit for the last 5 hours") {
		t.Errorf("the message changed: %s", rejectMessage(t, r))
	}
	got, _ := refusedOf(t, "alice")
	if want := now.Add(-6 * time.Hour).Add(window7d).Unix(); len(got) != 1 || got[0].Reason != whyLimit7d || got[0].Until != want {
		t.Errorf("got %+v, want the 7-day limit until %d", got, want)
	}
}

// Tries again belong to the same block, however they come, until 15 minutes
// after the limit had room again.
func TestRefusalBlocks(t *testing.T) {
	start := time.UnixMilli(1_797_000_000_000) // a full five minutes
	at := func(m float64) time.Time { return start.Add(time.Duration(m * float64(time.Minute))) }
	l := openLedger(t, filepath.Join(t.TempDir(), "usage.db"), start)
	l.setPeople([]*user{{Name: "ann"}}, start)
	l.refused.loaded = true
	for i := range 600 { // twice a second for five minutes
		l.refuse("ann", whyLimit5h, at(1).Add(time.Duration(i)*time.Second/2), at(120))
	}
	l.refuse("ann", whyLimit5h, at(110), at(130)) // by hand, much later
	l.refuse("ann", whyLimit5h, at(144), at(150)) // one request went through, and the limit was full again
	l.refuse("ann", whyLimit5h, at(165), at(200)) // 15 minutes later
	l.refuse("ann", whyRPM, at(166), time.Time{})
	l.refuse("ann", whyRPM, at(180.9), time.Time{})
	l.refuse("ann", whyRPM, at(196), time.Time{})
	if n := len(l.refused.rows["ann"]); n != 8 {
		t.Errorf("%d rows in memory, want 8", n)
	}
	got, _ := l.refusedLately("ann", at(300))
	full := [][2]int64{{at(1).Unix(), at(130).Unix()}, {at(144).Unix(), at(150).Unix()}}
	want := []refusedBlock{{whyLimit5h, at(1).Unix(), at(150).Unix(), 602, full}, {whyLimit5h, at(165).Unix(), at(200).Unix(), 1, nil},
		{whyRPM, at(166).Unix(), at(180.9).Unix(), 2, nil}, {whyRPM, at(196).Unix(), at(196).Unix(), 1, nil}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	// A window has the blocks that reach into it, with their real ends and its own requests.
	var rows []refusal
	for _, row := range l.refused.rows["ann"] {
		rows = append(rows, *row)
	}
	in := func(from, to float64) []refusedBlock {
		return blocksOf(rows, at(from).UnixMilli(), at(to).UnixMilli())["ann"]
	}
	if got := in(20, 60); !reflect.DeepEqual(got, []refusedBlock{{whyLimit5h, at(1).Unix(), at(150).Unix(), 0, full}}) {
		t.Errorf("while the limit was full and nobody tried: %+v", got)
	}
	if got := in(105, 115); !reflect.DeepEqual(got, []refusedBlock{{whyLimit5h, at(1).Unix(), at(150).Unix(), 1, full}}) {
		t.Errorf("one try: %+v", got)
	}
	if got := in(131, 143); len(got) != 0 {
		t.Errorf("while the limit had room inside a block: %+v", got)
	}
	if got := in(150, 165); len(got) != 0 {
		t.Errorf("between two blocks: %+v", got)
	}
	if got := in(170, 180); len(got) != 1 || got[0].Reason != whyLimit5h {
		t.Errorf("only a dollar limit lasts without tries: %+v", got)
	}
}

// Raising a limit or removing the person ends a block, and lowering doesn't.
func TestRefusalEndsWithTheLimit(t *testing.T) {
	setup(t, "")
	path, alice := st.led.path, "{name: alice, key: "+aliceKey+"}"
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0) // $1.20
	intercept(t, "fairshare:alice", "a1", "claude-opus-5-5")
	until := func() time.Duration {
		t.Helper()
		got, _ := refusedOf(t, "alice")
		if len(got) != 1 {
			t.Fatalf("got %+v", got)
		}
		return time.Until(time.Unix(got[0].Until, 0)).Round(time.Minute)
	}
	if d := until(); d != 5*time.Hour {
		t.Errorf("free in %v, want 5h", d)
	}
	load(t, path, "limit_5h: 0.5", alice)
	if d := until(); d != 5*time.Hour {
		t.Errorf("with a lower limit: free in %v, want 5h", d)
	}
	load(t, path, "limit_5h: 2", alice)
	if d := until(); d != 0 {
		t.Errorf("with a higher limit: free in %v", d)
	}
	load(t, path, "limit_5h: 1", alice)
	intercept(t, "fairshare:alice", "a2", "claude-opus-5-5")
	if d := until(); d != 5*time.Hour {
		t.Errorf("refused again at once: free in %v, want the same block for 5h", d)
	}
	load(t, path, "limit_5h: 1", "{name: bob, key: "+bobKey+"}")
	st.led.saveRefusals()
	if rows := savedRefusals(t, st.led); len(rows) != 1 || rows[0].until > time.Now().UnixMilli() || rows[0].requests != 2 {
		t.Errorf("after removing her: %+v", rows)
	}
	// The limit changed while the plugin was off.
	load(t, path, "limit_5h: 1", alice)
	time.Sleep(2 * time.Millisecond) // what happens in the millisecond she is added counts for the one before her
	usage(t, "fairshare:alice", "u2", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a3", "claude-opus-5-5")
	call(t, "plugin.shutdown", nil)
	load(t, path, "limit_5h: 5", alice)
	if d := until(); d != 0 {
		t.Errorf("raised while the plugin was off: free in %v", d)
	}
}

// A restart goes on with the same block and the same counts, also right after a
// refusal, and the time that recording began doesn't move.
func TestRefusalsAreSaved(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a1", "claude-opus-5-5")
	intercept(t, "fairshare:alice", "a2", "claude-opus-5-5")
	path := st.led.path
	before, since := refusedOf(t, "alice")
	st.led.refused.since -= 5000 // recording began before this second
	for _, method := range []string{"plugin.shutdown", "plugin.quiesce"} {
		call(t, method, nil)
		if rows := savedRefusals(t, st.led); len(rows) != 1 || rows[0].requests != before[0].Requests || rows[0].why != whyLimit5h || rows[0].person != "alice" {
			t.Fatalf("%s saved %+v, want %+v", method, rows, before)
		}
		st.led.close()
		load(t, path, "limit_5h: 1\nlimit_7d: 10", "{name: alice, key: "+aliceKey+"}, {name: bob, key: "+bobKey+"}")
		got, began := refusedOf(t, "alice")
		if !reflect.DeepEqual(got, before) || began != since {
			t.Errorf("after %s: %+v since %d, want %+v since %d", method, got, began, before, since)
		}
		intercept(t, "fairshare:alice", "a3"+method, "claude-opus-5-5")
		if before, _ = refusedOf(t, "alice"); len(before) != 1 || before[0].From != got[0].From || before[0].Requests != got[0].Requests+1 {
			t.Errorf("the next refusal: %+v after %+v", before, got)
		}
	}
	// The core's own way to stop a plugin.
	cliproxyPluginShutdown()
	if rows := savedRefusals(t, st.led); len(rows) != 1 || rows[0].requests != 4 {
		t.Errorf("the C function saved %+v", rows)
	}
}

// A client in a loop writes nothing by itself and adds one row in five minutes.
func TestRefusalsInALoop(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	for i := range 3000 {
		intercept(t, "fairshare:alice", fmt.Sprint("a", i), "claude-opus-5-5")
	}
	if n := len(st.led.refused.rows["alice"]); n > 2 {
		t.Errorf("%d rows in memory", n)
	}
	if rows := savedRefusals(t, st.led); len(rows) != 0 {
		t.Errorf("already saved: %+v", rows)
	}
	if st.led.refused.timer == nil {
		t.Error("nothing will save them")
	}
	if n := len(st.active); n != 0 {
		t.Errorf("%d refused requests count as running", n)
	}

	// Weeks of it with a database that takes nothing.
	l, now := openLedger(t, filepath.Join(t.TempDir(), "usage.db"), time.Now()), time.Now()
	for i := range 3 * maxRefusals {
		l.refuse("ann", whyRPM, now.Add(time.Duration(i)*refusalRow), time.Time{})
	}
	if n, d := len(l.refused.rows["ann"]), len(l.refused.dirty); n != maxRefusals || d != maxRefusals {
		t.Errorf("%d rows and %d unsaved, want %d", n, d, maxRefusals)
	}
}

// While the database is locked or broken, requests are refused as fast as ever
// and nothing is lost.
func TestRefusalsWithALockedDatabase(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a1", "claude-opus-5-5")
	savedRefusals(t, st.led)
	other, err := sqliteOpen(st.led.file, true)
	if err != nil {
		t.Fatal(err)
	}
	defer other.close()
	if err := other.exec("BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { st.led.saveRefusals(); close(done) }()
	var slowest time.Duration
	for i, stop := 0, false; !stop; i++ {
		began := time.Now()
		intercept(t, "fairshare:alice", fmt.Sprint("b", i), "claude-opus-5-5")
		slowest = max(slowest, time.Since(began))
		select {
		case <-done:
			stop = true
		case <-time.After(5 * time.Millisecond):
		}
	}
	if slowest > time.Second {
		t.Errorf("a request waited %v for the disk", slowest)
	}
	st.Lock()
	retry, tries := st.led.refused.timer != nil, st.led.refused.rows["alice"][0].requests
	st.Unlock()
	if !retry {
		t.Error("nothing tries again")
	}
	if err := other.exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	st.led.saveRefusals()
	if rows := savedRefusals(t, st.led); len(rows) == 0 || rows[0].requests != tries {
		t.Errorf("saved %+v, want %d requests", rows, tries)
	}
}

// A refusal that arrives while a save writes isn't lost.
func TestRefusalDuringASave(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a1", "claude-opus-5-5")
	savedRefusals(t, st.led)
	other, err := sqliteOpen(st.led.file, true)
	if err != nil {
		t.Fatal(err)
	}
	defer other.close()
	if err := other.exec("BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { st.led.saveRefusals(); close(done) }()
	for waits := false; !waits; { // until the save has copied what it writes
		time.Sleep(time.Millisecond)
		st.Lock()
		waits = st.led.refused.timer == nil
		st.Unlock()
	}
	intercept(t, "fairshare:alice", "a2", "claude-opus-5-5")
	if err := other.exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	<-done
	count := func() (n int64) {
		for _, row := range savedRefusals(t, st.led) {
			n += row.requests
		}
		return n
	}
	if n := count(); n != 1 {
		t.Fatalf("the save has %d requests, want the one from before it", n)
	}
	st.led.saveRefusals()
	if n := count(); n != 2 {
		t.Errorf("the next save has %d requests, want 2", n)
	}
}

// Another data file gets the refusals from then on, and the old one those before.
func TestRefusalsAndAnotherFile(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a1", "claude-opus-5-5")
	old := st.led
	savedRefusals(t, old)
	load(t, filepath.Join(t.TempDir(), "other.db"), "limit_5h: 1", "{name: alice, key: "+aliceKey+"}")
	if rows := savedRefusals(t, old); len(rows) != 1 {
		t.Errorf("the old file has %+v", rows)
	}
	if got, since := refusedOf(t, "alice"); len(got) != 0 || since == 0 {
		t.Errorf("the new file has %+v since %d", got, since)
	}
}

// Memory keeps the last 7 days, and the database everything.
func TestOldRefusalsLeaveMemory(t *testing.T) {
	now := time.Now()
	l := openLedger(t, filepath.Join(t.TempDir(), "usage.db"), now)
	stored(t, l)
	l.refuse("ann", whyRPM, now.Add(-8*window24h), time.Time{})
	l.refuse("bob", whyRPM, now.Add(-8*window24h), time.Time{})
	l.refuse("bob", whyLimit7d, now.Add(-8*window24h), now.Add(-6*window24h))
	l.saveRefusals()
	r := l.refused
	if len(r.rows["ann"]) != 0 || len(r.rows["bob"]) != 1 || len(r.newest) != 1 || len(r.dirty) != 0 {
		t.Errorf("in memory: %+v, %d newest, %d unsaved", r.rows, len(r.newest), len(r.dirty))
	}
	if rows := savedRefusals(t, l); len(rows) != 3 {
		t.Errorf("saved: %+v", rows)
	}
}

// Someone refused between a start and the first read of the database is still in
// the block from before the start.
func TestRefusalBeforeTheFirstRead(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "usage.db")
	l := openLedger(t, path, now)
	stored(t, l)
	l.refuse("ann", whyLimit5h, now.Add(-time.Hour), now.Add(time.Hour))
	l.refuse("ann", whyRPM, now.Add(-time.Hour), time.Time{})
	l.saveRefusals()
	l.close()
	l = openLedger(t, path, now)
	l.refuse("ann", whyLimit5h, now, now.Add(time.Hour))
	l.refuse("ann", whyLimit5h, now.Add(refusalRow), now.Add(time.Hour))
	l.refuse("ann", whyRPM, now, time.Time{})
	for range 2 { // the second save has the blocks that the first one joined
		l.saveRefusals()
	}
	got, _ := l.refusedLately("ann", now.Add(refusalRow))
	i := slices.IndexFunc(got, func(b refusedBlock) bool { return b.Reason == whyLimit5h })
	if len(got) != 3 || got[i].Requests != 3 || got[i].Full != nil {
		t.Errorf("got %+v, want one time by the limit and two by the other reason", got)
	}
	blocks := map[int64]bool{}
	for _, row := range savedRefusals(t, l) {
		if row.why == whyLimit5h {
			blocks[row.block] = true
		}
	}
	if len(blocks) != 1 {
		t.Errorf("%d blocks in the database", len(blocks))
	}
}

// Until the plugin has read the database it says nothing, which isn't the same as
// no refusals. The next try reads it.
func TestRefusalsUnknown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	l := openLedger(t, path, time.Now())
	stored(t, l)
	if err := l.db.exec("CREATE VIEW refusals AS SELECT 1 AS person"); err != nil {
		t.Fatal(err)
	}
	st.led.close()
	st.led = nil
	t.Cleanup(func() { st.led.close() })
	load(t, path, "limit_5h: 1", "{name: alice, key: "+aliceKey+"}")
	now := time.Now().Unix()
	_, raw := own(t, "alice")
	if h := team(t, now-3600, now); h.RefusedSince != 0 || strings.Contains(raw, "refused") {
		t.Errorf("says since %d and %s", h.RefusedSince, raw)
	}
	if err := st.led.db.exec("DROP VIEW refusals"); err != nil {
		t.Fatal(err)
	}
	st.led.saveRefusals()
	if _, since := refusedOf(t, "alice"); since < now-5 {
		t.Errorf("since %d after the next try", since)
	}
}

// The history has the blocks of any window, saved or not, and a teammate only
// their own.
func TestRefusalsInHistory(t *testing.T) {
	setup(t, "")
	now := time.Now()
	day := now.Add(-10 * window24h).Truncate(time.Hour)
	st.Lock()
	st.led.refuse("alice", whyLimit7d, day, day.Add(30*time.Hour))
	st.led.refuse("alice", whyLimit7d, day.Add(3*time.Hour), day.Add(30*time.Hour))
	st.led.refuse("hugo", whyRPM, day.Add(time.Hour), time.Time{}) // who was removed since
	st.Unlock()
	check := func(what string) {
		t.Helper()
		h := team(t, day.Unix()-3600, day.Unix()+7200)
		if p := personIn(h.People, "alice"); p == nil || !reflect.DeepEqual(p.Refused, []refusedBlock{{whyLimit7d, day.Unix(), day.Add(30 * time.Hour).Unix(), 1, nil}}) || p.Requests != 0 || len(p.CostsByStep) == 0 {
			t.Errorf("%s: alice %+v", what, p)
		}
		if p := personIn(h.People, "hugo"); p == nil || p.Listed || len(p.Refused) != 1 || p.Refused[0].Requests != 1 {
			t.Errorf("%s: hugo %+v", what, p)
		}
		if h.RefusedSince == 0 {
			t.Errorf("%s: doesn't say since when", what)
		}
		next := team(t, day.Add(24*time.Hour).Unix(), day.Add(48*time.Hour).Unix())
		if p := personIn(next.People, "alice"); p == nil || len(p.Refused) != 1 || p.Refused[0].Requests != 0 || len(next.People) != 1 {
			t.Errorf("%s: the day after: %+v", what, next.People)
		}
		if h := team(t, day.Add(48*time.Hour).Unix(), day.Add(72*time.Hour).Unix()); len(h.People) != 0 {
			t.Errorf("%s: two days after: %+v", what, h.People)
		}
		mine, raw := askOwn(t, "fairshare:alice", fmt.Sprintf("from=%d&to=%d", day.Unix(), day.Unix()+7200))
		if len(mine.People) != 1 || len(mine.People[0].Refused) != 1 || mine.RefusedSince == 0 || strings.Contains(raw, "hugo") {
			t.Errorf("%s: her own: %s", what, raw)
		}
		if mine, _ := askOwn(t, "fairshare:bob", fmt.Sprintf("from=%d&to=%d", day.Unix(), day.Unix()+7200)); len(mine.People) != 1 || len(mine.People[0].Refused) != 0 {
			t.Errorf("%s: bob gets %+v", what, mine.People)
		}
	}
	check("before a save")
	st.led.saveRefusals()
	check("after a save")
	// The page at now has the last 7 days only.
	if got, _ := refusedOf(t, "alice"); len(got) != 0 {
		t.Errorf("the usage answer has %+v", got)
	}
}

// A name that is removed and added again starts without refusals. An admin
// still finds the old ones in the history.
func TestRefusalsOfANameUsedAgain(t *testing.T) {
	setup(t, "")
	path, alice, bob := st.led.path, "{name: alice, key: "+aliceKey+"}", "{name: bob, key: "+bobKey+"}"
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a1", "claude-opus-5-5")
	time.Sleep(2 * time.Millisecond)
	load(t, path, "limit_5h: 1\nrpm: 1", bob)
	load(t, path, "limit_5h: 1\nrpm: 1", alice+", "+bob)
	now := time.Now().Unix()
	for _, saved := range []string{"unsaved", "saved"} {
		if got, since := refusedOf(t, "alice"); len(got) != 0 || since == 0 {
			t.Errorf("%s: the new alice has %+v", saved, got)
		}
		if mine, _ := askOwn(t, "fairshare:alice", fmt.Sprintf("from=%d&to=%d", now-3600, now+60)); len(mine.People[0].Refused) != 0 {
			t.Errorf("%s: her history has %+v", saved, mine.People[0].Refused)
		}
		if p := personIn(team(t, now-3600, now+60).People, "alice"); p == nil || len(p.Refused) != 1 {
			t.Errorf("%s: an admin gets %+v", saved, p)
		}
		st.led.saveRefusals()
	}
	time.Sleep(2 * time.Millisecond)
	usage(t, "fairshare:alice", "u2", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a2", "claude-opus-5-5")
	if got, _ := refusedOf(t, "alice"); len(got) != 1 || got[0].Requests != 1 {
		t.Errorf("her first refusal: %+v", got)
	}
	if p := personIn(team(t, now-3600, now+60).People, "alice"); len(p.Refused) != 2 {
		t.Errorf("an admin gets %+v", p.Refused)
	}
}

// 0.20.0 still works with the database, and updating again goes on.
func TestRefusalsAndTheVersionBefore(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "usage.db")
	l := openLedger(t, path, now)
	stored(t, l)
	l.refuse("ann", whyLimit5h, now, now.Add(time.Hour))
	l.saveRefusals()
	l.close()
	old, insert := open019(t, path)
	if err := insert.run(event{T: now.UnixMilli(), User: "ann", Model: "m", Cost: 1}.row()[:10]...); err != nil {
		t.Fatal(err)
	}
	if err := old.exec("DELETE FROM marks WHERE name LIKE 'person:%'"); err != nil { // as 0.20.0 does
		t.Fatal(err)
	}
	insert.close()
	old.close()
	later := now.Add(48 * time.Hour)
	l = openLedger(t, path, later)
	l.saveRefusals()
	if got, since := l.refusedLately("ann", later); len(got) != 1 || since != now.Unix() {
		t.Errorf("got %+v since %d, want one since %d", got, since, now.Unix())
	}
}

// Without a SQLite library the refusals since the start are in memory.
func TestRefusalsWithoutSQLite(t *testing.T) {
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	sqliteAvailable = false
	defer func() { sqliteAvailable = true }()
	setup(t, "")
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	intercept(t, "fairshare:alice", "a1", "claude-opus-5-5")
	now := time.Now().Unix()
	if got, since := refusedOf(t, "alice"); len(got) != 1 || since < now-5 || st.led.refused.timer != nil {
		t.Errorf("got %+v since %d", got, since)
	}
	if p := personIn(team(t, now-3600, now+60).People, "alice"); p == nil || len(p.Refused) != 1 {
		t.Errorf("history: %+v", p)
	}
	raw, _ := os.ReadFile(st.led.lines)
	if strings.Contains(string(raw), "limit_5h") {
		t.Errorf("the lines file has %s", raw)
	}
}

// Requests, saves, reads and changes of the config at once, for the race detector.
func TestRefusalsRace(t *testing.T) {
	setup(t, "")
	path := st.led.path
	usage(t, "fairshare:alice", "u1", "claude-opus-5-5", 300_000, 0)
	now := time.Now().Unix()
	var all sync.WaitGroup
	for w := range 4 {
		all.Add(1)
		go func() {
			defer all.Done()
			for i := range 150 {
				switch w {
				case 0:
					intercept(t, "fairshare:alice", fmt.Sprint("r", i), "claude-opus-5-5")
				case 1:
					currentLedger().saveRefusals()
				case 2:
					team(t, now-3600, now+60)
					admin(t)
				case 3:
					if i%10 == 0 {
						body, _ := json.Marshal(map[string]any{"schema_version": 13, "config_yaml": []byte(fmt.Sprintf("price_sync: false\napp_prices_db: off\ndata_file: %s\nlimit_5h: %d\nusers: [{name: alice, key: %s}]", path, 1+i%20, aliceKey))})
						if _, err := safeHandle("plugin.reconfigure", body); err != nil {
							t.Error(err)
						}
					}
				}
			}
		}()
	}
	all.Wait()
	stopPriceSync()
}
