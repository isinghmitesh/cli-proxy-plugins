package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func historySnap(now time.Time, as ...account) *snapshot {
	s := &snapshot{fetchedAt: now, accounts: map[string]account{}}
	for _, a := range as {
		s.accounts[a.id] = a
	}
	return s
}

func TestHistory(t *testing.T) {
	t0 := at("Dec 19 20:00")
	a := func(week, short float64) account {
		return account{id: "a", provider: "claude",
			week:  window{known: true, used: week, resetAt: t0.Add(48 * time.Hour), length: weekLength},
			short: window{known: true, used: short, resetAt: t0.Add(2 * time.Hour), length: shortLength}}
	}
	show := func(id string) string { return fmt.Sprint(historyOf(id)) }

	st.Lock()
	defer st.Unlock()
	st.history, st.historyNew = nil, nil
	defer func() { st.history, st.historyNew = nil, nil }()
	if !recordHistory(historySnap(t0, a(10, 5), account{id: "n", provider: "xai"})) {
		t.Error("a first sample should be written")
	}
	if recordHistory(historySnap(t0.Add(30*time.Second), a(10, 5))) {
		t.Error("the same use in the same step has nothing to write")
	}
	if !recordHistory(historySnap(t0.Add(time.Minute), a(11, 6))) {
		t.Error("changed use should be written")
	}
	recordHistory(historySnap(t0.Add(15*time.Minute), a(12, 7)))
	recordHistory(historySnap(t0.Add(25*time.Minute), a(12, 7)))
	st.history["a"] = st.history["a"][:2]
	var rows []string
	for _, r := range st.historyNew {
		rows = append(rows, fmt.Sprint(r.account, r.at.Sub(t0), r.week, r.short, r.weekResetAt.Sub(t0), r.shortResetAt.Sub(t0)))
	}
	if got, want := strings.Join(rows, "; "), "a0s 10 5 48h0m0s 2h0m0s; a1m0s 11 6 48h0m0s 2h0m0s; a15m0s 12 7 48h0m0s 2h0m0s; a25m0s 12 7 48h0m0s 2h0m0s"; got != want {
		t.Errorf("samples to write:\n got %s\nwant %s", got, want)
	}
	want := fmt.Sprint([][]any{{t0.Add(time.Minute).Unix(), 11.0, 6.0}, {t0.Add(15 * time.Minute).Unix(), 12.0, 7.0}})
	if got := show("a"); got != want {
		t.Errorf("a read in the same step replaces the last sample:\n got %s\nwant %s", got, want)
	}
	if historyOf("n") != nil {
		t.Errorf("an account without quota data has no history: %v", historyOf("n"))
	}

	// The 5-hour window reset at t0+2h, so at t0+3h it is empty. A window
	// the provider never reported is null.
	b := a(20, 50)
	b.week = window{}
	recordHistory(historySnap(t0.Add(3*time.Hour), b))
	h := historyOf("a")
	if last := h[len(h)-1]; last[1] != nil || last[2] != 0.0 {
		t.Errorf("unknown weekly and a reset 5-hour window: %v", last)
	}

	// An account the core no longer lists loses its history.
	c := a(1, 1)
	c.id = "c"
	if !recordHistory(historySnap(t0.Add(4*time.Hour), c)) || historyOf("a") != nil || len(historyOf("c")) != 1 {
		t.Errorf("removed account: a %v, c %v", historyOf("a"), historyOf("c"))
	}

	// Eight days of reads every 10 minutes: the last day keeps every step,
	// the six days before it keep the last read in each half hour, and
	// anything older than 7 days goes.
	st.history = nil
	end := t0.Add(8 * 24 * time.Hour)
	for t := t0; !t.After(end); t = t.Add(historyStep) {
		recordHistory(historySnap(t, a(float64(t.Sub(t0)/time.Hour%100), 1)))
	}
	var fine, coarse int
	kept := st.history["a"]
	for i, s := range kept {
		switch age := end.Sub(s.at); {
		case age > historySpan:
			t.Errorf("a sample from %v is older than 7 days", s.at)
		case age <= historyFine:
			fine++
		default:
			coarse++
			if i+1 < len(kept) && kept[i+1].at.Truncate(historyCoarse).Equal(s.at.Truncate(historyCoarse)) {
				t.Errorf("two samples older than a day in one half hour: %v and %v", s.at, kept[i+1].at)
			}
		}
	}
	if fine != 145 || coarse != 6*48 {
		t.Errorf("kept %d samples from the last day and %d older ones, want 145 and %d", fine, coarse, 6*48)
	}
}

// storedRows is what a history database holds for an account, as
// [hours before now, weekly %, 5-hour %] with -1 for unknown.
func storedRows(t *testing.T, path, id string, now time.Time) string {
	t.Helper()
	db, err := sqliteOpen(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	var out []string
	err = db.query("SELECT at, COALESCE(week, -1), COALESCE(short, -1) FROM samples WHERE account = ? ORDER BY at", func(r sqliteRow) {
		out = append(out, fmt.Sprint([]float64{now.Sub(time.Unix(r.int(0), 0)).Hours(), r.float(1), r.float(2)}))
	}, id)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(out, " ")
}

func TestHistoryPaths(t *testing.T) {
	for in, want := range map[string][2]string{
		"/d/history.json":  {"/d/history.db", "/d/history.json"},
		"/d/history.db":    {"/d/history.db", "/d/history.json"},
		"/d/quota.sqlite":  {"/d/quota.sqlite", "/d/quota.json"},
		"/d.x/history":     {"/d.x/history.db", "/d.x/history"},
		"/d/history.1.txt": {"/d/history.1.db", "/d/history.1.txt"},
	} {
		if db, js := historyPaths(in); db != want[0] || js != want[1] {
			t.Errorf("%s: %s and %s, want %v", in, db, js, want)
		}
	}
}

func TestHistoryFile(t *testing.T) {
	now := at("Dec 19 20:00")
	restart := func(h map[string][]sample) {
		closeHistoryDB()
		st.Lock()
		st.history, st.historyNew, st.historyPath, st.historyErr = h, nil, "", ""
		st.Unlock()
	}
	t.Cleanup(func() { restart(nil) })
	read := func(ago time.Duration, week, short float64) sample {
		return sample{at: now.Add(-ago), week: week, short: short}
	}
	acct := func(id string, week float64) account {
		return account{id: id, provider: "claude", week: window{known: true, used: week, resetAt: now.Add(30 * 24 * time.Hour), length: weekLength}}
	}
	record := func(when time.Time, as ...account) {
		st.Lock()
		recordHistory(historySnap(when, as...))
		st.Unlock()
		saveHistory()
	}
	history := func(id string) (string, string) {
		st.Lock()
		defer st.Unlock()
		return fmt.Sprint(historyOf(id)), st.historyErr
	}
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}

	// The first start on the database copies the whole old file and leaves it
	// alone. Memory gets the last 7 days. A second start adds nothing.
	js := filepath.Join(t.TempDir(), "history.json")
	raw := fmt.Sprintf(`{"accounts":{"a":[[%d,1,1],[%d,40,null],[%d,41.5,12]]}}`,
		now.Add(-720*time.Hour).Unix(), now.Add(-2*time.Hour).Unix(), now.Add(-time.Hour).Unix())
	if err := os.WriteFile(js, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	db := strings.TrimSuffix(js, ".json") + ".db"
	for start := 1; start <= 2; start++ {
		restart(nil)
		openHistory(js, now)
		if got, want := storedRows(t, db, "a", now), "[720 1 1] [2 40 -1] [1 41.5 12]"; got != want {
			t.Errorf("start %d stored:\n got %s\nwant %s", start, got, want)
		}
		want := fmt.Sprint([][]any{{now.Add(-2 * time.Hour).Unix(), 40.0, nil}, {now.Add(-time.Hour).Unix(), 41.5, 12.0}})
		if got, err := history("a"); got != want || err != "" {
			t.Errorf("start %d loaded:\n got %s %q\nwant %s", start, got, err, want)
		}
	}
	if after, _ := os.ReadFile(js); string(after) != raw {
		t.Error("the old history file changed")
	}
	if info, err := os.Stat(db); err != nil || os.PathSeparator == '/' && info.Mode().Perm() != 0o600 {
		t.Errorf("database file: %v %v", info, err)
	}

	// Two weeks on, the old samples have left memory and the account has left
	// the core. The database still has both.
	later := now.Add(14 * 24 * time.Hour)
	record(now, acct("a", 50))
	record(later, acct("b", 3))
	if got, _ := history("a"); got != "[]" {
		t.Errorf("a removed account is still in memory: %s", got)
	}
	if got, want := storedRows(t, db, "a", now), "[720 1 1] [2 40 -1] [1 41.5 12] [0 50 -1]"; got != want {
		t.Errorf("stored after two weeks:\n got %s\nwant %s", got, want)
	}
	if got := storedRows(t, db, "b", later); got != "[0 3 -1]" {
		t.Errorf("stored for b: %s", got)
	}

	// A reload that names another file: memory is newer, so the file adds
	// only what came before memory's first step.
	other := filepath.Join(t.TempDir(), "other.db")
	restart(nil)
	openHistory(other, now)
	record(now.Add(-2*time.Hour), acct("a", 40))
	record(now.Add(-21*time.Minute), acct("a", 49))
	restart(map[string][]sample{"a": {read(25*time.Minute, 51, 4)}})
	openHistory(other, now)
	st.Lock()
	a := historyOf("a")
	st.Unlock()
	if len(a) != 2 || a[0][1] != 40.0 || a[1][1] != 51.0 {
		t.Errorf("merged history: %v", a)
	}

	// An old file that isn't history shows on the status page, and history
	// carries on.
	bad := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(bad, []byte("not json"), 0o600)
	restart(map[string][]sample{"a": {read(time.Hour, 1, 1)}})
	openHistory(bad, now)
	if got, err := history("a"); !strings.Contains(err, "bad.json") || got == "[]" {
		t.Errorf("unreadable file: %q, %s", err, got)
	}

	// Samples wait in memory while the database can't be opened, and the next
	// write after that is fixed stores them all.
	block := filepath.Join(t.TempDir(), "folder")
	os.WriteFile(block, nil, 0o600)
	late := filepath.Join(block, "history.db")
	restart(nil)
	openHistory(late, now)
	record(now.Add(-time.Hour), acct("a", 5))
	if s := report(now); s.HistoryError == "" {
		t.Error("a database that can't be opened should show on the status page")
	}
	os.Remove(block)
	record(now, acct("a", 6))
	if got := storedRows(t, late, "a", now); got != "[1 5 -1] [0 6 -1]" {
		t.Errorf("stored after the folder was fixed: %s", got)
	}
	if s := report(now); s.HistoryError != "" {
		t.Errorf("the error stays: %q", s.HistoryError)
	}

	// The same when a write fails.
	exec := func(sql string) {
		t.Helper()
		if err := st.historyDB.exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	exec("ALTER TABLE samples RENAME TO gone")
	record(now.Add(time.Hour), acct("a", 7))
	if s := report(now); s.HistoryError == "" {
		t.Error("a failed write should show on the status page")
	}
	exec("ALTER TABLE gone RENAME TO samples")
	record(now.Add(2*time.Hour), acct("a", 8))
	if got := storedRows(t, late, "a", now); got != "[1 5 -1] [0 6 -1] [-1 7 -1] [-2 8 -1]" {
		t.Errorf("stored after the write worked again: %s", got)
	}

	// Without a home folder the default path can't resolve.
	restart(nil)
	openHistory("", now)
	if s := report(now); !strings.Contains(s.HistoryError, "home folder") {
		t.Errorf("no history file: %q", s.HistoryError)
	}

	// Without a SQLite library the JSON file keeps 7 days, and the status page
	// says so.
	sqliteAvailable = false
	defer func() { sqliteAvailable = true }()
	js = filepath.Join(t.TempDir(), "history.json")
	restart(map[string][]sample{"a": {read(time.Hour, 41, 1)}})
	openHistory(js, now)
	record(now, acct("a", 42))
	restart(nil)
	openHistory(js, now)
	want := fmt.Sprint([][]any{{now.Add(-time.Hour).Unix(), 41.0, 1.0}, {now.Unix(), 42.0, nil}})
	if got, err := history("a"); got != want || !strings.Contains(err, "libsqlite3") {
		t.Errorf("without SQLite:\n got %s %q\nwant %s", got, err, want)
	}
}

func TestWindowStart(t *testing.T) {
	w := window{known: true, used: 40, resetAt: at("Dec 21 16:30"), length: weekLength}
	if v := view(w, true); !v.StartsAt.Equal(at("Dec 14 16:30")) {
		t.Errorf("a running weekly window starts a week before its reset: %v", v.StartsAt)
	}
	w.length = 0
	if v := view(w, true); !v.StartsAt.IsZero() {
		t.Errorf("a window of unknown length has no start: %v", v.StartsAt)
	}
}

// The ranking API measures the weekly pace from the recorded history, for
// offered and disabled accounts alike.
func TestReportPaceUsesHistory(t *testing.T) {
	now := at("Dec 19 20:00")
	a := account{id: "a", provider: "claude", week: window{known: true, used: 46, resetAt: now.Add(72 * time.Hour), length: weekLength}}
	b := a
	b.id, b.disabled = "b", true
	st.Lock()
	snap, history := st.snap, st.history
	st.snap = historySnap(now, a, b)
	st.snap.order = []string{"a", "b"}
	flat := []sample{{at: now.Add(-24 * time.Hour), week: 46, short: -1}, {at: now, week: 46, short: -1}}
	st.history = map[string][]sample{"a": flat, "b": flat}
	st.Unlock()
	defer func() {
		st.Lock()
		st.snap, st.history = snap, history
		st.Unlock()
	}()
	check := func(when string, s status) {
		p := s.Providers[0]
		for id, w := range map[string]*windowView{"a": p.Places[0].Week, "b": p.NotOffered[0].Week} {
			if w.Pace == nil || *w.Pace != 0 || *w.Unused != 54 {
				t.Errorf("%s, %s: pace %v, unused %v; want 0 and 54 after a day without use", when, id, deref(w.Pace), deref(w.Unused))
			}
		}
	}
	check("fresh", report(now))
	// A stale list predicts no switch, but the accounts still show what expires.
	st.Lock()
	st.snap.fetchedAt = now.Add(-24 * time.Hour)
	st.Unlock()
	old := report(now)
	if !old.Stale || old.Providers[0].Next != "" || old.Providers[0].Switch != nil {
		t.Errorf("stale list: %+v", old.Providers[0])
	}
	check("stale", old)
}

// openTestHistory opens the history database at path, with no poller that
// could write to it, and clears the plugin's state when the test ends.
func openTestHistory(t *testing.T, path string, now time.Time) {
	t.Helper()
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	t.Cleanup(func() {
		closeHistory()
		st.Lock()
		defer st.Unlock()
		st.configured, st.cfg, st.snap, st.decisions, st.decisionsNew = false, settings{}, nil, nil, nil
		st.history, st.historyNew, st.historyPath, st.historyErr, st.historyChanged = nil, nil, "", "", false
	})
	openHistory(path, now)
	st.Lock()
	defer st.Unlock()
	if st.historyDB == nil || st.historyErr != "" {
		t.Fatalf("open %s: %q", path, st.historyErr)
	}
}

func execHistory(t *testing.T, sql string) {
	t.Helper()
	if err := st.historyDB.exec(sql); err != nil {
		t.Fatal(err)
	}
}

// expiredWeeks is the report's list as "<reset> <used>/<unused> read <read>",
// with times in hours from now.
func expiredWeeks(t *testing.T, now, reportAt time.Time) string {
	t.Helper()
	e := report(reportAt).Expired
	if e == nil {
		return "left out"
	}
	return showWeeks(now, e.Weeks)
}

func showWeeks(now time.Time, weeks []expiredWeek) string {
	var out []string
	for _, w := range weeks {
		s := fmt.Sprintf("%g %g/%g read %g", w.ResetAt.Sub(now).Hours(), w.UsedPercent, w.UnusedPercent, w.ReadAt.Sub(now).Hours())
		if w.Stale {
			s += " stale"
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

func TestExpired(t *testing.T) {
	now := at("Dec 19 20:00")
	hour := func(h float64) time.Time { return now.Add(time.Duration(h * float64(time.Hour))) }
	const none = -1e6
	// When a reading was taken, the weekly use, and the weekly reset, with
	// times in hours from now. A week is 168 hours.
	type reading struct{ at, used, reset float64 }
	for _, c := range []struct {
		name     string
		readings []reading
		want     string
	}{
		{"a week that ended with 32% unused", []reading{{-100, 10, -20}, {-20.5, 68, -20}, {-10, 2, 148}}, "-20 68/32 read -20.5"},
		{"reset times that drift", []reading{{-100, 10, -20.1}, {-60, 30, -19.95}, {-30, 50, -20.05}, {-20.5, 68, -20}, {-19.5, 1, 148.05}, {-10, 2, 148}}, "-20 68/32 read -20.5"},
		{"a new week read just before a reset that drifted late", []reading{{-21, 68, -20}, {-20.05, 1, 147.9}}, "-20 68/32 read -21"},
		{"cut short by a banked reset", []reading{{-100, 90, -20}, {-60, 1, 108}, {-10, 30, 108}}, ""},
		{"cut short while the core was off", []reading{{-100, 90, -20}, {-10, 1, 108}}, ""},
		{"refilled early, with no window running after", []reading{{-100, 90, -20}, {-60, 0, none}, {-10, 1, 158}}, ""},
		{"a Claude refill keeps the week's dates", []reading{{-100, 95, -20}, {-60, 0, -20}, {-21, 40, -20}}, "-20 40/60 read -21"},
		{"one wrong reset time in between", []reading{{-100, 50, -20}, {-60, 50, -40}, {-59, 50, -20}, {-21, 68, -20}}, "-20 68/32 read -21"},
		{"a stale last reading", []reading{{-26.5, 40, -20}, {-10, 2, 148}}, "-20 40/60 read -26.5 stale"},
		{"a last reading 6 hours before the reset", []reading{{-26, 40, -20}}, "-20 40/60 read -26"},
		{"rows without reset times", []reading{{-300, 50, none}, {-200, 70, none}, {-190, 0, none}}, ""},
		{"rows from before 0.10.0, then a week", []reading{{-30, 60, none}, {-25, 64, -20}, {-21, 68, -20}}, "-20 68/32 read -21"},
		{"a last reading that lacks the reset time", []reading{{-30, 60, -20}, {-21, 75, none}}, "-20 75/25 read -21"},
		{"no use reading", []reading{{-21, -1, -20}}, ""},
		{"a week still running", []reading{{-1, 50, 5}}, ""},
		{"newest first", []reading{{-190, 80, -188}, {-21, 100, -20}, {-10, 2, 148}}, "-20 100/0 read -21; -188 80/20 read -190"},
		{"8 weeks", []reading{{-1346, 10, -1345}, {-1177, 20, -1176}}, "-1176 20/80 read -1177"},
	} {
		t.Run(c.name, func(t *testing.T) {
			openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
			setSnapshot(now, account{id: "a", provider: "claude", label: "a@example.com"})
			var rows []storedSample
			var since time.Time
			for _, r := range c.readings {
				s := storedSample{account: "a", sample: sample{at: hour(r.at), week: r.used, short: -1}}
				if r.reset != none {
					s.weekResetAt = hour(r.reset)
					if since.IsZero() {
						since = s.at
					}
				}
				rows = append(rows, s)
			}
			if err := insertSamples(st.historyDB, "REPLACE", rows); err != nil {
				t.Fatal(err)
			}
			readExpired(now)
			if got := expiredWeeks(t, now, now); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
			if got := report(now).Expired.Since; !got.Equal(since) {
				t.Errorf("since %v, want %v", got, since)
			}
			// The history route finds the same weeks, a month at a time.
			end, month := now.Unix()+1, int64(28*24*3600)
			weeks := append(past(t, now, end-month, end).Weeks, past(t, now, end-2*month, end-month).Weeks...)
			if got := showWeeks(now, weeks); got != c.want {
				t.Errorf("history: got %q, want %q", got, c.want)
			}
		})
	}
}

// TestExpiredReads follows one week through the poller's steps: when the list
// is read, what a restart and a failed write do to it, and its JSON.
func TestExpiredReads(t *testing.T) {
	now := at("Dec 19 20:00")
	reset := now.Add(2 * time.Hour)
	path := filepath.Join(t.TempDir(), "history.db")
	openTestHistory(t, path, now)
	poll := func(ago time.Duration, used float64, read time.Duration) time.Time {
		when := now.Add(ago)
		setSnapshot(when, account{id: "a", provider: "claude", label: "a@example.com",
			week: window{known: true, used: used, resetAt: reset, length: weekLength, observedAt: now.Add(read)}})
		st.Lock()
		if recordHistory(st.snap) {
			st.historyChanged = true
		}
		st.Unlock()
		saveAll(when)
		return when
	}
	check := func(what string, when time.Time, want string) {
		t.Helper()
		if got := expiredWeeks(t, now, when); got != want {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
	}

	check("before the first read", now, "left out")
	when := poll(0, 60, 0)
	check("a running week", when, "")

	// The write of the last reading fails. The list waits for it rather than
	// give the week the use from an earlier reading.
	execHistory(t, "CREATE TRIGGER full BEFORE INSERT ON samples BEGIN SELECT RAISE(ABORT, 'disk full'); END")
	poll(90*time.Minute, 68, 90*time.Minute)
	when = poll(3*time.Hour, 68, 90*time.Minute)
	check("the last reading isn't stored", when, "")
	if report(when).HistoryError == "" {
		t.Error("a failed write should show on the status page")
	}
	execHistory(t, "DROP TRIGGER full")
	when = poll(200*time.Minute, 68, 90*time.Minute)
	check("the last reading is stored", when, "2 68/32 read 1.5")

	// Until another week ends, nothing reads the table again.
	execHistory(t, "ALTER TABLE samples RENAME TO gone")
	readExpired(when.Add(time.Hour))
	check("cached", when, "2 68/32 read 1.5")
	if e := report(when).HistoryError; e != "" {
		t.Errorf("the cached list read the database: %s", e)
	}
	execHistory(t, "ALTER TABLE gone RENAME TO samples")

	raw, err := json.Marshal(report(when).Expired)
	if err != nil {
		t.Fatal(err)
	}
	stamp := func(at time.Time) string { return time.Unix(at.Unix(), 0).Format(time.RFC3339) }
	want := fmt.Sprintf(`{"since":%q,"weeks":[{"account":"a","label":"a@example.com","provider":"claude","reset_at":%q,"used_percent":68,"unused_percent":32,"read_at":%q,"stale":false}]}`,
		stamp(now), stamp(reset), stamp(now.Add(90*time.Minute)))
	if string(raw) != want {
		t.Errorf("JSON:\n got %s\nwant %s", raw, want)
	}

	// A restart reads the list again. An account the core no longer lists
	// keeps its weeks, under its ID.
	closeHistory()
	check("closed, but still asked", when, "2 68/32 read 1.5")
	openHistory(path, when)
	check("after a restart, before the first read", when, "left out")
	setSnapshot(when, account{id: "b", provider: "claude"})
	saveAll(when)
	check("after a restart", when, "2 68/32 read 1.5")
	if w := report(when).Expired.Weeks[0]; w.Label != "a" || w.Provider != "" {
		t.Errorf("a removed account: %+v", w)
	}

	// In the next week the provider last answered 20 hours before the reset,
	// and the plugin went on recording that reading.
	reset = reset.Add(weekLength)
	poll(4*time.Hour, 5, 4*time.Hour)
	poll(150*time.Hour, 40, 150*time.Hour)
	poll(169*time.Hour, 40, 150*time.Hour)
	when = poll(171*time.Hour, 40, 150*time.Hour)
	check("an old reading recorded again", when, "170 40/60 read 150 stale; 2 68/32 read 1.5")
}

// TestHistoryUpgrade opens a database that 0.10.0 made.
func TestHistoryUpgrade(t *testing.T) {
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	now := at("Dec 19 20:00")
	path := filepath.Join(t.TempDir(), "history.db")
	db, err := sqliteStore(path, `
CREATE TABLE IF NOT EXISTS samples (
	account TEXT NOT NULL, -- the core's ID for the account
	at INTEGER NOT NULL, -- unix seconds
	week REAL,
	week_resets_at INTEGER, -- unix seconds; null when no window is running
	short REAL, -- the 5-hour window
	short_resets_at INTEGER,
	PRIMARY KEY (account, at)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS samples_at ON samples (at);`, func(db *sqliteDB) error {
		return db.exec(fmt.Sprintf("INSERT INTO samples VALUES ('a', %d, 40, NULL, 1, NULL), ('a', %d, 68, %d, 12, NULL)",
			now.Add(-30*time.Hour).Unix(), now.Add(-21*time.Hour).Unix(), now.Add(-20*time.Hour).Unix()))
	})
	if err != nil {
		t.Fatal(err)
	}
	db.close()
	for start := 1; start <= 2; start++ {
		openTestHistory(t, path, now)
		if got, want := storedRows(t, path, "a", now), "[30 40 1] [21 68 12]"; got != want {
			t.Errorf("start %d: got %s, want %s", start, got, want)
		}
		setSnapshot(now, account{id: "a", provider: "claude"})
		saveAll(now)
		if got := expiredWeeks(t, now, now); got != "-20 68/32 read -21" {
			t.Errorf("start %d: expired %q", start, got)
		}
		// The two samples are 9 hours apart, so there is a gap between them.
		if v := past(t, now, now.Add(-48*time.Hour).Unix(), now.Unix()); len(v.Accounts) != 1 || len(v.Accounts[0].Samples) != 3 || showWeeks(now, v.Weeks) != "-20 68/32 read -21" {
			t.Errorf("start %d: history %+v", start, v)
		}
		if err := insertDecisions(st.historyDB, []storedDecision{{at: now, week: -1}}); err != nil {
			t.Errorf("start %d: %v", start, err)
		}
		closeHistory()
	}
}

// storedDecisions is what the decisions table holds, oldest first, with "-"
// for null and the reset in hours from now.
func storedDecisions(t *testing.T, path string, now time.Time) []string {
	t.Helper()
	db, err := sqliteOpen(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	var out []string
	err = db.query("SELECT provider, COALESCE(picked, '-'), COALESCE(core_pick, '-'), COALESCE(week, '-'), COALESCE((week_resets_at - ?) / 3600, '-'), candidates, priorities, COALESCE(strategy, '-'), at FROM decisions ORDER BY rowid", func(r sqliteRow) {
		var f []string
		for i := range 8 {
			f = append(f, r.text(i))
		}
		if r.int(8) != now.Unix() {
			t.Errorf("decision at %d, want %d", r.int(8), now.Unix())
		}
		out = append(out, strings.Join(f, " "))
	}, now.Unix())
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDecisionsAreStored(t *testing.T) {
	now := at("Dec 19 20:00")
	path := filepath.Join(t.TempDir(), "history.db")
	openTestHistory(t, path, now)
	week := func(used, in float64) window {
		return window{known: true, used: used, resetAt: now.Add(time.Duration(in) * time.Hour), length: weekLength}
	}
	setSnapshot(now,
		account{id: "a", provider: "claude", week: week(40, 20), short: window{known: true, used: 60, resetAt: now.Add(2 * time.Hour), length: shortLength}},
		account{id: "b", provider: "claude", week: week(50, 90)},
		account{id: "x", provider: "codex", week: week(10, 60)},
	)
	strategy := func(s string) {
		st.Lock()
		st.snap.routing = routingConfig{read: s != "", strategy: s}
		st.Unlock()
	}
	ask := func(cands ...candidate) {
		t.Helper()
		body, err := json.Marshal(map[string]any{"Candidates": cands})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := advise(body, now); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c := candidate{"a", "claude", 10}, candidate{"b", "claude", 20}, candidate{"c", "claude", 20}
	x, n := candidate{"x", "codex", 20}, candidate{"n", "claude", 0}

	st.Lock()
	st.cfg.rules, st.cfg.refresh = defaults, time.Minute
	st.Unlock()
	ask(a, b) // before the plugin has a config
	st.Lock()
	st.configured = true
	st.Unlock()
	strategy("fill-first")
	ask(a, b, c)
	ask(c, n)
	ask(b, x)
	strategy("round-robin")
	ask(a, b, c)
	strategy("") // the core's config couldn't be read
	ask(a, b)
	saveDecisions()
	want := []string{
		`claude - - - - ["a","b"] [10,20] -`,
		`claude a b 40.0 20 ["a","b","c"] [10,20,20] fill-first`,
		`claude - c - - ["c","n"] [20,0] fill-first`,
		`codex x - 10.0 60 ["b","x"] [20,20] fill-first`,
		`claude a - 40.0 20 ["a","b","c"] [10,20,20] round-robin`,
		`claude a - 40.0 20 ["a","b"] [10,20] -`,
	}
	if got := storedDecisions(t, path, now); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("stored:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// The page finds a decision's account by its ID, and marks when the
	// 5-hour window reaches its limit: 60% in 3 hours is 90% after 4.5.
	s := report(now)
	if s.Decisions[0].Chosen != "a" {
		t.Errorf("the last decision names %q", s.Decisions[0].Chosen)
	}
	if w := s.Providers[0].Places[0].FiveHour; !w.GateAt.Equal(now.Add(90 * time.Minute)) {
		t.Errorf("5-hour gate at %v", w.GateAt)
	}
}

// An account that leaves the core's list for a while gets its charts back.
func TestHistoryComesBack(t *testing.T) {
	now := at("Dec 19 20:00")
	openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
	acct := func(id string, week float64) account {
		return account{id: id, provider: "claude", week: window{known: true, used: week, resetAt: now.Add(48 * time.Hour), length: weekLength}}
	}
	poll := func(ago time.Duration, as ...account) {
		setSnapshot(now.Add(-ago), as...)
		st.Lock()
		st.historyChanged = recordHistory(st.snap) || st.historyChanged
		st.Unlock()
		saveAll(now.Add(-ago))
	}
	samples := func(id string) string {
		st.Lock()
		defer st.Unlock()
		var out []string
		for _, s := range st.history[id] {
			out = append(out, fmt.Sprintf("%v=%v", now.Sub(s.at), s.week))
		}
		return strings.Join(out, " ")
	}
	poll(200*time.Hour, acct("a", 1), acct("b", 1)) // too old for the charts
	poll(50*time.Minute, acct("a", 10), acct("b", 1))
	poll(40*time.Minute, acct("a", 11), acct("b", 1))
	poll(30*time.Minute, acct("b", 1))
	if got := samples("a"); got != "" {
		t.Errorf("a left the list, but is in memory: %s", got)
	}

	// The database fails when a is back. The next save tries again.
	execHistory(t, "ALTER TABLE samples RENAME TO gone")
	poll(20*time.Minute, acct("a", 12), acct("b", 1), acct("new", 5))
	if got := samples("a"); got != "20m0s=12" || report(now).HistoryError == "" {
		t.Errorf("while the database fails: %s, error %q", got, report(now).HistoryError)
	}
	execHistory(t, "ALTER TABLE gone RENAME TO samples")
	poll(10*time.Minute, acct("a", 13), acct("b", 1), acct("new", 6))
	for id, want := range map[string]string{
		"a":   "50m0s=10 40m0s=11 20m0s=12 10m0s=13",
		"b":   "50m0s=1 40m0s=1 30m0s=1 20m0s=1 10m0s=1",
		"new": "20m0s=5 10m0s=6",
	} {
		if got := samples(id); got != want {
			t.Errorf("%s has %s, want %s", id, got, want)
		}
	}
	if e := report(now).HistoryError; e != "" || len(st.historyMissing) != 0 {
		t.Errorf("error %q, still missing %v", e, st.historyMissing)
	}
}

// After a start the page still has the last 40 new sessions, and it knows how
// far back the history goes.
func TestHistoryKeepsDecisions(t *testing.T) {
	now := at("Dec 19 20:00")
	path := filepath.Join(t.TempDir(), "history.db")
	openTestHistory(t, path, now)
	if s := report(now); len(s.Decisions) != 0 || s.HistorySince != 0 {
		t.Errorf("a new database: %d decisions, since %d", len(s.Decisions), s.HistorySince)
	}
	ago := func(min int) time.Time { return now.Add(-time.Duration(min) * time.Minute) }
	stored := func(min int, picked string) storedDecision {
		return storedDecision{at: ago(min), cands: cands("a", "left"), picked: picked, week: -1}
	}
	var rows []storedDecision
	for min := 60; min > 3; min-- {
		rows = append(rows, stored(min, "a"))
	}
	if err := insertDecisions(st.historyDB, append(rows, stored(3, "left"), stored(2, ""), stored(1, "a"))); err != nil {
		t.Fatal(err)
	}
	restart := func(path string, kept []decision) {
		closeHistory()
		st.Lock()
		st.decisions = kept
		st.Unlock()
		openHistory(path, now)
	}
	restart(path, nil)
	if s := report(now); len(s.Decisions) != maxDecisions || s.Decisions[0].Chosen != "a" || s.Decisions[0].Label != "" {
		t.Errorf("before the first account list: %+v", s.Decisions)
	}
	setSnapshot(now, account{id: "a", provider: "claude", label: "a@example.com", week: window{known: true, used: 10, resetAt: now.Add(time.Hour)}})
	raw, err := json.Marshal(report(now).Decisions[:3])
	if err != nil {
		t.Fatal(err)
	}
	stamp := func(min int) string { return time.Unix(ago(min).Unix(), 0).Format(time.RFC3339) }
	want := fmt.Sprintf(`[{"at":%q,"providers":"claude","candidates":["a","left"],"chosen":"a","label":"a@example.com","reason":""},`+
		`{"at":%q,"providers":"claude","candidates":["a","left"],"reason":""},`+
		`{"at":%q,"providers":"claude","candidates":["a","left"],"chosen":"left","reason":""}]`, stamp(1), stamp(2), stamp(3))
	if string(raw) != want {
		t.Errorf("decisions from the database:\n got %s\nwant %s", raw, want)
	}

	// The next one goes on top, with its reason. When the core takes this
	// version back after a stop, the ones in memory don't come in twice.
	st.Lock()
	st.configured, st.cfg.rules, st.cfg.refresh = true, defaults, time.Hour
	st.Unlock()
	list := func() string {
		var out []string
		for _, d := range report(now).Decisions {
			out = append(out, fmt.Sprintf("%v %s %s", now.Sub(d.At), d.Chosen, d.Reason))
		}
		return strings.Join(out, "\n")
	}
	for _, when := range []time.Time{ago(1).Add(10 * time.Second), now.Add(-500 * time.Millisecond)} {
		if _, err := advise([]byte(`{"Candidates": [{"ID": "a", "Provider": "claude"}]}`), when); err != nil {
			t.Fatal(err)
		}
	}
	before := list()
	if n := strings.Count(before, "\n") + 1; n != maxDecisions || !strings.HasPrefix(before, "500ms a Ordered by weekly reset\n50s a Ordered") {
		t.Errorf("%d decisions after two more:\n%s", n, before)
	}
	st.Lock()
	kept := st.decisions
	st.Unlock()
	restart(path, kept)
	if after := list(); after != before {
		t.Errorf("after a stop and a start:\n%s\nwant:\n%s", after, before)
	}
	restart(path, kept[:2])
	if after := list(); after != before {
		t.Errorf("two in memory, the others from the database:\n%s\nwant:\n%s", after, before)
	}

	// The first reading is known from the first save on, and after a start.
	saveRead := func(when time.Time) {
		setSnapshot(when, account{id: "a", provider: "claude", week: window{known: true, used: 10}})
		st.Lock()
		recordHistory(st.snap)
		st.Unlock()
		saveHistory()
	}
	saveRead(now)
	saveRead(now.Add(time.Hour))
	if s := report(now); s.HistorySince != now.Unix() {
		t.Errorf("since %d after the first save, want %d", s.HistorySince, now.Unix())
	}
	restart(path, nil)
	if raw, _ := json.Marshal(report(now)); !strings.Contains(string(raw), fmt.Sprintf(`"history_since":%d,`, now.Unix())) {
		t.Errorf("since after a start: %s", raw)
	}
}

// A database that is locked or failing changes neither a pick nor how long it
// takes.
func TestDatabaseNeverHoldsUpAPick(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "history.db")
	openTestHistory(t, path, now)
	week := func(in time.Duration) window { return window{known: true, used: 10, resetAt: now.Add(in)} }
	setSnapshot(now, account{id: "a", provider: "claude", week: week(96 * time.Hour)}, account{id: "b", provider: "claude", week: week(30 * time.Hour)})
	st.Lock()
	st.configured, st.cfg.rules, st.cfg.refresh = true, defaults, time.Hour
	st.Unlock()
	picks := func(what string, n int) {
		t.Helper()
		var slowest time.Duration
		for range n {
			start := time.Now()
			id, handled := pick(t, "a", "b")
			slowest = max(slowest, time.Since(start))
			if id != "b" || !handled {
				t.Fatalf("%s: pick = %q, %v; want b", what, id, handled)
			}
		}
		if slowest > 500*time.Millisecond {
			t.Errorf("%s: a pick took %v", what, slowest)
		}
	}
	count := func() (n int64) {
		t.Helper()
		if err := st.historyDB.query("SELECT COUNT(*) FROM decisions", func(r sqliteRow) { n = r.int(0) }); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Another program holds the write lock, so the save waits for it.
	other, err := sqliteOpen(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer other.close()
	if err := other.exec("BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	picks("before the save", 1)
	saved := make(chan struct{})
	go func() { saveAll(time.Now()); close(saved) }()
	for historyFiles.TryLock() {
		historyFiles.Unlock()
		time.Sleep(time.Millisecond)
	}
	picks("during a slow save", 50)
	report(time.Now())
	select {
	case <-saved:
		t.Error("the save should still be waiting for the lock")
	default:
	}
	if err := other.exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	<-saved
	saveAll(time.Now())
	if n := count(); n != 51 {
		t.Errorf("%d decisions stored, want 51", n)
	}

	// Every write fails. The decisions wait up to the limit, and the rest go.
	execHistory(t, "ALTER TABLE decisions RENAME TO gone")
	picks("while writes fail", maxWaitingDecisions-5)
	saveAll(time.Now())
	if e := report(time.Now()).HistoryError; e == "" {
		t.Error("a failed write should show on the status page")
	}
	picks("while writes fail", 20)
	execHistory(t, "ALTER TABLE gone RENAME TO decisions")
	saveAll(time.Now())
	if n := count(); n != 51+maxWaitingDecisions {
		t.Errorf("%d decisions stored, want %d", n, 51+maxWaitingDecisions)
	}
	if e := report(time.Now()).HistoryError; e != "" {
		t.Errorf("the error stays: %s", e)
	}
}

// A disk that never answers doesn't stop the quota reads. Without them the
// quota would go stale, and the core would choose every account.
func TestStuckDiskKeepsPolling(t *testing.T) {
	var reads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v8/management/credentials" {
			reads.Add(1)
			fmt.Fprint(w, `{"files": [{"id": "a", "provider": "claude"}]}`)
			return
		}
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	historyFiles.Lock()
	startPoller(settings{url: srv.URL, key: "k", refresh: 5 * time.Millisecond})
	for end := time.Now().Add(5 * time.Second); reads.Load() < 10 && time.Now().Before(end); {
		time.Sleep(5 * time.Millisecond)
	}
	historyFiles.Unlock()
	stopPoller()
	st.Lock()
	st.snap = nil
	st.Unlock()
	if n := reads.Load(); n < 10 {
		t.Errorf("%d quota reads while the disk was stuck, want at least 10", n)
	}
}
