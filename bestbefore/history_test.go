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
	st.history = nil
	if !recordHistory(historySnap(t0, a(10, 5), account{id: "n", provider: "xai"})) {
		t.Error("a first sample should be written to the history file")
	}
	if recordHistory(historySnap(t0.Add(time.Minute), a(11, 6))) {
		t.Error("a read in the same step only replaces the last sample, so the file can wait")
	}
	recordHistory(historySnap(t0.Add(15*time.Minute), a(12, 7)))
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

func TestHistoryFile(t *testing.T) {
	now := at("Dec 19 20:00")
	path := filepath.Join(t.TempDir(), "bestbefore", "history.json")
	reset := func(h map[string][]sample) {
		st.Lock()
		st.history, st.historyOpen, st.historyPath, st.historyErr = h, false, "", ""
		st.Unlock()
	}
	t.Cleanup(func() { reset(nil) })
	read := func(ago time.Duration, week, short float64) sample {
		return sample{at: now.Add(-ago), week: week, short: short}
	}

	// A restart: the file is written, memory is lost, and the file comes back
	// without what is now older than 7 days.
	reset(map[string][]sample{"a": {read(8*24*time.Hour, 1, 1), read(2*time.Hour, 40, -1), read(time.Hour, 41.5, 12)}})
	openHistory(path, now)
	saveHistory()
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("history file: %v %v", info, err)
	}
	reset(nil)
	openHistory(path, now)
	st.Lock()
	got, err := fmt.Sprint(historyOf("a")), st.historyErr
	st.Unlock()
	if want := fmt.Sprint([][]any{{now.Add(-2 * time.Hour).Unix(), 40.0, nil}, {now.Add(-time.Hour).Unix(), 41.5, 12.0}}); got != want || err != "" {
		t.Errorf("loaded history:\n got %s %q\nwant %s", got, err, want)
	}

	// A reload that names another file: memory is newer, so the file adds
	// only what came before memory's first step.
	other := filepath.Join(t.TempDir(), "other.json")
	reset(map[string][]sample{"a": {read(2*time.Hour, 40, 1), read(time.Hour, 50, 2), read(21*time.Minute, 49, 3)}, "b": {read(time.Hour, 7, 7)}})
	openHistory(other, now)
	saveHistory()
	reset(map[string][]sample{"a": {read(25*time.Minute, 51, 4)}})
	openHistory(other, now)
	st.Lock()
	a, b := historyOf("a"), historyOf("b")
	st.Unlock()
	if len(a) != 3 || a[1][1] != 50.0 || a[2][1] != 51.0 || len(b) != 1 {
		t.Errorf("merged history: a %v, b %v", a, b)
	}

	// A file that isn't history and a path that can't be written show on the
	// status page, and history carries on in memory.
	bad := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(bad, []byte("not json"), 0o600)
	reset(map[string][]sample{"a": {read(time.Hour, 1, 1)}})
	openHistory(bad, now)
	st.Lock()
	err, n := st.historyErr, len(st.history["a"])
	st.Unlock()
	if !strings.Contains(err, "bad.json") || n != 1 {
		t.Errorf("unreadable file: %q, %d samples", err, n)
	}
	dir := t.TempDir()
	reset(map[string][]sample{"a": {read(time.Hour, 1, 1)}})
	openHistory(dir, now)
	saveHistory()
	if s := report(now); !strings.Contains(s.HistoryError, "rename") {
		t.Errorf("a history_file that is a folder should report the failed write: %q", s.HistoryError)
	}
	if _, err := os.Stat(dir + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("a failed write leaves its temporary file: %v", err)
	}

	// Without a home folder the default path can't resolve.
	reset(nil)
	openHistory("", now)
	if s := report(now); !strings.Contains(s.HistoryError, "home folder") {
		t.Errorf("no history file: %q", s.HistoryError)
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
