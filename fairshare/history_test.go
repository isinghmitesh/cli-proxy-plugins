package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	_ "time/tzdata" // the tests need time zones everywhere, the plugin none
)

// record puts requests into the running plugin's ledger.
func record(t *testing.T, evs ...event) {
	t.Helper()
	st.Lock()
	defer st.Unlock()
	for _, e := range evs {
		if err := st.led.add(e, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
}

// windowQuery asks for a window in unix seconds.
func windowQuery(from, to int64) url.Values {
	return url.Values{"from": {fmt.Sprint(from)}, "to": {fmt.Sprint(to)}}
}

// askTeam sends an admin's request and returns the status and the answer.
func askTeam(t *testing.T, q url.Values) (status int, out teamWindow, raw string) {
	t.Helper()
	r := call(t, "management.handle", map[string]any{"Method": "GET", "Path": "/v0/management/fairshare/history", "Query": q})
	body, err := base64.StdEncoding.DecodeString(r["Body"].(string))
	if err != nil || json.Unmarshal(body, &out) != nil {
		t.Fatalf("bad answer: %v %s", err, body)
	}
	return int(r["StatusCode"].(float64)), out, string(body)
}

// team is an admin's answer for a window that must work.
func team(t *testing.T, from, to int64) teamWindow {
	t.Helper()
	status, out, raw := askTeam(t, windowQuery(from, to))
	if status != 200 || out.From != from || out.To != to || out.Version != pluginVersion {
		t.Fatalf("window %d to %d: HTTP %d %s", from, to, status, raw)
	}
	return out
}

// askOwn sends a teammate's request with this header. The raw answer is empty
// if the plugin left the core's model list alone.
func askOwn(t *testing.T, principal, header string) (out windowReport, raw string) {
	t.Helper()
	r := call(t, "response.intercept_after", modelListFrame{Kind: "model_list", RequestHeaders: map[string][]string{"X-Fairshare-Usage": {header}},
		Body: []byte(`{"object":"list","data":[]}`), StatusCode: 200, Metadata: map[string]any{"caller_scope": callerScopeFor(principal)}})
	if len(r) == 0 {
		return out, ""
	}
	if h, _ := r["Headers"].(map[string]any); fmt.Sprint(h["X-Fairshare-Usage"]) != "[1]" {
		t.Errorf("the answer lacks its header: %v", r["Headers"])
	}
	body, err := base64.StdEncoding.DecodeString(fmt.Sprint(r["Body"]))
	if err != nil || json.Unmarshal(body, &out) != nil {
		t.Fatalf("bad answer: %v %s", err, body)
	}
	return out, string(body)
}

func personIn(people []personHistory, name string) *personHistory {
	for i := range people {
		if people[i].Name == name {
			return &people[i]
		}
	}
	return nil
}

// checkWindow compares one person's part with sums over the requests
// themselves.
func checkWindow(t *testing.T, what string, w windowReport, p *personHistory, evs []event) {
	t.Helper()
	const week, hours5 = 7 * 86400_000, 5 * 3600_000
	from, to, step, now := w.From*1000, w.To*1000, w.Step*1000, time.Now().UnixMilli()
	sum := func(from, to int64) (cost float64, requests int) {
		for _, e := range evs {
			if e.T >= from && e.T < to {
				cost += e.Cost
				requests++
			}
		}
		return cost, requests
	}
	if want := int((to - from + step - 1) / step); len(p.CostsByStep) != want || len(p.RequestsByStep) != want || len(p.Used5h) != want || len(p.Used7d) != want {
		t.Fatalf("%s: %d, %d, %d and %d steps, want %d", what, len(p.CostsByStep), len(p.RequestsByStep), len(p.Used5h), len(p.Used7d), want)
	}
	if cost, n := sum(from, to); !near(p.Cost, cost) || p.Requests != n {
		t.Errorf("%s: %d requests for $%v, want %d for $%v", what, p.Requests, p.Cost, n, cost)
	}
	for i := range p.CostsByStep {
		start := from + int64(i)*step
		end := min(start+step, to)
		if cost, n := sum(start, end); !near(p.CostsByStep[i], cost) || p.RequestsByStep[i] != n {
			t.Errorf("%s, step %d: %d requests for $%v, want %d for $%v", what, i, p.RequestsByStep[i], p.CostsByStep[i], n, cost)
		}
		end = min(end, now)
		used5h, _ := sum(end-hours5, end)
		used7d, _ := sum(end-week, end)
		if !near(p.Used5h[i], used5h) || !near(p.Used7d[i], used7d) {
			t.Errorf("%s, step %d: the limits counted $%v and $%v, want $%v and $%v", what, i, p.Used5h[i], p.Used7d[i], used5h, used7d)
		}
	}
	checkPeaks(t, what, w, p, evs)
	models, requests := 0.0, 0
	for i, m := range p.ByModel {
		models, requests = models+m.Cost, requests+m.Requests
		if i > 0 && m.Cost > p.ByModel[i-1].Cost {
			t.Errorf("%s: models aren't in order: %+v", what, p.ByModel)
		}
	}
	if !near(models, p.Cost) || requests != p.Requests {
		t.Errorf("%s: the models add up to %d requests for $%v, not %d for $%v", what, requests, models, p.Requests, p.Cost)
	}
	if first := p.Since * 1000; p.Before != nil {
		if cost, n := sum(2*from-to, from); !near(p.Before.Cost, cost) || p.Before.Requests != n || 2*from-to < first {
			t.Errorf("%s: %+v before, want %d requests for $%v", what, *p.Before, n, cost)
		}
	} else if first > 0 && 2*from-to >= first+1000 {
		t.Errorf("%s: the window before is missing", what)
	}
}

// checkPeaks compares the highest amounts with what the limits counted after
// each request, and with what still counted when the window and each step began.
func checkPeaks(t *testing.T, what string, w windowReport, p *personHistory, evs []event) {
	t.Helper()
	from, step, last := w.From*1000, w.Step*1000, min(w.To*1000-1, time.Now().UnixMilli())
	counted := func(at int64, span time.Duration) (cost float64) {
		for _, e := range evs {
			if e.T > at-span.Milliseconds() && e.T <= at {
				cost += e.Cost
			}
		}
		return cost
	}
	moments := []int64{from}
	for _, e := range evs {
		if e.T > from && e.T <= last {
			moments = append(moments, e.T)
		}
	}
	slices.Sort(moments)
	most5h := make([]float64, len(p.Most5h))
	for i := range most5h {
		most5h[i] = counted(min(from+int64(i)*step, last), window5h)
	}
	for span, got := range map[time.Duration]*[2]float64{window5h: p.Peak5h, window7d: p.Peak7d} {
		var peak float64
		peakAt := from
		for _, at := range moments {
			v := counted(at, span)
			if v > peak+1e-6 {
				peak, peakAt = v, at
			}
			if i := (at - from) / step; span == window5h {
				most5h[i] = max(most5h[i], v)
			}
		}
		if !near(got[1], peak) || int64(got[0]) != peakAt/1000 {
			t.Errorf("%s: the %v limit counted $%v at %v, want $%v at %d", what, span, got[1], int64(got[0]), peak, peakAt/1000)
		}
	}
	if len(p.Most5h) != len(p.Used5h) {
		t.Fatalf("%s: %d highest amounts for %d steps", what, len(p.Most5h), len(p.Used5h))
	}
	for i, want := range most5h {
		if !near(p.Most5h[i], want) {
			t.Errorf("%s, step %d: at most $%v, want $%v", what, i, p.Most5h[i], want)
		}
	}
}

// Every number of random windows matches the requests, for admins and for a
// teammate.
func TestHistory(t *testing.T) {
	setup(t, "")
	seed := time.Now().UnixNano()
	rnd := rand.New(rand.NewSource(seed))
	now := time.Now()
	byName := map[string][]event{}
	var evs []event
	for range 500 {
		e := event{T: now.Add(-time.Duration(rnd.Int63n(int64(60 * window24h)))).UnixMilli(), User: []string{"alice", "bob", "hugo", ""}[rnd.Intn(4)],
			Model: fmt.Sprint("model-", rnd.Intn(4)), Cost: float64(rnd.Intn(30_000)) / 1e4}
		evs = append(evs, e)
		byName[e.User] = append(byName[e.User], e)
	}
	record(t, evs...)
	st.led.since = now.Add(-40 * window24h).UnixMilli()

	lengths := []time.Duration{time.Second, 5 * time.Hour, 6 * time.Hour, 23 * time.Hour, 25 * time.Hour, 2 * window24h, window7d, window7d + time.Hour,
		30*window24h - 30*time.Minute, 30 * window24h, 32 * window24h}
	for i := range 44 {
		length := lengths[i%len(lengths)]
		if i%3 == 2 {
			length = time.Second * time.Duration(1+rnd.Int63n(int64(maxWindow/time.Second)))
		}
		from := now.Unix() - rnd.Int63n(65*86400)
		if i%5 == 0 { // ends after now
			from = now.Unix() - rnd.Int63n(int64(length/time.Second))
		}
		w := team(t, from, from+int64(length/time.Second))
		what := fmt.Sprintf("seed %d, %v from %d", seed, length, from)
		for name, mine := range byName {
			p := personIn(w.People, name)
			if p == nil {
				for _, e := range mine {
					if e.T >= (from-7*86400)*1000 && e.T < w.To*1000 {
						t.Fatalf("%s: %q is missing", what, name)
					}
				}
				continue
			}
			checkWindow(t, what+", "+name, w.windowReport, p, mine)
			if listed := name == "alice" || name == "bob"; p.Listed != listed || (p.Order != nil) != listed || (p.Limit5h != nil) != listed || (p.Limit7d != nil) != listed {
				t.Errorf("%s: %q is listed %v with order %v and limits %v and %v", what, name, p.Listed, p.Order, p.Limit5h, p.Limit7d)
			}
		}
		for i := 1; i < len(w.People); i++ {
			if w.People[i].Cost > w.People[i-1].Cost {
				t.Errorf("%s: people aren't in order", what)
			}
		}
		own, _ := askOwn(t, "fairshare:alice", windowQuery(w.From, w.To).Encode())
		if len(own.People) != 1 {
			t.Fatalf("%s: alice gets %d people", what, len(own.People))
		}
		checkWindow(t, what+", alice's own", own, &own.People[0], byName["alice"])

		var before bucket
		for _, e := range evs {
			if e.T >= (2*w.From-w.To)*1000 && e.T < w.From*1000 {
				before.Cost += e.Cost
				before.Requests++
			}
		}
		if complete := (2*w.From - w.To) * 1000; (w.Before != nil) != (complete >= st.led.since) {
			t.Errorf("%s: before is %v, and every key is recorded since %d", what, w.Before, st.led.since)
		} else if w.Before != nil && (!near(w.Before.Cost, before.Cost) || w.Before.Requests != before.Requests) {
			t.Errorf("%s: %+v before, want %+v", what, *w.Before, before)
		}
	}
}

// A window that ends now ends with what the limits count now.
func TestHistoryEndsWithTheLimits(t *testing.T) {
	setup(t, "")
	now := time.Now()
	for age, cost := range map[time.Duration]float64{window7d + time.Minute: 1, window7d - time.Minute: 2, 5*time.Hour + time.Minute: 4, 5*time.Hour - time.Minute: 8, time.Minute: 0.5} {
		record(t, event{T: now.Add(-age).UnixMilli(), User: "alice", Model: "m", Cost: cost})
	}
	me, _ := own(t, "alice")
	if me.Spend5h != 8.5 || me.Spend7d != 14.5 {
		t.Fatalf("spend %v and %v", me.Spend5h, me.Spend7d)
	}
	midnight := now.Unix() - 20*3600 - 17
	for _, to := range []int64{now.Unix() + 1, now.Unix() + 4*3600} {
		for _, from := range []int64{now.Unix() - 3*3600 - 11, midnight, midnight - 6*86400} {
			w := team(t, from, to)
			p := personIn(w.People, "alice")
			if n := len(p.Used5h) - 1; p.Used5h[n] != me.Spend5h || p.Used7d[n] != me.Spend7d {
				t.Errorf("%d to %d ends with $%v and $%v", from, to, p.Used5h[n], p.Used7d[n])
			}
			if *p.Limit5h != 1 || *p.Limit7d != 10 || *p.Order != 0 {
				t.Errorf("limits %v and %v, order %v", *p.Limit5h, *p.Limit7d, *p.Order)
			}
		}
	}
}

// A request counts from the first millisecond of a window or step and up to
// the last one before its end.
func TestHistoryEdges(t *testing.T) {
	setup(t, "")
	from := time.Now().Add(-20 * window24h).Unix()
	for _, tc := range []struct{ length, step int64 }{{3600, 600}, {6 * 3600, 600}, {6*3600 + 1, 900}, {86400, 900}, {2 * 86400, 900}, {2*86400 + 1, 3600}, {30 * 86400, 3600}} {
		w := team(t, from, from+tc.length)
		if w.Step != tc.step {
			t.Errorf("%d seconds have steps of %d, want %d", tc.length, w.Step, tc.step)
		}
	}
	at := func(ms int64, cost float64) event {
		return event{T: from*1000 + ms, User: "alice", Model: "m", Cost: cost}
	}
	const day = 86400_000
	evs := []event{at(-1, 1), at(0, 2), at(900_000-1, 4), at(900_000, 8), at(day-1, 16), at(day, 32)}
	record(t, evs...)
	first, second := team(t, from, from+86400), team(t, from+86400, from+2*86400)
	checkWindow(t, "the first day", first.windowReport, &first.People[0], evs)
	checkWindow(t, "the second day", second.windowReport, &second.People[0], evs)
	p := first.People[0]
	if p.Cost != 30 || p.Requests != 4 || p.CostsByStep[0] != 6 || p.CostsByStep[1] != 8 || p.CostsByStep[95] != 16 || p.RequestsByStep[0] != 2 {
		t.Errorf("the first day: $%v, steps %v", p.Cost, p.CostsByStep)
	}
	if q := second.People[0]; q.Cost != 32 || q.CostsByStep[0] != 32 || q.Before == nil || q.Before.Cost != 30 {
		t.Errorf("the second day: $%v, before %+v", q.Cost, q.Before)
	}
	// 5 hours after a request, the 5-hour limit has just dropped it.
	if p.Used5h[19] != 14 || p.Used5h[20] != 8 || p.Used5h[21] != 0 || p.Used7d[95] != 31 {
		t.Errorf("used in 5 hours: %v", p.Used5h)
	}
	// The end of the window can cut the last step.
	if cut := team(t, from, from+3*86400-1800); len(cut.People[0].CostsByStep) != 72 {
		t.Errorf("%d steps in 71 and a half hours", len(cut.People[0].CostsByStep))
	}
}

// Someone at the limit between two full hours only. The steps of a week end on
// the hour, where the limit counts less.
func TestHistoryPeakBetweenSteps(t *testing.T) {
	setup(t, "")
	from := time.Now().Add(-20*window24h).Unix() / 3600 * 3600
	at := func(d time.Duration, cost float64) event {
		return event{T: from*1000 + d.Milliseconds(), User: "alice", Model: "m", Cost: cost}
	}
	noon := 60 * time.Hour
	record(t, at(-time.Hour, 0.5), at(noon-4*time.Hour-40*time.Minute, 0.75), at(noon+10*time.Minute+1500*time.Millisecond, 0.25), at(noon+30*time.Minute, 0))
	p := team(t, from, from+7*86400).People[0]
	if p.Used5h[59] != 0.75 || p.Used5h[60] != 0.25 || p.Most5h[60] != 1 || *p.Peak5h != [2]float64{float64(from + 60*3600 + 601), 1} {
		t.Errorf("$%v and $%v on the hour, at most $%v, the peak is %v", p.Used5h[59], p.Used5h[60], p.Most5h[60], *p.Peak5h)
	}
	if want := [2]float64{float64(from + 60*3600 + 601), 1.5}; *p.Peak7d != want {
		t.Errorf("the 7-day peak is %v, want %v", *p.Peak7d, want)
	}
	// What was used before the window can be its peak.
	p = team(t, from, from+3600).People[0]
	if want := [2]float64{float64(from), 0.5}; *p.Peak5h != want || p.Most5h[0] != 0.5 {
		t.Errorf("a quiet window has its peak at %v and at most %v, want %v", *p.Peak5h, p.Most5h, want)
	}
}

// Windows run from local midnight to local midnight. Their steps sit on local
// hours, in half-hour zones too, and a day with a clock change has all of its
// 23 or 25 hours.
func TestHistoryLocalDays(t *testing.T) {
	setup(t, "")
	for _, tc := range []struct {
		zone      string
		day, days int
		month     time.Month
		steps     int // in the window
		step      int64
		hour, at  int // a request at seven past this hour of the last day, and its step
	}{
		{"America/Los_Angeles", 1, 1, time.November, 100, 900, 14, (14 + 1) * 4},     // 25 hours
		{"America/Los_Angeles", 8, 1, time.March, 92, 900, 14, (14 - 1) * 4},         // 23 hours
		{"America/Los_Angeles", 28, 7, time.October, 169, 3600, 14, 6*24 + 14 + 1},   // the change is on day 5
		{"America/Los_Angeles", 14, 30, time.October, 721, 3600, 14, 29*24 + 14 + 1}, // and in the month
		{"Asia/Kolkata", 10, 7, time.November, 168, 3600, 9, 6*24 + 9},               // UTC+5:30
		{"Asia/Kathmandu", 10, 1, time.November, 96, 900, 9, 9 * 4},                  // UTC+5:45
		{"Australia/Lord_Howe", 4, 1, time.October, 94, 900, 9, 9*4 - 2},             // 23 and a half hours
		{"Australia/Lord_Howe", 1, 30, time.October, 720, 3600, 9, 29*24 + 8},        // steps sit on half hours after the change, and the last one is cut
		{"America/Santiago", 6, 1, time.September, 92, 900, 9, 8 * 4},                // the day starts at 01:00
	} {
		zone, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		midnight := func(day int) time.Time {
			at := time.Date(2026, tc.month, day, 0, 0, 0, 0, zone)
			if at.Hour() == 23 { // skipped, so the day starts an hour later
				at = at.Add(time.Hour)
			}
			return at
		}
		from, to := midnight(tc.day), midnight(tc.day+tc.days)
		when := time.Date(2026, tc.month, tc.day+tc.days-1, tc.hour, 7, 0, 0, zone)
		record(t, event{T: when.UnixMilli(), User: "alice", Model: "m", Cost: 1})
		w := team(t, from.Unix(), to.Unix())
		p := personIn(w.People, "alice")
		if p == nil || w.Step != tc.step || len(p.CostsByStep) != tc.steps {
			t.Fatalf("%s, %d days from %v: step %d, %+v", tc.zone, tc.days, from, w.Step, p)
		}
		if i := slices.Index(p.CostsByStep, 1); i != tc.at {
			t.Errorf("%s, %d days from %v: %v is in step %d, want %d", tc.zone, tc.days, from, when, i, tc.at)
		}
		record(t, event{T: when.UnixMilli(), User: "alice", Model: "m", Cost: -1}) // leave nothing for the next case
	}
}

// Who is in a window, and as what.
func TestHistoryPeople(t *testing.T) {
	setup(t, "")
	now := time.Now()
	day := func(ago int) int64 { return now.Add(-time.Duration(ago) * window24h).UnixMilli() }
	record(t, event{T: day(50), User: "hugo", Model: "m", Cost: 1}, event{T: day(20), User: "hugo", Model: "m", Cost: 3}, event{T: day(20), User: "", Model: "m", Cost: 9},
		event{T: day(26), User: "bob", Model: "m", Cost: 5}, event{T: day(33), User: "alice", Model: "m", Cost: 5})
	names := func(w teamWindow) (list []string) {
		for _, p := range w.People {
			list = append(list, fmt.Sprintf("%s $%v %v", p.Name, p.Cost, p.Listed))
		}
		return list
	}
	from := day(23)/1000 - 60
	w := team(t, from, from+5*86400)
	// bob's request is in the 7 days before. alice's is older.
	if got := names(w); !slices.Equal(got, []string{" $9 false", "hugo $3 false", "bob $0 true"}) {
		t.Errorf("people: %q", got)
	}
	if hugo := w.People[1]; hugo.Since != day(50)/1000 || hugo.Order != nil || hugo.Limit5h != nil || hugo.Limit7d != nil {
		t.Errorf("someone who was removed: %+v", hugo)
	}
	if bob := w.People[2]; bob.Used7d[0] != 5 || bob.Used7d[len(bob.Used7d)-1] != 0 || *bob.Order != 1 || *bob.Limit7d != 10 || bob.ByModel == nil {
		t.Errorf("someone with requests only in the 7 days before: %+v", bob)
	}
	if w.Since != day(50)/1000 || w.CompleteSince != st.led.since/1000 || w.Now < now.Unix() || w.Before != nil {
		t.Errorf("since %d, complete since %d, now %d, before %+v", w.Since, w.CompleteSince, w.Now, w.Before)
	}

	// Empty windows: after all requests, and before the first one.
	_, empty, raw := askTeam(t, windowQuery(day(5)/1000, day(4)/1000))
	if len(empty.People) != 0 || !strings.Contains(raw, `"people":[]`) || empty.Since != w.Since {
		t.Errorf("an empty window: %s", raw)
	}
	if early := team(t, day(90)/1000, day(60)/1000); len(early.People) != 0 || early.Since != w.Since || early.Before != nil {
		t.Errorf("before the first request: %+v", early)
	}
	// bob has nothing here, and still gets an answer about himself.
	me, raw := askOwn(t, "fairshare:bob", windowQuery(day(10)/1000, day(9)/1000).Encode())
	if len(me.People) != 1 || me.People[0].Name != "bob" || me.People[0].Cost != 0 || !strings.Contains(raw, `"by_model":[]`) || me.Since != day(26)/1000 {
		t.Errorf("bob's empty window: %s", raw)
	}
}

// Caching saved is at today's prices, with cache writes for an hour at theirs.
func TestHistoryCachingSaved(t *testing.T) {
	setup(t, "")
	at := time.Now().Add(-20 * window24h)
	record(t, event{T: at.UnixMilli(), User: "alice", Model: "claude-opus-5-5", Cost: 1, CR: 1_000_000, CW: 100_000, CW1h: 60_000})
	if p := team(t, at.Unix()-3600, at.Unix()+3600).People[0]; !near(p.CachingSaved, 3.8-0.04*1-0.06*4) {
		t.Errorf("saved %v", p.CachingSaved)
	}
}

// Someone new has the name of a person who left. An admin sees the requests of
// both, and what the limits counted: the new person starts at zero.
func TestHistoryOfANameUsedAgain(t *testing.T) {
	setup(t, "")
	now := time.Now()
	ago := func(d time.Duration) int64 { return now.Add(-d).UnixMilli() }
	added := ago(30*time.Hour + 7*time.Minute)
	record(t, event{T: ago(20 * window24h), User: "alice", Model: "old-model", Cost: 1}, event{T: ago(40 * time.Hour), User: "alice", Model: "old-model", Cost: 2},
		event{T: added, User: "alice", Model: "old-model", Cost: 4})
	st.Lock()
	st.led.added["alice"] = added
	st.led.part("alice")
	st.Unlock()
	record(t, event{T: added + 1, User: "alice", Model: "new-model", Cost: 8}, event{T: ago(time.Hour), User: "alice", Model: "new-model", Cost: 16})
	restarted := func(when string) {
		t.Helper()
		from := now.Unix() - 50*3600
		p := personIn(team(t, from, now.Unix()+60).People, "alice")
		if p == nil || p.Cost != 30 || p.Requests != 4 || len(p.ByModel) != 2 || p.Since != ago(20*window24h)/1000 {
			t.Fatalf("%s, the admin's alice: %+v", when, p)
		}
		step := func(at int64) int { return int((at/1000 - from) / 3600) }
		if i := step(added); p.Used7d[i-1] != 2 || p.Used7d[i] != 8 || p.Used5h[i] != 8 || p.Used7d[len(p.Used7d)-1] != 24 {
			t.Errorf("%s, the 7-day limit counted %v", when, p.Used7d)
		}
		if want := [2]float64{float64(ago(time.Hour) / 1000), 24}; *p.Peak7d != want || p.Peak5h[1] != 16 || p.Most5h[step(added)] != 8 {
			t.Errorf("%s, the peaks are %v and %v, want %v and $16", when, *p.Peak7d, *p.Peak5h, want)
		}
		me, raw := askOwn(t, "fairshare:alice", windowQuery(from-12*86400, now.Unix()+60).Encode())
		if mine := me.People[0]; mine.Cost != 24 || mine.Requests != 2 || me.Since != (added+1)/1000 || mine.Since != me.Since || mine.Before != nil || strings.Contains(raw, "old-model") {
			t.Errorf("%s, alice's own: %s", when, raw)
		}
		if live, _ := own(t, "alice"); live.Spend7d != 24 || *live.SinceMS != added+1 {
			t.Errorf("%s, alice's usage now: $%v since %d", when, live.Spend7d, *live.SinceMS)
		}
		if got, _ := admin(t); got.Unlisted.Cost7d != 6 || *got.Users[0].SinceMS != ago(20*window24h) {
			t.Errorf("%s, unlisted: %+v, alice since %d", when, got.Unlisted, *got.Users[0].SinceMS)
		}
	}
	restarted("at first")
	if err := st.led.savePeople(now); err != nil {
		t.Fatal(err)
	}
	call(t, "plugin.shutdown", map[string]any{})
	people(t, "plugin.register", "alice")
	restarted("after a restart")
}

// Each bad value gets a sentence. For an admin the status is 400. A teammate's
// comes back as the answer, because an interceptor can't set the status.
func TestHistoryBadValues(t *testing.T) {
	setup(t, "")
	now := time.Now().Unix()
	s := func(v int64) string { return fmt.Sprint(v) }
	for _, tc := range []struct{ from, to, want string }{
		{"", "", "whole unix seconds"},
		{s(now - 100), "", "whole unix seconds"},
		{"", s(now), "whole unix seconds"},
		{"yesterday", s(now), "whole unix seconds"},
		{s(now - 100), "NaN", "whole unix seconds"},
		{s(now-100) + ".5", s(now), "whole unix seconds"},
		{"-5", s(now), "whole unix seconds"},
		{"99999999999999999999", s(now), "whole unix seconds"},
		{s(now - 100), s(now - 100), "after from"},
		{s(now - 100), s(now - 200), "after from"},
		{s(now + 100), s(now + 200), "in the future"},
		{s((now - 100) * 1000), s(now * 1000), "in the future"},
		{s(now - 32*86400 - 1), s(now), "32 days"},
		{s(now - 100), "9223372036854775807", "32 days"},
	} {
		q := url.Values{"from": {tc.from}, "to": {tc.to}}
		status, _, raw := askTeam(t, q)
		var body map[string]string
		if err := json.Unmarshal([]byte(raw), &body); err != nil || status != 400 || !strings.Contains(body["error"], tc.want) || len(body) != 1 {
			t.Errorf("%v: HTTP %d %s, want %q", q, status, raw, tc.want)
		}
		if _, own := askOwn(t, "fairshare:alice", q.Encode()); own != raw {
			t.Errorf("%v: a teammate gets %s, want %s", q, own, raw)
		}
		if _, other := askOwn(t, "someone-else", q.Encode()); other != "" {
			t.Errorf("%v: a key that isn't a teammate's gets %s", q, other)
		}
	}
	if status, _, _ := askTeam(t, nil); status != 400 {
		t.Errorf("no window at all: HTTP %d", status)
	}
	if status, _, raw := askTeam(t, windowQuery(now-32*86400, now)); status != 200 {
		t.Errorf("32 days: HTTP %d %s", status, raw)
	}
}

// A teammate gets their own requests, whatever they ask for. Their scope comes
// from the core, which made it from the key it checked.
func TestHistoryIsOnesOwn(t *testing.T) {
	setup(t, "")
	at := time.Now().Add(-10 * window24h)
	record(t, event{T: at.UnixMilli(), User: "alice", Model: "alice-model", Cost: 1}, event{T: at.UnixMilli(), User: "bob", Model: "bob-model", Cost: 2},
		event{T: at.UnixMilli(), User: "", Model: "native-model", Cost: 4}, event{T: at.Add(-window24h).UnixMilli(), User: "hugo", Model: "hugo-model", Cost: 8})
	window := windowQuery(at.Unix()-3600, at.Unix()+3600).Encode()
	bobScope := callerScopeFor("fairshare:bob")
	check := func(what, raw string) {
		t.Helper()
		var me windowReport
		if err := json.Unmarshal([]byte(raw), &me); err != nil || len(me.People) != 1 || me.People[0].Name != "alice" || me.People[0].Cost != 1 || me.Since != at.Unix() {
			t.Errorf("%s: %s", what, raw)
		}
		for _, other := range []string{"bob", "hugo", "native", "complete_since", "order", "unlisted", "former", "accounts", "rates", "setup"} {
			if strings.Contains(raw, other) {
				t.Errorf("%s: the answer mentions %s: %s", what, other, raw)
			}
		}
		if me.People[0].Before != nil && me.People[0].Before.Requests > 0 {
			t.Errorf("%s: before %+v", what, me.People[0].Before)
		}
	}
	for _, extra := range []string{"", "&person=bob", "&name=bob", "&user=bob", "&u=bob", "&me=bob", "&people=bob", "&scope=" + bobScope, "&caller_scope=" + bobScope, "&principal=fairshare:bob",
		"&everyone=true", "&everyone=1", "&team=1", "&admin=1", "&listed=false", "&key=" + bobKey, "&Authorization=Bearer+" + bobKey, "&from=0", "&to=99999999999",
		"&person=%27%20OR%201=1%20--", "&name=", "&path=/v0/management/fairshare/history"} {
		_, raw := askOwn(t, "fairshare:alice", window+extra)
		check("header with "+extra, raw)
	}
	// Other headers and a body name bob, and so does everything in the frame
	// that a client can set.
	r := call(t, "response.intercept_after", struct {
		Kind                                               string
		RequestHeaders                                     map[string][]string
		Body, RequestBody, OriginalRequest                 []byte
		CallerScope, Model, RequestedModel, Path, Username string
		Query                                              map[string][]string
		Metadata                                           map[string]any
	}{Kind: "model_list", RequestHeaders: map[string][]string{"X-Fairshare-Usage": {window, windowQuery(0, 86400).Encode() + "&person=bob"}, "X-Fairshare-Person": {"bob"}, "X-Fairshare-User": {"bob"},
		"Caller-Scope": {bobScope}, "Caller_scope": {bobScope}, "X-Caller-Scope": {bobScope}, "X-Api-Key": {bobKey}, "Authorization": {"Bearer " + bobKey}, "Cookie": {"person=bob"}},
		Body: []byte(`{"person":"bob"}`), RequestBody: []byte(`{"person":"bob"}`), OriginalRequest: []byte(`{"person":"bob"}`),
		CallerScope: bobScope, Model: "bob", RequestedModel: "bob", Path: "/v1/models?person=bob", Username: "bob", Query: map[string][]string{"person": {"bob"}},
		Metadata: map[string]any{"caller_scope": callerScopeFor("fairshare:alice"), "person": "bob", "fairshare_user": "bob", "Caller_Scope": bobScope}})
	raw, _ := base64.StdEncoding.DecodeString(fmt.Sprint(r["Body"]))
	check("everything a client can set", string(raw))

	// Without a teammate's scope there is no answer, and never everyone's.
	for _, scope := range []any{nil, "", "alice", "fairshare:alice", callerScopeFor("alice"), callerScopeFor("fairshare:hugo"), callerScopeFor("fairshare:"), callerScopeFor(""), 1, []string{bobScope}} {
		if r := call(t, "response.intercept_after", modelListFrame{Kind: "model_list", RequestHeaders: map[string][]string{"X-Fairshare-Usage": {window}},
			Body: []byte(`{}`), StatusCode: 200, Metadata: map[string]any{"caller_scope": scope}}); len(r) != 0 {
			t.Errorf("scope %v gets %v", scope, r)
		}
	}
	// Any other value means the usage now, as it always has.
	for _, v := range []string{"1", "true", "0", "week", "from", "2026-12-24", "window=1", "from:1,to:2", "%zz"} {
		_, raw := askOwn(t, "fairshare:alice", v)
		if v == "from" { // a query without a value for from
			if !strings.Contains(raw, "whole unix seconds") {
				t.Errorf("%q: %s", v, raw)
			}
			continue
		}
		if !strings.Contains(raw, `"spend_5h"`) || strings.Contains(raw, `"people"`) {
			t.Errorf("%q: %s", v, raw)
		}
	}
	// The route for admins isn't one of the public pages.
	r = call(t, "management.handle", map[string]any{"Method": "GET", "Path": "/v0/resource/plugins/fairshare/history", "Query": windowQuery(at.Unix()-3600, at.Unix()+3600)})
	if r["StatusCode"].(float64) != 404 {
		t.Errorf("a public history route: %v", r)
	}
}

// Without a SQLite library, memory has 7 days. The answer says so for older
// windows, and leaves out what the 7-day limit counted, which would need more.
func TestHistoryWithoutSQLite(t *testing.T) {
	had := hasSQLite()
	sqliteAvailable = false
	defer func() { sqliteAvailable = had }()
	setup(t, "")
	now := time.Now()
	var mine []event
	for i := range 160 {
		e := event{T: now.Add(-time.Duration(i) * time.Hour).UnixMilli(), User: "alice", Model: "m", Cost: 0.25, CR: 10}
		mine = append(mine, e)
	}
	slices.Reverse(mine)
	record(t, mine...)
	record(t, event{T: now.Add(-time.Hour).UnixMilli(), User: "hugo", Model: "m", Cost: 3})
	for _, hours := range []int64{5, 24, 6 * 24} {
		w := team(t, now.Unix()-hours*3600, now.Unix()+60)
		p := personIn(w.People, "alice")
		if p == nil || p.Used7d != nil || p.Peak7d != nil || p.Peak5h[1] != 1.25 || w.Since != mine[0].T/1000 || personIn(w.People, "hugo") == nil {
			t.Fatalf("%d hours: %+v", hours, w)
		}
		p.Used7d = make([]float64, len(p.Used5h))
		var recent []event // so that nothing counts toward the 7-day limit
		for _, e := range mine {
			if e.T >= (2*w.From-w.To)*1000 {
				recent = append(recent, e)
			}
		}
		if sum := sumCosts(p.CostsByStep); !near(sum, float64(p.Requests)*0.25) || p.Requests != sumCounts(p.RequestsByStep) || !near(p.Cost, sum) || len(p.ByModel) != 1 {
			t.Errorf("%d hours: %d requests for $%v, steps add up to $%v", hours, p.Requests, p.Cost, sum)
		}
		if n := len(p.Used5h) - 1; p.Used5h[n] != 1.25 {
			t.Errorf("%d hours end with $%v in 5 hours, want $1.25 from %d requests", hours, p.Used5h[n], len(recent))
		}
	}
	status, _, raw := askTeam(t, windowQuery(now.Unix()-8*86400, now.Unix()-7*86400))
	if status != 400 || !strings.Contains(raw, "no SQLite library") || !strings.Contains(raw, "last 7 days") {
		t.Errorf("8 days ago: HTTP %d %s", status, raw)
	}
	if _, raw := askOwn(t, "fairshare:alice", windowQuery(now.Unix()-8*86400, now.Unix()-7*86400).Encode()); !strings.Contains(raw, "no SQLite library") {
		t.Errorf("8 days ago for a teammate: %s", raw)
	}
}

// While the plugin stops, or if the file can't be read, the answer is a 503 and
// the next request works again.
func TestHistoryUnavailable(t *testing.T) {
	setup(t, "")
	stored(t, st.led)
	now := time.Now().Unix()
	fails := func(when, want string) {
		t.Helper()
		status, _, raw := askTeam(t, windowQuery(now-3600, now))
		if status != 503 || !strings.Contains(raw, want) || strings.Contains(raw, st.led.path) {
			t.Errorf("%s: HTTP %d %s", when, status, raw)
		}
		if _, own := askOwn(t, "fairshare:alice", windowQuery(now-3600, now).Encode()); own != raw {
			t.Errorf("%s: a teammate gets %s", when, own)
		}
	}
	good := st.led.file
	st.led.file = filepath.Join(filepath.Dir(good), "gone.db")
	fails("without its file", "can't be read right now")
	if _, err := os.Stat(st.led.file); err == nil {
		t.Error("reading made a new database")
	}
	st.led.file = good
	team(t, now-3600, now)
	call(t, "plugin.shutdown", map[string]any{})
	fails("while stopping", "is stopping")
	people(t, "plugin.register", "alice")
	team(t, now-3600, now)
}

// While history is read, requests, key checks and live reports go on. Nobody
// can have more than a few reads waiting, because each holds a thread of the
// core. That doesn't keep others from asking.
func TestHistoryHoldsNothingUp(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "a0", "claude-sonnet-5-5", 100_000, 0)
	admin(t) // has asked for the 30-day sum
	now := time.Now().Unix()
	window := windowQuery(now-3600, now+60)
	reading.Lock() // as a long read does
	var done sync.WaitGroup
	var answered atomic.Int32
	ask := func(f func()) {
		done.Add(1)
		go func() { defer done.Done(); f(); answered.Add(1) }()
	}
	for range maxReads {
		ask(func() { askOwn(t, "fairshare:alice", window.Encode()) })
	}
	waiting := func(who string) int { turns.Lock(); defer turns.Unlock(); return turns.by[who] }
	eventually(t, "alice's reads wait", func() bool { return waiting("alice") == maxReads })
	if _, raw := askOwn(t, "fairshare:alice", window.Encode()); !strings.Contains(raw, "Try again in a moment") {
		t.Errorf("one read more: %s", raw)
	}
	ask(func() { askOwn(t, "fairshare:bob", window.Encode()) })
	ask(func() { askTeam(t, window) })
	eventually(t, "others can ask", func() bool { return waiting("bob") == 1 && waiting("") == 1 })
	for i := range 50 {
		id := fmt.Sprint("r", i)
		if auth(t, bobKey)["Authenticated"] != true || intercept(t, "fairshare:bob", id, "claude-haiku-5-5")["Terminate"] == true {
			t.Fatal("bob was refused")
		}
		usage(t, "fairshare:bob", id, "claude-haiku-5-5", 1000, 10)
		call(t, "request.complete", map[string]any{"RequestID": id})
		if me, _ := own(t, "bob"); me.Requests5h != i+1 {
			t.Fatalf("bob's report has %d requests, want %d", me.Requests5h, i+1)
		}
		admin(t)
	}
	if answered.Load() != 0 {
		t.Error("a read didn't wait for the one before")
	}
	reading.Unlock()
	done.Wait()
	if waiting("alice")+waiting("bob")+waiting("") != 0 || len(turns.by) != 0 {
		t.Errorf("reads still counted: %v", turns.by)
	}
	if status, _, raw := askTeam(t, window); status != 200 {
		t.Errorf("afterwards: HTTP %d %s", status, raw)
	}
}

// Reads by several people while requests are recorded, the config changes, and
// the plugin stops and starts. Run it with -race.
func TestHistoryRace(t *testing.T) {
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	t.Run("database", func(t *testing.T) { testHistoryRace(t, 30) })
	t.Run("memory", func(t *testing.T) {
		sqliteAvailable = false
		defer func() { sqliteAvailable = true }()
		testHistoryRace(t, 3)
	})
}

// testHistoryRace reads windows of this many days, up to twice as long ago.
func testHistoryRace(t *testing.T, days int64) {
	setup(t, "")
	path := st.led.path
	now := time.Now()
	var old []event
	for i := range 3000 {
		old = append(old, event{T: now.Add(-time.Duration(int64(i)*days) * 30 * time.Second).UnixMilli(), User: []string{"alice", "bob", ""}[i%3], Model: fmt.Sprint("m", i%5), Cost: 1})
	}
	slices.Reverse(old)
	record(t, old...)
	config := func(method string, names ...string) error {
		yml := "price_sync: false\napp_prices_db: off\ndata_file: " + path + "\nusers:\n"
		for i, name := range names {
			yml += "  - {name: " + name + ", key: " + []string{aliceKey, bobKey}[i] + "}\n"
		}
		body, _ := json.Marshal(map[string]any{"config_yaml": []byte(yml), "schema_version": 13})
		_, err := safeHandle(method, body)
		return err
	}
	if err := config("plugin.reconfigure", "alice", "bob"); err != nil {
		t.Fatal(err)
	}
	var stop atomic.Bool
	var answers, refused atomic.Int32
	var running sync.WaitGroup
	loop := func(f func(i int)) {
		running.Add(1)
		go func() {
			defer running.Done()
			for i := 0; !stop.Load(); i++ {
				f(i)
			}
		}()
	}
	ask := func(method string, body any) map[string]any {
		raw, _ := json.Marshal(body)
		out, err := safeHandle(method, raw)
		if err != nil {
			t.Errorf("%s: %v", method, err)
			return nil
		}
		var env struct{ Result map[string]any }
		if err := json.Unmarshal(out, &env); err != nil {
			t.Error(err)
		}
		return env.Result
	}
	window := func(i int) url.Values {
		from := now.Unix() - int64(i)%(2*days)*86400
		return windowQuery(from, from+days*86400)
	}
	for range 2 {
		loop(func(i int) { // an admin
			r := ask("management.handle", map[string]any{"Method": "GET", "Path": "/v0/management/fairshare/history", "Query": window(i)})
			switch r["StatusCode"].(float64) {
			case 200:
				answers.Add(1)
			case 503:
				refused.Add(1)
			default:
				t.Errorf("history: %v", r)
			}
		})
		loop(func(i int) { // a teammate
			r := ask("response.intercept_after", modelListFrame{Kind: "model_list", RequestHeaders: map[string][]string{"X-Fairshare-Usage": {window(i).Encode()}},
				Metadata: map[string]any{"caller_scope": callerScopeFor("fairshare:alice")}})
			raw, _ := base64.StdEncoding.DecodeString(fmt.Sprint(r["Body"]))
			if s := string(raw); strings.Contains(s, "bob") || strings.Contains(s, `"name":""`) {
				t.Errorf("alice gets %s", s)
			}
		})
	}
	loop(func(i int) {
		ask("management.handle", map[string]any{"Method": "GET", "Path": "/v0/management/fairshare/usage"})
	})
	loop(func(i int) { // requests, some of them late
		id := fmt.Sprint("race", i)
		who := []string{"fairshare:alice", "fairshare:bob", nativeKey}[i%3]
		ask("request.intercept_before", map[string]any{"RequestID": id, "Model": "m", "CallerScope": callerScopeFor(who)})
		ask("usage.handle", map[string]any{"RequestID": id, "Provider": "claude", "Model": "m", "APIKey": who, "Detail": map[string]any{"InputTokens": 10, "TotalTokens": 10}})
		ask("request.complete", map[string]any{"RequestID": id})
		st.Lock()
		if err := st.led.add(event{T: time.Now().Add(-time.Minute).UnixMilli(), User: "alice", Model: "late", Cost: 1}, time.Now()); err != nil {
			t.Error(err)
		}
		st.Unlock()
	})
	loop(func(i int) { // the config, with bob coming and going, and restarts
		names := []string{"alice", "bob"}[:1+i%2]
		if err := config("plugin.reconfigure", names...); err != nil {
			t.Errorf("reconfigure: %v", err)
		}
		if i%4 == 3 {
			ask("plugin.quiesce", map[string]any{})
			ask("plugin.shutdown", map[string]any{})
			time.Sleep(time.Millisecond)
			if err := config("plugin.register", names...); err != nil {
				t.Errorf("register: %v", err)
			}
		}
		time.Sleep(2 * time.Millisecond)
	})
	time.Sleep(time.Second)
	stop.Store(true)
	running.Wait()
	stopPriceSync()
	if answers.Load() < 5 {
		t.Errorf("admins got only %d windows, and %d times a 503", answers.Load(), refused.Load())
	}
	t.Logf("admins got %d windows, and %d times a 503 while the plugin stopped", answers.Load(), refused.Load())
}

// The ledger writes while another connection reads the same file, as requests
// do during a history read. CI runs this with every system's own SQLite.
func TestLedgerReadWhileWriting(t *testing.T) {
	now := time.Now()
	l := openLedger(t, filepath.Join(t.TempDir(), "usage.db"), now)
	stored(t, l)
	const writes = 2000
	if err := l.db.query("SELECT sqlite_compileoption_used('THREADSAFE=0')", func(r sqliteRow) {
		if r.int(0) != 0 {
			t.Error("this SQLite library can't be used from two threads")
		}
	}); err != nil {
		t.Logf("this SQLite library doesn't say if two threads can use it: %v", err)
	}
	count := func() (n int64) {
		t.Helper()
		err := readFile(l.file, func(db *sqliteDB) error {
			var again int64
			if err := db.query("SELECT count(*) FROM requests", func(r sqliteRow) { n = r.int(0) }); err != nil {
				return err
			}
			time.Sleep(time.Millisecond)
			err := db.query("SELECT count(*), sum("+hourColumn+") FROM requests WHERE at > 0", func(r sqliteRow) { again = r.int(0) })
			if again != n {
				t.Errorf("one read counts %d requests, then %d", n, again)
			}
			if err := db.exec("DELETE FROM requests"); err == nil {
				t.Error("a history read can write")
			}
			return err
		})
		if err != nil {
			t.Fatalf("read while writing: %v", err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Errorf("%d requests at first", n)
	}
	written := make(chan error, 1)
	go func() {
		for i := range writes {
			if err := l.add(event{T: now.UnixMilli() + int64(i), User: "alice", Model: "m", Cost: 1, CW: 2, CW1h: 1}, now); err != nil {
				written <- err
				return
			}
		}
		written <- nil
	}()
	last, reads := int64(0), 0
	for last < writes {
		n := count()
		if n < last {
			t.Fatalf("%d requests, and %d before", n, last)
		}
		last = n
		reads++
		select {
		case err := <-written:
			if err != nil {
				t.Fatal(err)
			}
			if n := count(); n != writes {
				t.Fatalf("%d requests after %d writes", n, writes)
			}
			last = writes
		default:
		}
	}
	if raw, _ := os.ReadFile(l.lines); len(raw) != 0 {
		t.Errorf("writes failed during the reads: %.300s", raw)
	}
	t.Logf("%d reads during %d writes", reads, writes)
}

// since_ms is the first request ever, for the team and for each person, and
// former are the names that left. Both go through the whole database, once.
func TestSinceAndFormer(t *testing.T) {
	setup(t, "")
	got, fields := admin(t)
	if string(fields["since_ms"]) != "0" || string(fields["former"]) != "[]" || *got.Users[0].SinceMS != 0 {
		t.Errorf("without requests: since %s, former %s, alice %v", fields["since_ms"], fields["former"], *got.Users[0].SinceMS)
	}
	now := time.Now()
	ago := func(days int) int64 { return now.Add(-time.Duration(days) * window24h).UnixMilli() }
	record(t, event{T: ago(40), User: "hugo", Model: "m"}, event{T: ago(30), User: "alice", Model: "m"}, event{T: ago(50), User: "", Model: "m"}, event{T: ago(2), User: "alice", Model: "m"},
		event{T: ago(9), User: "Erin", Model: "m"})
	check := func(when string) {
		t.Helper()
		got, fields := admin(t)
		since := map[string]int64{}
		for _, u := range got.Users {
			since[u.Name] = *u.SinceMS
		}
		if *got.SinceMS != ago(50) || string(fields["former"]) != `["Erin","hugo"]` || since["alice"] != ago(30) || since["bob"] != 0 {
			t.Errorf("%s: since %d, former %s, people %v", when, *got.SinceMS, fields["former"], since)
		}
		me, raw := own(t, "alice")
		if *me.SinceMS != ago(30) || strings.Contains(raw, "former") || strings.Contains(raw, fmt.Sprint(ago(50))) {
			t.Errorf("%s: alice's own: %s", when, raw)
		}
	}
	check("at first")
	call(t, "plugin.shutdown", map[string]any{})
	people(t, "plugin.register", "alice", "bob")
	check("after a restart")
	// If the database can't be read, the times are left out, not wrong.
	st.led.learned = false
	if got, fields := admin(t); fields["since_ms"] != nil || got.Users[0].SinceMS != nil {
		t.Errorf("unknown: since %s", fields["since_ms"])
	}
	good := st.led.file
	st.led.file = filepath.Join(filepath.Dir(good), "gone.db")
	learnNames()
	st.led.file = good
	if st.led.learned {
		t.Error("learned the names from a file that isn't there")
	}
	people(t, "plugin.reconfigure", "alice", "bob")
	check("after the next change of the config")
}
