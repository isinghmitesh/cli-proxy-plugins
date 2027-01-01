package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// askPast sends GET history the way the core does. It can run in any
// goroutine, so it returns its errors.
func askPast(now time.Time, query map[string][]string) (code int, body []byte, err error) {
	req, err := json.Marshal(map[string]any{"Method": "GET", "Path": "/v0/management/bestbefore/history", "Query": query})
	if err != nil {
		return 0, nil, err
	}
	raw, err := handleManagement(req, now)
	if err != nil {
		return 0, nil, err
	}
	var e struct {
		Result struct {
			StatusCode int
			Body       []byte
		}
	}
	err = json.Unmarshal(raw, &e)
	return e.Result.StatusCode, e.Result.Body, err
}

func between(from, to int64) map[string][]string {
	return map[string][]string{"from": {fmt.Sprint(from)}, "to": {fmt.Sprint(to)}}
}

// past is the answer for a window that has to work.
func past(t *testing.T, now time.Time, from, to int64) (v pastView) {
	t.Helper()
	code, body, err := askPast(now, between(from, to))
	if err != nil || code != 200 {
		t.Fatalf("history from %d to %d: HTTP %d %v %s", from, to, code, err, body)
	}
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// refused checks that a request fails with that status and a reason that has
// want in it.
func refused(t *testing.T, what string, now time.Time, query map[string][]string, code int, want string) {
	t.Helper()
	got, body, err := askPast(now, query)
	var e struct{ Error string }
	if err == nil {
		err = json.Unmarshal(body, &e)
	}
	if err != nil || got != code || !strings.Contains(e.Error, want) {
		t.Errorf("%s: HTTP %d %s %v, want %d with %q", what, got, body, err, code, want)
	}
}

func store(t *testing.T, rows ...storedSample) {
	t.Helper()
	if err := insertSamples(st.historyDB, "REPLACE", rows); err != nil {
		t.Fatal(err)
	}
}

// TestHistoryRoute compares a whole answer with the contract of the status
// page.
func TestHistoryRoute(t *testing.T) {
	now := at("Dec 19 20:00")
	openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
	st.Lock()
	st.cfg.rules = defaults
	st.Unlock()
	hour := func(h float64) time.Time { return now.Add(time.Duration(h * float64(time.Hour))) }
	sec := func(h float64) int64 { return hour(h).Unix() }
	none := time.Time{}
	row := func(id string, h, week, short float64, weekReset, shortReset time.Time) storedSample {
		return storedSample{id, sample{hour(h), week, short}, weekReset, shortReset, hour(h)}
	}
	store(t,
		row("a", -400, 10, 5, none, none),
		row("a", -28, 88, 96, hour(-26), hour(-27)),
		row("a", -27.5, 90, 97, hour(-26), hour(-27)),
		row("a", -25.5, 1.5, -1, hour(142), none),
		row("a", -20, 3, 4, hour(142), hour(-19)),
		row("b", -30, 20, 0, hour(5), none),
		row("left", -29, 50, 60, hour(-28.5), hour(-28)),
		row("old", -500, 50, 60, none, none),
	)
	decide := func(h float64, picked string) storedDecision {
		return storedDecision{at: hour(h), picked: picked, week: -1}
	}
	if err := insertDecisions(st.historyDB, []storedDecision{decide(-300, "a"), decide(-28, "b"), decide(-27, "left"), decide(-26, ""), decide(-25, "b"), decide(-10, "a")}); err != nil {
		t.Fatal(err)
	}
	// The core lists b first, and c, which has no samples.
	setSnapshot(now, account{id: "b", provider: "codex", label: "b@example.com"}, account{id: "c", provider: "claude", label: "c"}, account{id: "a", provider: "claude", label: "a@example.com"})

	stamp := func(h float64) string { return time.Unix(sec(h), 0).Format(time.RFC3339) }
	from, to := sec(-36), sec(-24)
	want := strings.Join(strings.Fields(fmt.Sprintf(`{
		"version": "0.0.0-dev", "now": "2026-12-19T20:00:00+05:30", "from": %d, "to": %d, "since": %d, "step": 0,
		"rules": {"gate_5h": 90, "gate_7d": 98},
		"accounts": [
			{"id": "b", "label": "b@example.com", "provider": "codex", "listed": true, "since": %d,
				"samples": [[%d, 20, 0]], "week_resets": [], "short_resets": []},
			{"id": "a", "label": "a@example.com", "provider": "claude", "listed": true, "since": %d,
				"samples": [[%d, 88, 96], [%d, 90, 97], [%d, null, null], [%d, 1.5, null]],
				"week_resets": [%d], "short_resets": [%d]},
			{"id": "left", "label": "left", "provider": "", "listed": false, "since": %d,
				"samples": [[%d, 50, 60]], "week_resets": [%d], "short_resets": [%d]}
		],
		"weeks": [
			{"account": "a", "label": "a@example.com", "provider": "claude", "reset_at": %q, "used_percent": 90, "unused_percent": 10, "read_at": %q, "stale": false},
			{"account": "left", "label": "left", "provider": "", "reset_at": %q, "used_percent": 50, "unused_percent": 50, "read_at": %q, "stale": false}
		],
		"sessions": {"since": %d, "total": 4, "core": 1, "accounts": [
			{"id": "b", "label": "b@example.com", "provider": "codex", "count": 2},
			{"id": "left", "label": "left", "provider": "", "count": 1}
		]}
	}`, from, to, sec(-500),
		sec(-30), sec(-30),
		sec(-400), sec(-28), sec(-27.5), sec(-26.5), sec(-25.5), sec(-26), sec(-27),
		sec(-29), sec(-29), sec(-28.5), sec(-28),
		stamp(-26), stamp(-27.5), stamp(-28.5), stamp(-29),
		sec(-300))), "")
	code, body, err := askPast(now, between(from, to))
	if err != nil || code != 200 || string(body) != want {
		t.Errorf("HTTP %d %v\n got %s\nwant %s", code, err, body, want)
	}

	if e := call(t, "management.register", struct{}{}); !strings.Contains(string(e.Result), `"Method":"GET","Path":"bestbefore/history"`) {
		t.Errorf("management.register: %s", e.Result)
	}
	// The core hasn't been asked for its accounts yet, as after a start.
	st.Lock()
	st.snap = nil
	st.Unlock()
	if v := past(t, now, from, to); len(v.Accounts) != 3 || v.Accounts[0].Label != "a" || v.Accounts[0].Listed || v.Sessions.Total != 4 {
		t.Errorf("without an account list: %+v", v)
	}
	// Before the first reading there is nothing but the date of it.
	if v := past(t, now, sec(-600), sec(-550)); len(v.Accounts) != 0 || v.Since != sec(-500) || len(v.Weeks) != 0 || v.Sessions.Total != 0 || v.Sessions.Since != sec(-300) {
		t.Errorf("before the first reading: %+v", v)
	}
	// While the core was off nobody has samples, but a week can end.
	if v := past(t, now, sec(-26.5), sec(-25.6)); len(v.Accounts) != 0 || len(v.Weeks) != 1 || v.Weeks[0].Account != "a" || v.Sessions.Total != 1 {
		t.Errorf("without samples: %+v", v)
	}
	// The ranking takes no window, so a page that sends one gets what it always got.
	body, _ = json.Marshal(map[string]any{"Method": "GET", "Path": "/v0/management/bestbefore/ranking"})
	plain, _ := handleManagement(body, now)
	body, _ = json.Marshal(map[string]any{"Method": "GET", "Path": "/v0/management/bestbefore/ranking", "Query": between(from, to)})
	if asked, _ := handleManagement(body, now); string(asked) != string(plain) {
		t.Errorf("ranking with from and to:\n got %s\nwant %s", asked, plain)
	}
}

func TestHistoryThinning(t *testing.T) {
	// Each sample is minutes, weekly and 5-hour use, with -1 for unknown.
	type samples [][3]float64
	for _, c := range []struct {
		name       string
		step       int64
		read, want samples
	}{
		{"one sample", 60, samples{{5, 1, 1}}, samples{{5, 1, 1}}},
		{"the first, the last of each step, and the last", 60,
			samples{{5, 1, 1}, {15, 2, 2}, {55, 3, 3}, {65, 4, 4}, {75, 5, 5}, {110, 6, 6}, {125, 7, 7}, {135, 8, 8}},
			samples{{5, 1, 1}, {55, 3, 3}, {110, 6, 6}, {135, 8, 8}}},
		{"a 5-hour window that fills and resets inside one step", 60,
			samples{{5, 10, 20}, {15, 11, 60}, {20, 12, 96}, {25, 12, 0}, {30, 12, 2}, {55, 13, 8}, {65, 13, 9}},
			samples{{5, 10, 20}, {15, 11, 60}, {20, 12, 96}, {25, 12, 0}, {55, 13, 8}, {65, 13, 9}}},
		{"the moments both gates are reached", 60,
			samples{{5, 96, 10}, {15, 97, 50}, {25, 98, 88}, {35, 98, 89}, {45, 98, 90}, {50, 99, 91}, {55, 99, 92}, {65, 99, 93}},
			samples{{5, 96, 10}, {15, 97, 50}, {25, 98, 88}, {35, 98, 89}, {45, 98, 90}, {55, 99, 92}, {65, 99, 93}}},
		{"two resets inside one step", 60,
			samples{{0, 97, 1}, {10, 99, 2}, {20, 0, 3}, {30, 1, 90}, {40, 2, 0}, {50, 3, 1}},
			samples{{0, 97, 1}, {10, 99, 2}, {20, 0, 3}, {30, 1, 90}, {40, 2, 0}, {50, 3, 1}}},
		{"a gap", 60,
			samples{{5, 1, 1}, {15, 2, 2}, {25, 3, 3}, {125, 4, 4}, {135, 5, 5}, {145, 6, 6}},
			samples{{5, 1, 1}, {25, 3, 3}, {75, -1, -1}, {125, 4, 4}, {145, 6, 6}}},
		{"no gap at 45 minutes", 0, samples{{0, 1, 1}, {45, 2, 2}}, samples{{0, 1, 1}, {45, 2, 2}}},
		{"every sample of a day, with a gap", 0,
			samples{{0, 1, 1}, {10, 2, 2}, {20, 3, 3}, {66, 4, 4}},
			samples{{0, 1, 1}, {10, 2, 2}, {20, 3, 3}, {43, -1, -1}, {66, 4, 4}}},
		{"a reading lost and back", 60,
			samples{{0, 1, 1}, {10, 2, 2}, {20, 3, -1}, {30, 4, -1}, {40, 5, 5}, {50, 6, 6}},
			samples{{0, 1, 1}, {10, 2, 2}, {20, 3, -1}, {30, 4, -1}, {40, 5, 5}, {50, 6, 6}}},
	} {
		thin := thinner{step: c.step * 60, gap: pastGap(30 * time.Second), gate7d: 98, gate5h: 90}
		for _, s := range c.read {
			thin.add(pastSample{int64(s[0] * 60), s[1], s[2]})
		}
		var want [][]any
		for _, s := range c.want {
			want = append(want, []any{int64(s[0] * 60), percentOrNil(s[1]), percentOrNil(s[2])})
		}
		if got := thin.done(); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s:\n got %v\nwant %v", c.name, got, want)
		}
	}

	// Polls as slow as the config allows are no gap.
	if hour := int64(3600); pastGap(time.Hour) <= hour || pastGap(5*time.Second) != 45*60 {
		t.Errorf("gaps: %d and %d seconds", pastGap(time.Hour), pastGap(5*time.Second))
	}
	for days, want := range map[int64]int64{1: 0, 2: 0, 3: 1800, 8: 1800, 9: 3600, 32: 3600} {
		if got := pastStep(days * 24 * 3600); got != want {
			t.Errorf("step for %d days: %d, want %d", days, got, want)
		}
	}

	// How long the use in a column was at a gate, as the page counts it.
	held := func(rows [][]any, column int, gate float64) (sum int64) {
		for i := 1; i < len(rows); i++ {
			if rows[i-1][column].(float64) >= gate && rows[i][column].(float64) >= gate {
				sum += rows[i][0].(int64) - rows[i-1][0].(int64)
			}
		}
		return sum
	}
	// Whatever the samples, each peak is there with the start after it, the
	// time at each gate is what it was, and nothing is made up.
	rng := rand.New(rand.NewSource(1))
	for range 200 {
		thin, every := thinner{step: 3600, gap: 45 * 60, gate7d: 98, gate5h: 90}, thinner{gap: 45 * 60}
		read, peaks := map[string]bool{}, []pastSample{}
		var last pastSample
		for i, at := 0, int64(0); i < 300; i++ {
			at += 60 + rng.Int63n(1200)
			s := pastSample{at, last.week + rng.Float64(), last.short + 10*rng.Float64()}
			if s.short > 100 || rng.Intn(30) == 0 {
				s.short = 0
			}
			if s.week > 100 || rng.Intn(90) == 0 {
				s.week = 0
			}
			if i > 0 && (s.week < last.week || s.short < last.short) {
				peaks = append(peaks, last, s)
			}
			thin.add(s)
			every.add(s)
			read[fmt.Sprint(s.at, s.week, s.short)], last = true, s
		}
		kept, all := thin.done(), every.done()
		if held(kept, 1, 98) != held(all, 1, 98) || held(kept, 2, 90) != held(all, 2, 90) {
			t.Fatalf("time at the gates: %d and %d seconds, want %d and %d", held(kept, 1, 98), held(kept, 2, 90), held(all, 1, 98), held(all, 2, 90))
		}
		rows := map[string]bool{}
		for _, r := range kept {
			key := fmt.Sprint(r[0], r[1], r[2])
			if rows[key] || !read[key] {
				t.Fatalf("%v is there twice or was never read", r)
			}
			rows[key] = true
		}
		for _, p := range peaks {
			if !rows[fmt.Sprint(p.at, p.week, p.short)] {
				t.Fatalf("the peak or start %+v is missing", p)
			}
		}
	}
}

// TestHistoryRouteEdges is about what lies outside a window and still counts,
// or doesn't.
func TestHistoryRouteEdges(t *testing.T) {
	now := at("Dec 19 20:00")
	hour := func(h float64) time.Time { return now.Add(time.Duration(h * float64(time.Hour))) }
	// A week that ended 40 hours ago, in a window of 48 hours.
	for _, c := range []struct {
		name          string
		sampled, read float64 // the week's last sample, and when the provider reported that use
		stale         bool
	}{
		{"read just before the reset", -41, -41, false},
		{"recorded until the reset, but read long before it", -41, -50, true},
		{"last read days before the window", -200, -200, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
			store(t, storedSample{"a", sample{hour(c.sampled), 60, -1}, hour(-40), time.Time{}, hour(c.read)},
				storedSample{"a", sample{hour(-30), 2, -1}, hour(128), time.Time{}, hour(-30)})
			v := past(t, now, hour(-48).Unix(), now.Unix())
			if len(v.Weeks) != 1 || v.Weeks[0].Stale != c.stale || !v.Weeks[0].ReadAt.Equal(hour(c.read)) {
				t.Errorf("weeks: %+v, want one read at %s, stale %v", v.Weeks, hour(c.read), c.stale)
			}
		})
	}

	openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
	if err := insertDecisions(st.historyDB, []storedDecision{{at: hour(-24), picked: "a", week: -1}}); err != nil {
		t.Fatal(err)
	}
	// Two windows that meet share no choice, as they share no sample.
	before, after := past(t, now, hour(-48).Unix(), hour(-24).Unix()), past(t, now, hour(-24).Unix(), now.Unix())
	if before.Sessions.Total != 0 || after.Sessions.Total != 1 {
		t.Errorf("a choice where two windows meet: %d in the first and %d in the second", before.Sessions.Total, after.Sessions.Total)
	}
	// Without the index, each start and each past page would read every choice ever made.
	plan := ""
	err := st.historyDB.query("EXPLAIN QUERY PLAN SELECT COALESCE(picked, ''), COUNT(*) FROM decisions WHERE at >= 1 AND at < 2 GROUP BY picked", func(r sqliteRow) { plan += r.text(3) + ". " })
	if err != nil || !strings.Contains(plan, "USING COVERING INDEX decisions_at") {
		t.Errorf("the choices are read by %q, %v", plan, err)
	}

	// While the plugin stops, its database is still open for a moment.
	stopping := func(on bool) {
		st.Lock()
		st.stopped = on
		st.Unlock()
	}
	stopping(true)
	defer stopping(false)
	refused(t, "a request while the plugin stops", now, between(hour(-24).Unix(), now.Unix()), 503, "stopping")
}

// TestHistoryResets is about the reset times of an answer, and about the
// weeks at its edges.
func TestHistoryResets(t *testing.T) {
	now := at("Dec 19 20:00")
	hour := func(h float64) time.Time { return now.Add(time.Duration(h * float64(time.Hour))) }
	const none = -1e6
	// When a reading was taken, the weekly use and reset, and the 5-hour use
	// and reset, with times in hours from now.
	type reading struct{ at, week, weekReset, short, shortReset float64 }
	weekly := func(at, used, reset float64) reading { return reading{at, used, reset, -1, none} }
	short := func(at, used, reset float64) reading { return reading{at, -1, none, used, reset} }
	for _, c := range []struct {
		name     string
		from, to float64
		readings []reading
		want     string // the weekly resets, the 5-hour resets, and the resets of the weeks listed
	}{
		{"a week that ended", -48, 0, []reading{weekly(-21, 68, -20), weekly(-10, 2, 148)}, "[-20] [] [-20]"},
		{"a reset time that drifts is one reset", -240, 0, []reading{weekly(-100, 10, -20.1), weekly(-60, 30, -19.95), weekly(-30, 50, -20.05), weekly(-21, 68, -20), weekly(-19.5, 1, 148.05), weekly(-10, 2, 148)}, "[-20] [] [-20]"},
		{"a 5-hour window that drifts", -48, 0, []reading{short(-24, 5, -20.1), short(-22, 50, -19.9), short(-20.5, 90, -20), short(-19, 1, -14)}, "[] [-20 -14] []"},
		{"one that nobody used", -48, 0, []reading{short(-24, 0, -20), short(-19, 0, none)}, "[] [-20] []"},
		{"a Codex reset starts a new week", -240, 0, []reading{weekly(-100, 90, -20), weekly(-60, 1, 107.9), weekly(-10, 30, 107.9)}, "[-60.1] [] []"},
		{"the same while the core was off", -240, 0, []reading{weekly(-100, 90, -20), weekly(-10, 1, 108)}, "[-60] [] []"},
		{"a Claude refill keeps the dates", -240, 0, []reading{weekly(-100, 95, -20), weekly(-60, 0, -20), weekly(-21, 40, -20)}, "[-20] [] [-20]"},
		{"refilled early, with no window running after", -240, 0, []reading{weekly(-100, 90, -20), weekly(-60, 0, none), weekly(-10, 1, 158)}, "[] [] []"},
		{"one wrong reset time in between", -240, 0, []reading{weekly(-100, 50, -20), weekly(-60, 50, -40), weekly(-59, 50, -20), weekly(-21, 68, -20)}, "[-20] [] [-20]"},
		{"a Codex window without use moves its reset", -48, 0, []reading{short(-40, 0, -35), short(-38, 0, -33), short(-36, 0, -31), short(-34, 0, -29), short(-33, 5, -29)}, "[] [-29] []"},
		{"no reading of the use", -48, 0, []reading{weekly(-21, -1, -20)}, "[-20] [] []"},
		{"rows from before 0.10.0", -48, 0, []reading{weekly(-21, 90, none), weekly(-19, 1, none)}, "[] [] []"},
		{"still running", -48, 48, []reading{{-1, 50, 5, 40, 3}}, "[] [] []"},
		{"read before the window, ended in it", -25, 0, []reading{{-26, 40, -20, 30, -22}, weekly(-10, 2, 148)}, "[-20] [-22] [-20]"},
		{"ended before the window", -19, 0, []reading{{-26, 40, -20, 30, -22}, weekly(-10, 2, 148)}, "[] [] []"},
		{"ended with the window", -48, -20, []reading{weekly(-21, 40, -20), weekly(-10, 2, 148)}, "[] [] []"},
		{"started with the window", -20, 0, []reading{weekly(-21, 40, -20), weekly(-10, 2, 148)}, "[-20] [] [-20]"},
		// The first reading after the window tells what became of the week.
		{"cut short, as only a later reading shows", -48, -15, []reading{weekly(-30, 90, -20), weekly(-10, 1, 140)}, "[-28] [] []"},
		{"ran out, as a later reading confirms", -48, -15, []reading{weekly(-30, 90, -20), weekly(-12, 0, none), weekly(-10, 1, 150)}, "[-20] [] [-20]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
			setSnapshot(now, account{id: "a", provider: "claude", label: "a@example.com"})
			for _, r := range c.readings {
				s := storedSample{account: "a", sample: sample{hour(r.at), r.week, r.short}, weekReadAt: hour(r.at)}
				if r.weekReset != none {
					s.weekResetAt = hour(r.weekReset)
				}
				if r.shortReset != none {
					s.shortResetAt = hour(r.shortReset)
				}
				store(t, s)
			}
			v := past(t, now, hour(c.from).Unix(), hour(c.to).Unix())
			in := func(sec int64) float64 { return time.Unix(sec, 0).Sub(now).Hours() }
			week, short, ended := []float64{}, []float64{}, []float64{}
			for _, a := range v.Accounts {
				for _, r := range a.WeekResets {
					week = append(week, in(r))
				}
				for _, r := range a.ShortResets {
					short = append(short, in(r))
				}
			}
			for _, w := range v.Weeks {
				ended = append(ended, in(w.ResetAt.Unix()))
			}
			if got := fmt.Sprint(week, short, ended); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestHistoryRouteRefusesBadWindows(t *testing.T) {
	now := at("Dec 19 20:00")
	openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
	const day = 24 * 3600
	n := now.Unix()
	for what, c := range map[string]struct {
		query map[string][]string
		want  string
	}{
		"nothing":         {nil, "whole Unix seconds"},
		"no to":           {map[string][]string{"from": {"1765391400"}}, "whole Unix seconds"},
		"no from":         {map[string][]string{"to": {"1765391400"}}, "whole Unix seconds"},
		"a word":          {map[string][]string{"from": {"yesterday"}, "to": {"1765391400"}}, "whole Unix seconds"},
		"an ISO time":     {map[string][]string{"from": {"2026-12-01T00:00:00Z"}, "to": {"1765391400"}}, "whole Unix seconds"},
		"a fraction":      {map[string][]string{"from": {"1765391400.5"}, "to": {"1765391500"}}, "whole Unix seconds"},
		"before 1970":     {map[string][]string{"from": {"-9223372036854775808"}, "to": {"9223372036854775807"}}, "whole Unix seconds"},
		"too large":       {map[string][]string{"from": {"0"}, "to": {"9223372036854775808"}}, "whole Unix seconds"},
		"all of time":     {between(0, 9223372036854775807), "32 days"},
		"to before from":  {between(n-100, n-200), "later than from"},
		"no time at all":  {between(n-100, n-100), "later than from"},
		"the future":      {between(n+1, n+100), "in the future"},
		"over 32 days":    {between(n-32*day-1, n), "32 days"},
		"in milliseconds": {between(n*1000-day*1000, n*1000), "in the future"},
	} {
		refused(t, what, now, c.query, 400, c.want)
	}

	// 30 local days in New York are an hour longer when summer time ends and
	// an hour shorter when it starts. Tonight's midnight is in the future.
	est, edt := time.FixedZone("EST", -5*3600), time.FixedZone("EDT", -4*3600)
	for what, c := range map[string]struct {
		from, to time.Time
		hours    int64
	}{
		"November":         {time.Date(2026, 10, 16, 0, 0, 0, 0, edt), time.Date(2026, 11, 15, 0, 0, 0, 0, est), 721},
		"March":            {time.Date(2026, 2, 20, 0, 0, 0, 0, est), time.Date(2026, 3, 22, 0, 0, 0, 0, edt), 719},
		"32 days":          {now.Add(-32 * 24 * time.Hour), now, 768},
		"today, until 24h": {time.Date(2026, 12, 19, 0, 0, 0, 0, ist), time.Date(2026, 12, 20, 0, 0, 0, 0, ist), 24},
	} {
		first, last := c.from.Unix(), c.to.Unix()-1
		reading := func(at int64) storedSample {
			return storedSample{account: what, sample: sample{time.Unix(at, 0), 1, 1}}
		}
		store(t, reading(first-1), reading(first), reading(last), reading(last+1))
		v := past(t, now, c.from.Unix(), c.to.Unix())
		if v.From != first || v.To != last+1 || v.To-v.From != c.hours*3600 {
			t.Errorf("%s: from %d to %d, want %d to %d", what, v.From, v.To, first, last+1)
		}
		for _, a := range v.Accounts {
			if a.ID == what && (len(a.Samples) != 3 || a.Samples[0][0] != float64(first) || a.Samples[2][0] != float64(last)) {
				t.Errorf("%s: samples %v, want the ones at %d and %d", what, a.Samples, first, last)
			}
		}
	}
}

// TestHistoryRouteWithoutData covers the databases a request can meet. None
// of them may do more than fail it.
func TestHistoryRouteWithoutData(t *testing.T) {
	now := at("Dec 19 20:00")
	day := between(now.Add(-24*time.Hour).Unix(), now.Unix())
	refused(t, "before the plugin has a config", now, day, 503, "starting or stopping")

	path := filepath.Join(t.TempDir(), "history.db")
	openTestHistory(t, path, now)
	reopen := func(path string) {
		closeHistoryDB()
		openHistory(path, now)
	}
	check := func(what string, accounts int) {
		t.Helper()
		if v := past(t, now, now.Add(-24*time.Hour).Unix(), now.Unix()); len(v.Accounts) != accounts {
			t.Errorf("%s: %+v", what, v)
		}
	}
	code, body, err := askPast(now, day)
	if want := `"step":0,"rules":{"gate_5h":0,"gate_7d":0},"accounts":[],"weeks":[],"sessions":{"total":0,"core":0,"accounts":[]}}`; err != nil || code != 200 || !strings.HasSuffix(string(body), want) || strings.Contains(string(body), "since") {
		t.Errorf("a new database: HTTP %d %v\n got %s\nwant %s", code, err, body, want)
	}
	store(t, storedSample{account: "a", sample: sample{now.Add(-time.Hour), 40, 10}})
	check("one sample", 1)

	// Another program writes for a long time. Readers don't wait for it.
	other, err := sqliteOpen(path, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := other.exec("BEGIN IMMEDIATE; DELETE FROM samples"); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	check("during another program's write", 1)
	if took := time.Since(start); took > time.Second {
		t.Errorf("a read waited %v for a writer", took)
	}
	if err := other.exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}

	// Another program has the file for itself when the plugin starts.
	closeHistoryDB()
	if err := other.exec("PRAGMA locking_mode = EXCLUSIVE; BEGIN IMMEDIATE; DELETE FROM samples; ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	openHistory(path, now)
	refused(t, "a locked database", now, day, 503, "locked")
	if s := report(now); !strings.Contains(s.HistoryError, "locked") {
		t.Errorf("the ranking of a locked database: %q", s.HistoryError)
	}
	other.close()
	saveHistory() // tries again
	check("after the lock", 1)

	// The file is damaged while the plugin has it open.
	execHistory(t, "PRAGMA wal_checkpoint(TRUNCATE)")
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(strings.Repeat("no database ", 1000)); err != nil {
		t.Fatal(err)
	}
	f.Close()
	refused(t, "a damaged database", now, day, 503, "Could not read the history.")
	report(now)
	// The next start renames it and begins a new one.
	reopen(path)
	check("after a damaged database", 0)
	if set, _ := filepath.Glob(path + ".unreadable-*"); len(set) == 0 {
		t.Error("the damaged database is gone")
	}

	// The file is deleted while the plugin runs.
	if os.PathSeparator == '/' {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		refused(t, "a deleted database", now, day, 503, "Could not read the history.")
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("a read made a new file: %v", err)
		}
	}

	reopen("")
	refused(t, "no home folder", now, day, 503, "home folder")
	sqliteAvailable = false
	defer func() { sqliteAvailable = true }()
	reopen(filepath.Join(t.TempDir(), "history.db"))
	refused(t, "no SQLite", now, day, 503, "libsqlite3")
	if raw, _ := json.Marshal(report(now)); strings.Contains(string(raw), "history_since") {
		t.Errorf("the ranking without SQLite: %s", raw)
	}
}

// A read takes neither lock, so it holds up no pick, save or stop, and none
// of them holds up a read.
func TestHistoryRouteTakesNoLock(t *testing.T) {
	now := at("Dec 19 20:00")
	openTestHistory(t, filepath.Join(t.TempDir(), "history.db"), now)
	store(t, storedSample{account: "a", sample: sample{now.Add(-time.Hour), 40, 10}})
	p, err := newPast(now.Add(-24*time.Hour).Unix(), now.Unix(), now)
	if err != nil {
		t.Fatal(err)
	}
	read := make(chan error, 1)
	historyFiles.Lock()
	st.Lock()
	go func() { read <- p.read() }()
	select {
	case err = <-read:
	case <-time.After(5 * time.Second):
		err = fmt.Errorf("the read waits for a lock")
	}
	st.Unlock()
	historyFiles.Unlock()
	if err != nil || len(p.view.Accounts) != 1 {
		t.Errorf("%v, %+v", err, p.view)
	}

	// A request gives up when the one before it never ends.
	defer func(d time.Duration) { pastWait = d }(pastWait)
	pastWait = 10 * time.Millisecond
	day := between(now.Add(-24*time.Hour).Unix(), now.Unix())
	pastReads <- struct{}{}
	refused(t, "during another read", now, day, 503, "another request")
	<-pastReads
	if code, body, err := askPast(now, day); code != 200 || err != nil {
		t.Errorf("after the other read: HTTP %d %v %s", code, err, body)
	}
}

// TestHistoryRouteUnderLoad reads months from several goroutines while the
// plugin polls, saves, moves to another history_file, stops and starts. Two
// threads on one SQLite connection crash or hang the whole process, which for
// the plugin is the proxy. A route that shared the plugin's connection didn't
// get through this test.
func TestHistoryRouteUnderLoad(t *testing.T) {
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	const accounts = 6
	var polls atomic.Int64
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v8/management/credentials" {
			fmt.Fprint(w, `{}`)
			return
		}
		// Use that changes at every poll, so every poll has something to save.
		n, reset, files := polls.Add(1), time.Now().Add(50*time.Hour).Unix(), []string{}
		for i := range accounts {
			files = append(files, fmt.Sprintf(`{"id": "acct-%d", "provider": "claude", "quota": {"observed_at": %q, "signals": {
				"anthropic-ratelimit-unified-7d-utilization": "%.3f", "anthropic-ratelimit-unified-7d-reset": "%d"}}}`,
				i, time.Now().Format(time.RFC3339Nano), float64(n%900)/1000, reset))
		}
		fmt.Fprintf(w, `{"files": [%s]}`, strings.Join(files, ","))
	}))
	defer core.Close()
	config := "management_url: " + core.URL + "\nmanagement_key: k\n"

	// Two databases with a month of samples each.
	register(t, config)
	stop()
	start := time.Now()
	paths := []string{filepath.Join(t.TempDir(), "history.db"), filepath.Join(t.TempDir(), "history.db")}
	for _, path := range paths {
		db, err := sqliteStore(path, historySchema, func(db *sqliteDB) error {
			var rows []storedSample
			for i := range accounts {
				for at := start.Add(-31 * 24 * time.Hour); at.Before(start.Add(-time.Hour)); at = at.Add(historyStep) {
					rows = append(rows, burning(fmt.Sprintf("acct-%d", i), at, start))
				}
			}
			return insertSamples(db, "REPLACE", rows)
		})
		if err != nil {
			t.Fatal(err)
		}
		db.close()
	}
	configure := func(path string) {
		call(t, "plugin.reconfigure", map[string]any{"schema_version": 16, "config_yaml": fmt.Appendf(nil, "%shistory_file: %q\n", config, path)})
		st.Lock()
		s := st.cfg
		st.Unlock()
		s.refresh = 2 * time.Millisecond
		startPoller(s)
	}

	var workers sync.WaitGroup
	var ended atomic.Bool
	var answered, stopping, picked atomic.Int64
	loop := func(f func()) {
		workers.Go(func() {
			for !ended.Load() {
				f()
			}
		})
	}
	month := func() {
		now := time.Now()
		from, to := now.Add(-30*24*time.Hour).Unix(), now.Unix()
		code, body, err := askPast(now, between(from, to))
		var v pastView
		if err == nil {
			err = json.Unmarshal(body, &v)
		}
		switch {
		case code == 503 && strings.Contains(string(body), "starting or stopping"):
			stopping.Add(1)
		case err != nil || code != 200 || v.From != from || v.To != to || len(v.Accounts) != accounts || len(v.Accounts[0].Samples) < 700 || len(v.Weeks) < 4*accounts:
			t.Errorf("a month: HTTP %d %v, %d accounts, %.300s", code, err, len(v.Accounts), body)
			ended.Store(true)
		default:
			answered.Add(1)
		}
	}
	configure(paths[0])
	for range 4 {
		loop(month)
	}
	loop(func() { report(time.Now()) })
	loop(func() {
		body := []byte(`{"Candidates": [{"ID": "acct-0", "Provider": "claude"}, {"ID": "acct-1", "Provider": "claude"}]}`)
		if _, err := advise(body, time.Now()); err != nil {
			t.Error(err)
		}
		picked.Add(1)
		time.Sleep(time.Millisecond)
	})
	for i := 1; time.Since(start) < 3*time.Second && !ended.Load(); i++ {
		time.Sleep(20 * time.Millisecond)
		switch i % 3 {
		case 0: // the core swaps versions, and the new one doesn't load
			call(t, "plugin.quiesce", struct{}{})
			time.Sleep(5 * time.Millisecond)
			configure(paths[0])
		default: // someone changes history_file
			configure(paths[i%2])
		}
	}
	ended.Store(true)
	workers.Wait()
	stop()
	t.Logf("%d months read, %d refused during a stop, %d polls, %d picks", answered.Load(), stopping.Load(), polls.Load(), picked.Load())
	if answered.Load() < 5 || polls.Load() < 20 || picked.Load() < 20 {
		t.Error("too little happened to prove anything")
	}
	stored := int64(0)
	for _, path := range paths {
		stored += countDecisions(t, path)
		db, err := sqliteOpen(path, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.query("PRAGMA integrity_check", func(r sqliteRow) {
			if s := r.text(0); s != "ok" {
				t.Errorf("%s: %s", path, s)
			}
		}); err != nil {
			t.Error(err)
		}
		db.close()
	}
	if stored == 0 {
		t.Error("no decision was stored")
	}
}

// burning is a sample of an account whose windows fill at an even pace and
// have their last reset at end.
func burning(id string, at, end time.Time) storedSample {
	left := end.Sub(at)
	used := func(length time.Duration) float64 {
		return math.Round(1000*(1-float64(left%length)/float64(length))) / 10
	}
	return storedSample{id, sample{at, used(weekLength), used(shortLength)}, end.Add(-left.Truncate(weekLength)), end.Add(-left.Truncate(shortLength)), at}
}
