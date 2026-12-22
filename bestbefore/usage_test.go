package main

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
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
			if _, err := parseUsage(p, []byte(body), now); err == nil {
				t.Errorf("accepted %s: %s", p, body)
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
	for raw, want := range map[string]time.Duration{"": 5 * time.Minute, "usage_refresh_seconds: 0": 0, "usage_refresh_seconds: 600": 10 * time.Minute} {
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
