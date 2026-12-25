package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// flatWeek has the readings of a week that ended: 20% used all the time, and
// more by some points in the last 3 hours.
func flatWeek(account string, reset time.Time, more float64) (rows []storedSample) {
	for at := reset.Add(-weekLength); at.Before(reset); at = at.Add(30 * time.Minute) {
		use := 20.0
		if reset.Sub(at) <= 3*time.Hour {
			use += more
		}
		rows = append(rows, storedSample{account: account, sample: sample{at: at, week: use, short: -1}, weekResetAt: reset, weekReadAt: at})
	}
	return rows
}

// spreadOver is the range of an account at 20% that resets after left, given
// what each of the ended weeks used in its last hours.
func spreadOver(t *testing.T, now time.Time, left time.Duration, more ...float64) string {
	t.Helper()
	var rows []storedSample
	for i, m := range more {
		rows = append(rows, flatWeek(fmt.Sprintf("old%02d", i), now.Add(-time.Duration(i+1)*time.Hour), m)...)
	}
	store(t, rows...)
	st.Lock()
	st.expiredDue = time.Time{}
	a := account{id: "a", provider: "claude", label: "a", week: window{known: true, used: 20, resetAt: now.Add(left), length: weekLength}}
	b := a
	b.id, b.disabled = "b", true
	st.snap = &snapshot{fetchedAt: now, accounts: map[string]account{"a": a, "b": b}, order: []string{"a", "b"}}
	var flat []sample
	for ago := 24; ago >= 0; ago-- {
		flat = append(flat, sample{at: now.Add(-time.Duration(ago) * time.Hour), week: 20, short: -1})
	}
	st.history = map[string][]sample{"a": flat, "b": flat}
	st.Unlock()
	readExpired(now)
	p := report(now).Providers[0]
	show := func(w *windowView) string {
		if w.UnusedLow == nil || w.UnusedHigh == nil {
			return fmt.Sprint(*w.Unused)
		}
		return fmt.Sprintf("%g (%g to %g)", *w.Unused, *w.UnusedLow, *w.UnusedHigh)
	}
	got := show(p.Places[0].Week)
	if off := show(p.NotOffered[0].Week); off != got {
		t.Errorf("a disabled account has %s, and one in use has %s", off, got)
	}
	return got
}

func TestSpread(t *testing.T) {
	now := at("Dec 19 20:00")
	nine := []float64{0, 10, 20, 30, 40, 50, 60, 70, 80}
	for _, c := range []struct {
		name string
		left time.Duration
		more []float64
		want string
	}{
		// 6 hours before each reset the forecast was 80% unused. It was off by 0 to 80 points.
		{"9 weeks: from the most to the least it was off", 6 * time.Hour, nine, "80 (0 to 80)"},
		{"8 weeks are too few", 6 * time.Hour, nine[:8], "80"},
		{"no ended week", 6 * time.Hour, nil, "80"},
		{"halfway between two distances", 3 * time.Hour, nine, "80 (40 to 80)"},
		{"at the last minute", time.Minute, nine, "80 (80 to 80)"},
		{"19 weeks: one is left out on each side", 6 * time.Hour, append(slices.Repeat([]float64{10}, 17), 0, 80), "80 (70 to 80)"},
		{"as wide further away", 72 * time.Hour, append(slices.Repeat([]float64{10}, 17), 0, 80), "80 (70 to 80)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
			if got := spreadOver(t, now, c.left, c.more...); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
	t.Run("only whole weeks of the last 8, each on its own", func(t *testing.T) {
		openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
		// Two weeks that may not count: one without a reading in its last 7 hours, and one that
		// ended more than 8 weeks ago. Then 8 that do, which is one too few.
		var stale []storedSample
		for _, r := range flatWeek("stale", now.Add(-time.Hour), 0) {
			if now.Add(-time.Hour).Sub(r.at) > 7*time.Hour {
				stale = append(stale, r)
			}
		}
		store(t, stale...)
		store(t, flatWeek("early", now.Add(-expiredSpan-time.Hour), 0)...)
		if got := spreadOver(t, now, 48*time.Hour, nine[:8]...); got != "80" {
			t.Errorf("got %s, want 80 without a range", got)
		}
		if n := len(st.expired.Weeks); n != 10 {
			t.Errorf("%d weeks ended, want 10", n)
		}
	})
	t.Run("an account's readings stay out of the next one's weeks", func(t *testing.T) {
		openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
		// Before each of the 9 comes an account at 0%, with readings from the same week until now.
		var rows []storedSample
		for i := range 9 {
			reset := now.Add(-20*24*time.Hour - time.Duration(i)*time.Hour)
			rows = append(rows, flatWeek(fmt.Sprintf("%d week", i), reset, 0)...)
			for at := reset.Add(-weekLength); at.Before(now); at = at.Add(30 * time.Minute) {
				rows = append(rows, storedSample{account: fmt.Sprintf("%d other", i), sample: sample{at: at, week: 0, short: -1}})
			}
		}
		store(t, rows...)
		if got := spreadOver(t, now, 6*time.Hour); got != "80 (80 to 80)" {
			t.Errorf("got %s, want 80 (80 to 80)", got)
		}
	})
	t.Run("a page read uses what the last read of the ended weeks left", func(t *testing.T) {
		openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
		want := spreadOver(t, now, 6*time.Hour, nine...)
		execHistory(t, "DELETE FROM samples")
		if w := report(now).Providers[0].Places[0].Week; want != "80 (0 to 80)" || w.UnusedLow == nil || *w.UnusedLow != 0 {
			t.Errorf("the range was %s and is gone with the rows", want)
		}
	})
}

// A range never gets wider while the week runs out, and stays between what was
// used already and nothing used up.
func TestSpreadNarrows(t *testing.T) {
	now := at("Dec 19 20:00")
	var m misses
	for i := range m { // off by the most 60 hours before the reset
		far := 40 - float64(max(i-9, 9-i))
		for k := range 12 {
			m[i] = append(m[i], far*(float64(k)-5.5)/5.5)
		}
	}
	list := m.spreads()
	if len(list) != missLast {
		t.Fatalf("%d distances, want %d", len(list), missLast)
	}
	unused, last := 35.0, -1.0
	for left := time.Duration(0); left < weekLength; left += 20 * time.Minute {
		w := windowView{UsedPercent: 50, Unused: &unused, ResetsAt: now.Add(left)}
		w.addSpread(list, now)
		low, high := *w.UnusedLow, *w.UnusedHigh
		if low < 0 || high > 50 || low > unused || high < unused || high-low < last {
			t.Fatalf("%v before the reset: %g to %g, and %g wide just after", left, low, high, last)
		}
		last = high - low
	}
	if last != 50 {
		t.Errorf("a week ahead the range is %g wide, want 50", last)
	}
}

// What the forecast said before a banked reset refilled the week isn't held
// against it, and neither is a time without readings.
func TestMisses(t *testing.T) {
	reset := at("Dec 19 20:00")
	replay := func(use func(left float64) float64) (out []string) {
		var h []sample
		for left := 168.0; left > 0; left -= .5 {
			if v := use(left); v >= 0 {
				h = append(h, sample{at: reset.Add(-time.Duration(left * float64(time.Hour))), week: v})
			}
		}
		var m misses
		m.add(windowRun{reset: reset.Unix(), used: h[len(h)-1].week}, h)
		for i, e := range m {
			for _, v := range e {
				out = append(out, fmt.Sprintf("%d:%g", (i+1)*6, v))
			}
		}
		return out
	}
	refilled := replay(func(left float64) float64 {
		if left > 10 {
			return 90
		}
		return 5
	})
	// 4 hours after the refill, 5% used so far makes 7.5% more by the reset.
	if want := []string{"6:7"}; !slices.Equal(refilled, want) {
		t.Errorf("refilled 10 hours before the reset: %v, want %v", refilled, want)
	}
	// Nothing was left to forecast in the last 2 days.
	if full := replay(func(left float64) float64 { return min(100, 100+(48-left)/2) }); len(full) != missLast-8 || !strings.HasPrefix(full[0], "54:") {
		t.Errorf("a week used up 48 hours before the reset: %v", full)
	}
	silent := replay(func(left float64) float64 {
		if left > 11 && left < 43 {
			return -1
		}
		return 50
	})
	for _, hour := range []string{"12:", "18:", "24:", "30:", "36:"} {
		if slices.ContainsFunc(silent, func(s string) bool { return strings.HasPrefix(s, hour) }) {
			t.Errorf("a forecast %s hours before the reset, without readings: %v", hour, silent)
		}
	}
	if len(silent) != missLast-5 {
		t.Errorf("%d forecasts, want %d: %v", len(silent), missLast-5, silent)
	}
}

// The range is only shown. The order, the next account, the predicted switch,
// the core's answer and the automatic use of a banked reset are the same with
// the widest one as without.
func TestSpreadChangesNoChoice(t *testing.T) {
	register(t, testConfig+"\nauto_use_resets: true")
	now := time.Now()
	openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
	week := func(id string, used float64, left time.Duration) account {
		return account{id: id, provider: "claude", label: id, authIndex: id,
			week:  window{known: true, used: used, resetAt: now.Add(left), length: weekLength, observedAt: now},
			short: window{known: true, used: 40, resetAt: now.Add(2 * time.Hour), length: shortLength, observedAt: now}}
	}
	a, b, c := week("a", 60, 30*time.Hour), week("b", 20, 33*time.Hour), week("c", 5, 100*time.Hour)
	c.resets.list = []bankedReset{{id: "r", weekly: true, expiresAt: now.Add(5 * time.Minute)}}
	type choices struct {
		Report string
		Picks  []string
		Auto   string
	}
	run := func(spreads []spread) (out choices, ranges int) {
		setSnapshot(now, a, b, c)
		st.Lock()
		st.autoUses, st.lastErr = nil, ""
		st.expired = &expiredView{Weeks: []expiredWeek{}, spreads: spreads}
		st.Unlock()
		s := report(now)
		for _, p := range s.Providers[0].Places {
			if p.Week.UnusedLow != nil {
				ranges++
			}
			p.Week.UnusedLow, p.Week.UnusedHigh = nil, nil
		}
		s.Decisions = nil
		raw, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		out.Report = string(raw)
		for _, ids := range [][]string{{"a", "b", "c"}, {"c", "b"}, {"c"}} {
			id, _ := pick(t, ids...)
			out.Picks = append(out.Picks, id)
		}
		st.Lock()
		defer st.Unlock()
		next, r, ok := nextAutoUse(now)
		out.Auto = fmt.Sprint(next.id, r.id, ok)
		return out, ranges
	}
	plain, none := run(nil)
	wide, all := run(slices.Repeat([]spread{{-100, 100}}, missLast))
	if none != 0 || all != 3 {
		t.Fatalf("%d ranges without ended weeks and %d with, want 0 and 3", none, all)
	}
	if !reflect.DeepEqual(plain, wide) {
		t.Errorf("without a range:\n%+v\nwith one:\n%+v", plain, wide)
	}
	if plain.Auto != "crtrue" || !strings.Contains(plain.Report, `"next":"`) {
		t.Errorf("the test has nothing to compare: %+v", plain)
	}
}
