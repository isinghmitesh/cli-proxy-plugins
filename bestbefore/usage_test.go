package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestUsageFetch(t *testing.T) {
	for _, tc := range []struct{ provider, url, body string }{
		{"claude", claudeUsageURL, `{"five_hour":{"utilization":0.5,"resets_at":"2026-12-21T12:00:00Z"},"seven_day":{"utilization":59,"resets_at":"2026-12-22T12:00:00Z"}}`},
		{"codex", codexUsageURL, `{"rate_limit":{"primary_window":{"used_percent":"59","limit_window_seconds":604800,"reset_at":1797940800},"secondary_window":{"used_percent":0.5,"limit_window_seconds":18000,"reset_at":1797854400}}}`},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Index       string `json:"auth_index"`
					Method, URL string
					Header      map[string]string
				}
				if r.Method != "POST" || r.URL.Path != "/v0/management/api-call" || r.Header.Get("Authorization") != "Bearer management" || json.NewDecoder(r.Body).Decode(&req) != nil {
					t.Error("wrong management request")
				}
				if req.Method != "GET" || req.URL != tc.url || req.Index != "index" || req.Header["Authorization"] != "Bearer $TOKEN$" || req.Header["User-Agent"] == "" {
					t.Errorf("wrong upstream request: %+v", req)
				}
				if tc.provider == "claude" && req.Header["anthropic-beta"] != "oauth-2025-04-20" || tc.provider == "codex" && req.Header["Chatgpt-Account-Id"] != "workspace" {
					t.Errorf("provider headers: %+v", req.Header)
				}
				json.NewEncoder(w).Encode(map[string]any{"status_code": 200, "body": tc.body})
			}))
			defer srv.Close()
			a := accountFrom(authFile{ID: "file", Provider: tc.provider, AuthIndex: "index", IDToken: json.RawMessage(`{"chatgpt_account_id":"workspace"}`)})
			got, err := fetchUsage(context.Background(), settings{key: "management", url: srv.URL}, a)
			if err != nil {
				t.Fatal(err)
			}
			if got.short.used != 0.5 || got.week.used != 59 || got.short.length != shortLength || got.week.length != weekLength || got.short.resetAt.Unix() != 1797854400 || got.week.resetAt.Unix() != 1797940800 || got.short.source != "provider" || got.week.observedAt.IsZero() {
				t.Fatalf("wrong usage: %+v", got)
			}
		})
	}
}

func TestUsagePartialAndMissingWindows(t *testing.T) {
	now := at("Dec 19 20:00")
	a, err := parseUsage("codex", []byte(`{"rateLimit":{"allowed":false,"primaryWindow":{"usedPercent":32,"resetAfterSeconds":"120"},"secondaryWindow":{"usedPercent":90,"limitWindowSeconds":2592000}}}`), now)
	if err != nil || a.week.known || !a.blocked || a.short.used != 32 || !a.short.resetAt.Equal(now.Add(2*time.Minute)) {
		t.Fatalf("codex: %+v %v", a, err)
	}
	a, err = parseUsage("claude", []byte(`{"five_hour":{"utilization":0,"resets_at":null},"seven_day":null}`), now)
	if err != nil || !a.short.known || !a.short.resetAt.IsZero() || a.week.known {
		t.Fatalf("claude: %+v %v", a, err)
	}
	for _, p := range []string{"claude", "codex"} {
		for _, body := range []string{`null`, `{}`, `{"five_hour":{"utilization":null}}`, `invalid`} {
			// Only a readable answer can say that there is no quota.
			if _, err := parseUsage(p, []byte(body), now); err == nil || (err == errNoQuota) == (body == "invalid") {
				t.Errorf("%s: %s: %v", p, body, err)
			}
		}
	}
}

func TestUsageFailures(t *testing.T) {
	for _, tc := range []struct {
		code       int
		body, want string
	}{
		{404, "opaque response", "HTTP 404"}, {503, "opaque response", "HTTP 503"},
		{200, `{"status_code":429,"body":"opaque response"}`, "HTTP 429"},
		{200, `{"status_code":200,"body":"opaque response"}`, "no readable"},
		{200, "opaque response", "invalid api-call"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.code); w.Write([]byte(tc.body)) }))
		_, err := fetchUsage(context.Background(), settings{key: "management", url: srv.URL}, account{provider: "claude", authIndex: "i"})
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "opaque") {
			t.Errorf("%d: %v", tc.code, err)
		}
	}
}

func TestUsageMergeAndBackoff(t *testing.T) {
	now := at("Dec 19 20:00")
	interval := 5 * time.Minute
	a := account{id: "a", provider: "claude", authIndex: "i", resets: resetState{readAt: now}}
	if !a.usageDue(now, interval) || a.usageDue(now, 0) {
		t.Fatal("cold account or disabled checks")
	}
	for _, skip := range []account{{provider: "other"}, {provider: "claude", apiKey: true}, {provider: "codex", disabled: true}} {
		if skip.usageDue(now, interval) {
			t.Errorf("unexpected usage check for %+v", skip)
		}
	}
	a.week = window{known: true, used: 42, source: "headers", observedAt: now.Add(-interval)}
	a.short = window{known: true, used: 12, source: "headers", observedAt: now}
	if !a.usageDue(now, interval) || a.usageDue(now.Add(-time.Second), interval) {
		t.Fatal("per-window staleness")
	}
	bad := errors.New("HTTP 404")
	a.applyUsage(account{}, bad, now, interval)
	p := rank(cands("a"), accounts(a), now, defaults)[0]
	if p.Group != groupReady || p.Week.UsedPercent != 42 || p.UsageError != "HTTP 404" || !p.RetryAt.Equal(now.Add(2*interval)) || a.usageDue(now.Add(interval), interval) {
		t.Fatalf("header fallback: %+v", p)
	}
	a.applyUsage(account{}, bad, now.Add(2*interval), interval)
	if !a.usage.next.Equal(now.Add(6 * interval)) {
		t.Fatal("backoff did not grow")
	}
	reading, err := parseUsage("claude", []byte(`{"five_hour":{"utilization":17},"seven_day":{"utilization":57}}`), now.Add(6*interval))
	if err != nil {
		t.Fatal(err)
	}
	a.applyUsage(reading, nil, now.Add(6*interval), interval)
	if a.usage.err != "" || a.usage.failures != 0 || a.week.used != 57 || a.usageDue(now.Add(7*interval-time.Second), interval) || !a.usageDue(now.Add(7*interval), interval) {
		t.Fatal("recovery or provider cache")
	}
	header := account{short: window{known: true, used: 80, source: "headers", observedAt: now.Add(7 * interval)}, week: window{known: true, used: 49, source: "headers", observedAt: now}}
	header.merge(a)
	if header.short.used != 80 || header.week.used != 57 || header.week.source != "provider" || header.short.source != "headers" {
		t.Fatalf("mixed windows: %+v", header)
	}
	if a.sameCredential(account{id: "a", provider: "claude", authIndex: "replacement"}) {
		t.Fatal("credential replacement kept quota")
	}
	// Some plans have no 5-hour window. The missing reading is no reason to
	// ask again before the interval is over.
	reading, err = parseUsage("claude", []byte(`{"seven_day":{"utilization":57}}`), now)
	b := account{id: "b", provider: "claude"}
	b.applyUsage(reading, err, now, interval)
	if err != nil || b.usageDue(now.Add(interval-time.Second), interval) || !b.usageDue(now.Add(interval), interval) {
		t.Fatal("an account without a 5-hour window")
	}
}

func TestRetryAfter(t *testing.T) {
	now := at("Dec 19 20:00")
	for v, want := range map[string]time.Duration{
		"7200": 2 * time.Hour, " 90 ": 90 * time.Second, "259200": 24 * time.Hour, "1e300": 24 * time.Hour,
		now.Add(3 * time.Hour).UTC().Format(http.TimeFormat):  3 * time.Hour,
		now.Add(72 * time.Hour).UTC().Format(http.TimeFormat): 24 * time.Hour,
	} {
		if got := retryAfter(v, now).Sub(now); got != want {
			t.Errorf("%q: %v, want %v", v, got, want)
		}
	}
	for _, v := range []string{"", "soon", "-5", "NaN"} {
		if got := retryAfter(v, now); !got.IsZero() {
			t.Errorf("%q: %v", v, got)
		}
	}
}

// An account waits as long as its provider said, but at least as long as after
// any other failure: 20 minutes after the first one, up to an hour.
func TestUsageHonorsRetryAfter(t *testing.T) {
	interval := 10 * time.Minute
	for _, tc := range []struct {
		status int
		header string
		fails  int
		want   time.Duration
	}{
		{429, `{"Retry-After":["7200"]}`, 1, 2 * time.Hour},
		{429, `{"Retry-After":["30"]}`, 1, 20 * time.Minute},
		{429, `{"Retry-After":["30"]}`, 4, time.Hour},
		{429, `{"Retry-After":["7200"]}`, 4, 2 * time.Hour},
		{429, `{"Retry-After":["1000000"]}`, 1, 24 * time.Hour},
		{429, `{}`, 1, 20 * time.Minute},
		{429, `null`, 1, 20 * time.Minute},
		{500, `{"Retry-After":["7200"]}`, 1, 20 * time.Minute},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"status_code":%d,"header":%s,"body":"slow down"}`, tc.status, tc.header)
		}))
		a := account{id: "a", provider: "claude", authIndex: "i"}
		var now time.Time
		for range tc.fails {
			reading, err := fetchUsage(context.Background(), settings{key: "management", url: srv.URL}, a)
			now = time.Now()
			a.applyUsage(reading, err, now, interval)
		}
		srv.Close()
		if wait := a.usage.next.Sub(now); (wait-tc.want).Abs() > time.Second || a.usageDue(a.usage.next.Add(-time.Second), interval) || !a.usageDue(a.usage.next, interval) {
			t.Errorf("%d %s, failure %d: waits %v, want %v", tc.status, tc.header, tc.fails, wait, tc.want)
		}
		if a.clickDue(a.usage.next.Add(-time.Second)) || !a.clickDue(a.usage.next) {
			t.Errorf("%d %s: a click changed the retry time", tc.status, tc.header)
		}
	}
}

// Codex can refuse the second request, for the resets, after it answered the
// first one. The quota counts, and the account still waits.
func TestUsageHonorsRetryAfterOnResets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ URL string }
		json.NewDecoder(r.Body).Decode(&req)
		if req.URL == codexResetsURL {
			fmt.Fprint(w, `{"status_code":429,"header":{"Retry-After":["7200"]},"body":""}`)
			return
		}
		fmt.Fprint(w, `{"status_code":200,"body":"{\"rate_limit\":{\"secondary_window\":{\"used_percent\":25}},\"rate_limit_reset_credits\":{\"available_count\":1}}"}`)
	}))
	defer srv.Close()
	a := account{id: "a", provider: "codex", authIndex: "i"}
	reading, err := fetchUsage(context.Background(), settings{key: "management", url: srv.URL}, a)
	now := time.Now()
	a.applyUsage(reading, err, now, 10*time.Minute)
	if err != nil || a.week.used != 25 || a.usage.err != "" || a.resets.err != "The provider returned HTTP 429" {
		t.Fatalf("reading: %+v %v", a, err)
	}
	if wait := a.usage.next.Sub(now); (wait-2*time.Hour).Abs() > time.Second || a.clickDue(now.Add(119*time.Minute)) || !a.clickDue(now.Add(121*time.Minute)) {
		t.Errorf("waits %v, want 2 hours, also after a click", wait)
	}
}

// slept is the time after a computer slept for d. Its wall clock went on, and
// the clock Go compares times by stood still. A negative d sets the clock back.
func slept(now time.Time, d time.Duration) time.Time {
	*(*uint64)(unsafe.Pointer(&now)) += uint64(d/time.Second) << 30 // the seconds in the field time.Time calls wall
	return now
}

// A click checks an account that was read just before the computer went to
// sleep. It checks it once, also when the clock is set back right after it.
func TestRefreshAfterSleep(t *testing.T) {
	read := time.Now()
	seen := func(at time.Time) account {
		w := window{known: true, used: 10, observedAt: at, source: "provider"}
		return account{id: "a", provider: "claude", short: w, week: w, usage: usageState{last: at}}
	}
	clicked := slept(read.Add(30*time.Second), 8*time.Hour)
	if a := seen(read); !a.clickDue(clicked) || a.clickDue(read.Add(30*time.Second)) {
		t.Errorf("after 8 hours of sleep: %v, without sleep: %v", a.clickDue(clicked), a.clickDue(read.Add(30*time.Second)))
	}
	if seen(slept(clicked.Add(2*time.Second), -time.Hour)).clickDue(clicked) {
		t.Error("the click has the account checked again and again until the clock catches up")
	}
	a := seen(read)
	a.usage.next = read.Add(time.Hour)
	if !a.clickDue(clicked) {
		t.Error("a retry time from before the sleep still counts")
	}
}

// TestRefreshChecksNow clicks Refresh and does the worker's part by hand: the
// accounts it picks and the count the page follows have to agree.
func TestRefreshChecksNow(t *testing.T) {
	register(t, testConfig)
	stopPoller()
	now := time.Now()
	seen := func(ago time.Duration) window {
		return window{known: true, used: 10, observedAt: now.Add(-ago), source: "headers"}
	}
	resets := resetState{readAt: now}
	failed := func(retry time.Duration) usageState {
		return usageState{last: now.Add(-time.Hour), err: "HTTP 500", failures: 1, next: now.Add(retry)}
	}
	setSnapshot(now,
		account{id: "old", provider: "claude", week: seen(5 * time.Minute), short: seen(4 * time.Minute), resets: resets},
		account{id: "checked", provider: "codex", week: seen(2 * time.Minute), short: seen(2 * time.Minute), usage: usageState{last: now.Add(-2 * time.Minute)}, resets: resets},
		account{id: "retry over", provider: "claude", week: seen(time.Hour), short: seen(time.Hour), usage: failed(-time.Second), resets: resets},
		account{id: "new", provider: "claude", week: seen(30 * time.Second), short: seen(5 * time.Minute), resets: resets},
		account{id: "waits to retry", provider: "claude", week: seen(time.Hour), short: seen(time.Hour), usage: failed(time.Minute), resets: resets},
		account{id: "told to wait", provider: "codex", week: seen(5 * time.Minute), short: seen(5 * time.Minute), usage: usageState{last: now.Add(-5 * time.Minute), next: now.Add(time.Hour)}, resets: resets},
		account{id: "disabled", provider: "claude", disabled: true},
		account{id: "api key", provider: "claude", apiKey: true},
		account{id: "no quota", provider: "xai"},
	)
	st.Lock()
	st.stopped, st.lastErr = false, ""
	st.Unlock()
	// worker checks accounts until none is due, with 2 seconds between them.
	worker := func(from time.Time, answer func(id string) error) (checked []string) {
		t.Helper()
		for at := from; ; at = at.Add(2 * time.Second) {
			st.Lock()
			a, waiting := nextUsage(at)
			st.Unlock()
			if shown := manage(t, "GET", "ranking", at).Checking; shown != waiting {
				t.Errorf("the page is told %d accounts, the worker has %d", shown, waiting)
			}
			if a.id == "" {
				if waiting != 0 {
					t.Errorf("the page waits for %d accounts, and the worker has nothing to do", waiting)
				}
				return checked
			}
			checked = append(checked, fmt.Sprintf("%d %s", waiting, a.id))
			reading := account{short: window{known: true, used: 20, observedAt: at, source: "provider"}, week: window{known: true, used: 20, observedAt: at, source: "provider"}, resets: resetState{readAt: at}}
			st.Lock()
			a.applyUsage(reading, answer(a.id), at, st.cfg.usageRefresh)
			st.snap.accounts[a.id] = a
			st.Unlock()
		}
	}
	works := func(string) error { return nil }
	expect := func(what string, got []string, want string) {
		t.Helper()
		if s := strings.Join(got, ", "); s != want {
			t.Errorf("%s: checked %q, want %q", what, s, want)
		}
	}

	// Without a click only the account whose retry time is over is due.
	if s := manage(t, "GET", "ranking", now); s.Checking != 0 {
		t.Errorf("reading the page asked for %d checks", s.Checking)
	}
	if s := manage(t, "POST", "refresh", now); s.Checking != 3 || len(s.Providers) != 3 {
		t.Errorf("after the click: checking %d, %d providers", s.Checking, len(s.Providers))
	}
	expect("the click", worker(now, func(id string) error {
		if id == "checked" {
			return errors.New("HTTP 503")
		}
		return nil
	}), "3 old, 2 retry over, 1 checked")

	// However often someone clicks, an account is checked once a minute, and
	// one that failed keeps its retry time.
	for ago := time.Second; ago < 30*time.Second; ago += 5 * time.Second {
		manage(t, "POST", "refresh", now.Add(ago))
		expect(fmt.Sprintf("a click %v later", ago), worker(now.Add(ago), works), "")
	}
	setSnapshot(now.Add(90*time.Second), st.snap.accounts["old"], st.snap.accounts["checked"])
	manage(t, "POST", "refresh", now.Add(90*time.Second))
	expect("a click after a minute", worker(now.Add(90*time.Second), works), "1 old")

	// Whenever the worker would check nothing, the page has nothing to wait for.
	cold := account{id: "cold", provider: "claude"}
	click := func(at time.Time) int {
		t.Helper()
		n := manage(t, "POST", "refresh", at).Checking
		st.Lock()
		defer st.Unlock()
		a, waiting := nextUsage(at)
		if n != waiting || n == 0 != (a.id == "") {
			t.Errorf("the page is told %d accounts, the worker has %d and picks %q", n, waiting, a.id)
		}
		return n
	}
	setSnapshot(now, cold)
	if n := click(now); n != 1 {
		t.Errorf("an account without a reading: checking %d, want 1", n)
	}
	setSnapshot(now.Add(-3*time.Minute), cold)
	if n := click(now); n != 0 {
		t.Errorf("a stale account list: checking %d", n)
	}
	setSnapshot(now, cold)
	for what, set := range map[string]func(on bool){
		"a failing account list": func(on bool) {
			st.lastErr = map[bool]string{true: "HTTP 500"}[on]
		},
		"provider checks off": func(on bool) {
			st.cfg.usageRefresh = map[bool]time.Duration{false: 10 * time.Minute}[on]
		},
		"a stopped plugin": func(on bool) { st.stopped = on },
		"no account list yet": func(on bool) {
			st.snap = map[bool]*snapshot{false: historySnap(now, cold)}[on]
			if st.snap != nil {
				st.snap.order = []string{"cold"}
			}
		},
	} {
		for _, on := range []bool{true, false} {
			st.Lock()
			set(on)
			st.Unlock()
			if n := click(now); n == 0 != on {
				t.Errorf("%s, %v: checking %d", what, on, n)
			}
		}
	}

	// Checks that a click asked for are dropped after 2 minutes.
	setSnapshot(now.Add(2*time.Minute), account{id: "old", provider: "claude", week: seen(5 * time.Minute), short: seen(5 * time.Minute), resets: resets})
	manage(t, "POST", "refresh", now)
	for wait, want := range map[time.Duration]int{119 * time.Second: 1, 2 * time.Minute: 0} {
		if n := manage(t, "GET", "ranking", now.Add(wait)).Checking; n != want {
			t.Errorf("%v after the click: checking %d, want %d", wait, n, want)
		}
	}
}

// After a start the page waits for each account's first check, without a click.
// Header readings don't replace that check, because they lack the resets.
func TestFirstChecks(t *testing.T) {
	register(t, testConfig)
	stopPoller()
	now := time.Now()
	header := window{known: true, used: 10, observedAt: now, source: "headers"}
	setSnapshot(now,
		account{id: "headers", provider: "codex", week: header, short: header},
		account{id: "empty", provider: "claude"},
		account{id: "disabled", provider: "claude", disabled: true},
		account{id: "api key", provider: "claude", apiKey: true},
		account{id: "no quota", provider: "xai"},
	)
	st.Lock()
	st.stopped, st.lastErr = false, ""
	st.Unlock()
	var got []string
	step := func(at time.Time, err error) {
		t.Helper()
		shown := manage(t, "GET", "ranking", at).Checking
		st.Lock()
		defer st.Unlock()
		a, _ := nextUsage(at)
		got = append(got, fmt.Sprintf("%d %s", shown, a.id))
		if a.id == "" {
			return
		}
		a.applyUsage(account{resets: resetState{readAt: at}}, err, at, st.cfg.usageRefresh)
		st.snap.accounts[a.id] = a
	}
	step(now, nil)
	step(now.Add(2*time.Second), errors.New("HTTP 500")) // a failed check is a check too
	step(now.Add(4*time.Second), nil)
	// The next one is due 10 minutes later. Nobody has to wait for that.
	later := now.Add(10*time.Minute + time.Second)
	setSnapshot(later, st.snap.accounts["headers"])
	step(later, nil)
	if s := strings.Join(got, ", "); s != "2 headers, 1 empty, 0 , 0 headers" {
		t.Errorf("the page is told, and the worker picks: %q", s)
	}
}

// The running worker picks a click up within its 2 seconds between requests.
func TestRefreshReachesTheWorker(t *testing.T) {
	seen := time.Now().Add(-5 * time.Minute)
	core := startFakeCore(t, quotaFile("a", seen), func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status_code":200,"body":"{\"five_hour\":{\"utilization\":30},\"seven_day\":{\"utilization\":40}}"}`)
	})
	register(t, core.config())
	// The first check is for the resets, which headers don't have. Make its
	// reading 5 minutes old, too new for the worker to check again by itself.
	waitFor(t, "the first check", func() bool {
		st.Lock()
		defer st.Unlock()
		if st.snap == nil || st.snap.accounts["a"].usage.last.IsZero() {
			return false
		}
		a := st.snap.accounts["a"]
		a.week.observedAt, a.short.observedAt, a.usage.last = seen, seen, seen
		st.snap.accounts["a"] = a
		return true
	})
	if s := manage(t, "POST", "refresh", time.Now()); s.Checking != 1 {
		t.Fatalf("checking %d, want 1", s.Checking)
	}
	waitFor(t, "the check", func() bool { return manage(t, "GET", "ranking", time.Now()).Checking == 0 })
	if s := manage(t, "GET", "ranking", time.Now()); core.checks.Load() != 2 || s.Providers[0].Places[0].Week.UsedPercent != 40 {
		t.Errorf("%d checks, week %+v", core.checks.Load(), s.Providers[0].Places[0].Week)
	}
}

// The open page reads the rates every 10 seconds. They are the ranking's
// numbers, and however often they are read, no provider hears of it.
func TestRatesAskNoProvider(t *testing.T) {
	core := startFakeCore(t, quotaFile("a", time.Now()), func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status_code":200,"body":"{\"five_hour\":{\"utilization\":30},\"seven_day\":{\"utilization\":40}}"}`)
	})
	register(t, core.config())
	// Each account is checked once after a start.
	waitFor(t, "the first check", func() bool { return manage(t, "GET", "ranking", time.Now()).Checking == 0 && core.checks.Load() == 1 })
	now := time.Now()
	for i := range 360 {
		at := now.Add(time.Duration(i) * time.Second)
		body, _ := json.Marshal(map[string]any{"Method": "GET", "Path": "/v0/management/bestbefore/rates"})
		raw, err := handleManagement(body, at)
		if err != nil {
			t.Fatal(err)
		}
		var e struct {
			Result struct {
				StatusCode int
				Body       []byte
			}
		}
		if err := json.Unmarshal(raw, &e); err != nil || e.Result.StatusCode != 200 {
			t.Fatalf("rates: %v %s", err, raw)
		}
		want, _ := json.Marshal(rates(report(at)))
		if string(e.Result.Body) != string(want) || !strings.Contains(string(want), `"a":{"week":{`) || strings.Contains(string(want), "history") {
			t.Fatalf("rates %s, want %s", e.Result.Body, want)
		}
		st.Lock()
		a, waiting := nextUsage(at)
		st.Unlock()
		if a.id != "" || waiting != 0 {
			t.Fatalf("%v of reading rates has account %q checked, and %d wait", at.Sub(now), a.id, waiting)
		}
	}
	// The worker looks for work every 2 seconds. A round later there is still only the
	// check from the start.
	time.Sleep(2100 * time.Millisecond)
	if n := core.checks.Load(); n != 1 {
		t.Errorf("the provider was asked %d times, want 1", n)
	}
}

// While a page reads the rates, the core's account list is reread every 10
// seconds, and as often as before once it's closed.
func TestWatchedPollsSooner(t *testing.T) {
	now := time.Now()
	wait := func(refresh, ago time.Duration) time.Duration {
		st.Lock()
		st.watched = now.Add(-ago)
		st.Unlock()
		return pollWait(refresh, now)
	}
	for _, c := range []struct{ refresh, ago, want time.Duration }{
		{30 * time.Second, 0, 10 * time.Second},
		{30 * time.Second, 29 * time.Second, 10 * time.Second},
		{30 * time.Second, 30 * time.Second, 30 * time.Second},
		{time.Hour, 5 * time.Second, 10 * time.Second},
		{5 * time.Second, 0, 5 * time.Second},
	} {
		if got := wait(c.refresh, c.ago); got != c.want {
			t.Errorf("refresh_seconds %v, read %v ago: %v, want %v", c.refresh, c.ago, got, c.want)
		}
	}
	st.Lock()
	st.watched = time.Time{}
	st.Unlock()
	if got := pollWait(30*time.Second, now); got != 30*time.Second {
		t.Errorf("without a page: %v", got)
	}
}

func TestUsageDoesNotLiftClaudeRefusal(t *testing.T) {
	now := at("Dec 19 20:00")
	a := account{id: "a", provider: "claude", short: window{known: true, blocked: true, observedAt: now, resetAt: now.Add(time.Hour), source: "headers"}}
	reading, err := parseUsage("claude", []byte(`{"five_hour":{"utilization":50}}`), now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	a.merge(reading)
	if a.short.used != 50 || !a.short.blocked || a.short.source != "provider" {
		t.Fatalf("lost refusal or new use: %+v", a.short)
	}
	if w, _ := effective(a.short, now.Add(time.Hour)); w.blocked {
		t.Fatal("refusal outlived the reset")
	}
}

func TestUsageMergeKeepsGates(t *testing.T) {
	now := at("Dec 19 20:00")
	provider := account{id: "a", provider: "claude", short: window{known: true, used: 99, resetAt: now.Add(3 * time.Hour), length: shortLength, observedAt: now, source: "provider"}}
	header := account{id: "a", provider: "claude", observedAt: now.Add(time.Minute), short: window{known: true, missingUse: true, resetAt: now.Add(3 * time.Hour), length: shortLength, observedAt: now.Add(time.Minute), source: "headers"}}
	header.merge(provider)
	if p := rank(cands("a"), accounts(header), now.Add(2*time.Minute), defaults)[0]; p.Group != groupHeldBack {
		t.Fatalf("a header without utilization reopened a gated account: %+v", header.short)
	}

	f := authFile{ID: "b", Provider: "claude"}
	f.Quota.ObservedAt = now
	f.Quota.Signals = map[string]string{
		"anthropic-ratelimit-unified-status":         "rejected",
		"anthropic-ratelimit-unified-5h-utilization": "0.5",
		"anthropic-ratelimit-unified-5h-reset":       strconv.FormatInt(now.Add(time.Hour).Unix(), 10),
	}
	b := accountFrom(f)
	later := now.Add(2 * time.Hour)
	reading, err := parseUsage("claude", []byte(`{"five_hour":{"utilization":3,"resets_at":"`+later.Add(5*time.Hour).Format(time.RFC3339)+`"},"seven_day":{"utilization":20,"resets_at":"`+later.Add(72*time.Hour).Format(time.RFC3339)+`"}}`), later)
	if err != nil {
		t.Fatal(err)
	}
	b.merge(reading)
	if p := rank(cands("b"), accounts(b), later, defaults)[0]; p.Group != groupReady {
		t.Fatalf("a refusal outlived the reset after it: %+v", p)
	}
}

func TestUsageConfig(t *testing.T) {
	for raw, want := range map[string]time.Duration{"": 10 * time.Minute, "usage_refresh_seconds: 0": 0, "usage_refresh_seconds: 60": time.Minute, "usage_refresh_seconds: 86400": 24 * time.Hour} {
		s, err := parseConfig([]byte(raw))
		if err != nil || s.usageRefresh != want {
			t.Errorf("%q: %v %v", raw, s.usageRefresh, err)
		}
	}
	for _, raw := range []string{"usage_refresh_seconds: -1", "usage_refresh_seconds: 30", "usage_refresh_seconds: 86401"} {
		if _, err := parseConfig([]byte(raw)); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestProjectedSwitch(t *testing.T) {
	now := at("Dec 19 20:00")
	a := acct("a", 40, "Dec 22 20:00", 60, "Dec 19 23:00")
	a.week.length, a.short.length = weekLength, shortLength
	b := acct("b", 20, "Dec 24 20:00", 5, "Dec 19 20:30")
	cs := cands("a", "b")
	forecast := func() providerRanking {
		m := accounts(a, b)
		p := providerRanking{Places: rank(cs, m, now, defaults), Next: "a"}
		p.forecast(cs, m, nil, now, defaults)
		return p
	}
	p := forecast()
	if p.Switch == nil || p.Switch.Gate != 90 || p.Switch.To != "b" || !p.Switch.At.Equal(now.Add(time.Hour)) || p.Places[0].Week.Unused == nil || *p.Places[0].Week.Unused != 30 {
		t.Fatalf("gate forecast: %+v %+v", p.Switch, p.Places[0].Week)
	}
	a.short.used = 2
	p = forecast()
	if p.Switch == nil || p.Switch.Gate != 0 || p.Switch.To != "b" || !p.Switch.At.Equal(a.week.resetAt) {
		t.Fatalf("reset forecast: %+v", p.Switch)
	}
	b.week.resetAt = now.Add(24 * time.Hour)
	b.short.used = 99
	p = forecast()
	if p.Switch == nil || p.Switch.Account != "b" || !p.Switch.At.Equal(b.short.resetAt) {
		t.Fatalf("held account forecast: %+v", p.Switch)
	}
	w := windowView{Running: true, StartsAt: now.Add(-time.Minute), ResetsAt: now.Add(time.Hour), UsedPercent: 30}
	w.project(nil, now, 90, 5*time.Minute)
	if !w.GateAt.IsZero() || w.Unused != nil {
		t.Fatal("estimated with too little data")
	}
}

func TestWeeklyPaceFollowsRecentUse(t *testing.T) {
	now := at("Dec 19 20:00")
	// readings are evenly spaced over the last hours, oldest first.
	readings := func(hours float64, use ...float64) []sample {
		h := make([]sample, len(use))
		for i, u := range use {
			ago := time.Duration(hours * float64(time.Hour) * float64(len(use)-1-i) / float64(len(use)-1))
			h[i] = sample{at: now.Add(-ago), week: u, short: -1}
		}
		return h
	}
	for _, c := range []struct {
		name         string
		used         float64
		left         time.Duration
		h            []sample
		pace, unused float64
	}{
		{"no history uses the average since the week began", 48, 72 * time.Hour, nil, 0.5, 16},
		{"the last 24 hours, not the days before", 48, 72 * time.Hour, readings(48, 20, 30, 36, 42, 48), 0.5, 16},
		{"a day without use", 48, 72 * time.Hour, readings(24, 48, 48, 48), 0, 52},
		{"a burst today", 48, 72 * time.Hour, readings(24, 24, 24, 48), 1, 0},
		{"the last 3 hours when 3 are left", 46, 3 * time.Hour, readings(24, 30, 30, 30, 30, 30, 30, 30, 40, 46), 2, 48},
		{"at least the last hour", 46, 10 * time.Minute, readings(2, 40, 40, 40, 43, 46), 6, 53},
		{"too little of the span is covered", 48, 72 * time.Hour, readings(4, 28, 48), 0.5, 16},
		{"a reset inside the span starts it over", 10, 72 * time.Hour, readings(24, 90, 95, 2, 6, 10), 8.0 / 12, 42},
		{"unknown readings are skipped", 48, 72 * time.Hour, readings(24, 36, -1, 48), 0.5, 16},
		{"use that slips a point is not a negative pace", 47, 72 * time.Hour, readings(24, 48, 48, 47), 0, 53},
	} {
		w := windowView{Running: true, StartsAt: now.Add(c.left - weekLength), ResetsAt: now.Add(c.left), UsedPercent: c.used}
		w.project(c.h, now, 98, time.Hour)
		if w.Pace == nil || math.Abs(*w.Pace-c.pace) > 0.001 || *w.Unused != c.unused {
			t.Errorf("%s: pace %v, unused %v; want %v, %v", c.name, deref(w.Pace), deref(w.Unused), c.pace, c.unused)
		}
	}
	w := windowView{Running: true, StartsAt: now.Add(-96 * time.Hour), ResetsAt: now.Add(72 * time.Hour), UsedPercent: 48}
	w.project(readings(24, 24, 36, 48), now, 98, time.Hour)
	if !w.GateAt.Equal(now.Add(50 * time.Hour)) {
		t.Errorf("gate at %v, want 50 hours from now", w.GateAt)
	}
	young := windowView{Running: true, StartsAt: now.Add(-10 * time.Hour), ResetsAt: now.Add(158 * time.Hour), UsedPercent: 5}
	young.project(readings(24, 90, 95, 5), now, 98, time.Hour)
	if *young.Pace != 0.5 {
		t.Errorf("a week that began 10 hours ago has pace %v, want its own average", *young.Pace)
	}
}

func deref(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}
