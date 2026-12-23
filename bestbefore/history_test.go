package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
