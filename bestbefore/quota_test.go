package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// authFilesJSON has the shape of /v8/management/credentials, with quota
// signals copied from a real core on Dec 19, 2026.
const authFilesJSON = `{"files": [
  {"id": "claude-2.json", "provider": "claude", "email": "two@example.com", "name": "claude-2.json", "priority": 30,
   "quota": {"observed_at": "2026-12-19T20:12:22.904557+05:30", "signals": {
     "Anthropic-Ratelimit-Unified-5h-Reset": "1797705600", "Anthropic-Ratelimit-Unified-5h-Status": "allowed_warning",
     "Anthropic-Ratelimit-Unified-5h-Surpassed-Threshold": "0.9", "Anthropic-Ratelimit-Unified-5h-Utilization": "0.99",
     "Anthropic-Ratelimit-Unified-7d-Reset": "1797850800", "Anthropic-Ratelimit-Unified-7d-Status": "allowed",
     "Anthropic-Ratelimit-Unified-7d-Utilization": "0.4", "Anthropic-Ratelimit-Unified-Reset": "1797705600"}}},
  {"id": "codex-1.json", "type": "codex", "label": "Codex Plus", "priority": 10,
   "quota": {"observed_at": "2026-12-19T20:10:18.597344+05:30", "signals": {
     "X-Codex-Primary-Over-Secondary-Limit-Percent": "0", "X-Codex-Primary-Reset-After-Seconds": "15031",
     "X-Codex-Primary-Reset-At": "1797706242", "X-Codex-Primary-Used-Percent": "5", "X-Codex-Primary-Window-Minutes": "300",
     "X-Codex-Secondary-Reset-After-Seconds": "365827", "X-Codex-Secondary-Reset-At": "1798057038",
     "X-Codex-Secondary-Used-Percent": "25", "X-Codex-Secondary-Window-Minutes": "10080"}}},
  {"id": "codex-2.json", "provider": "codex", "name": "codex-2.json", "unavailable": true, "quota": {"signals": {}}},
  {"id": "global-0", "provider": "minimax", "name": "minimax-token-plan.json", "disabled": true},
  {"id": "", "provider": "claude"}
]}`

func TestParseAuthFiles(t *testing.T) {
	now := at("Dec 19 20:15")
	snap, err := parseAuthFiles([]byte(authFilesJSON), now)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(snap.order, " "); got != "claude-2.json codex-1.json codex-2.json global-0" {
		t.Fatalf("order = %s", got)
	}

	c := snap.accounts["claude-2.json"]
	if c.label != "two@example.com" || c.priority != 30 || !c.hasData() {
		t.Errorf("claude account: %+v", c)
	}
	if !c.short.resetAt.Equal(at("Dec 20 00:10")) || c.short.used != 99 || c.short.blocked {
		t.Errorf("claude 5-hour window: %+v", c.short)
	}
	if !c.week.resetAt.Equal(at("Dec 21 16:30")) || c.week.used != 40 || c.week.length != weekLength || c.short.length != shortLength {
		t.Errorf("claude weekly window: %+v", c.week)
	}

	x := snap.accounts["codex-1.json"]
	if x.provider != "codex" || x.label != "Codex Plus" {
		t.Errorf("codex provider falls back to type, label to label: %+v", x)
	}
	if x.short.used != 5 || x.short.resetAt.Unix() != 1797706242 || x.short.length != 300*time.Minute {
		t.Errorf("codex 300-minute window is the 5-hour one: %+v", x.short)
	}
	if x.week.used != 25 || x.week.resetAt.Unix() != 1798057038 || x.week.length != 10080*time.Minute {
		t.Errorf("codex 10080-minute window is the weekly one: %+v", x.week)
	}

	if y := snap.accounts["codex-2.json"]; y.hasData() || !y.unavailable {
		t.Errorf("codex-2: %+v", y)
	}
	if m := snap.accounts["global-0"]; m.hasData() || !m.disabled || m.label != "minimax-token-plan.json" {
		t.Errorf("minimax: %+v", m)
	}
}

func TestReadClaudeRejected(t *testing.T) {
	a := accountFrom(authFile{ID: "x", Provider: "claude"})
	if a.hasData() {
		t.Fatal("no signals, no data")
	}
	f := authFile{ID: "x", Provider: "claude"}
	f.Quota.Signals = map[string]string{
		"anthropic-ratelimit-unified-7d-status": "rejected",
		"anthropic-ratelimit-unified-7d-reset":  "1797850800",
		"anthropic-ratelimit-unified-status":    "rejected",
	}
	a = accountFrom(f)
	if !a.week.known || !a.week.blocked || !a.blocked || a.short.known {
		t.Errorf("rejected weekly window: %+v", a)
	}
}

func TestReadCodexFallbacks(t *testing.T) {
	f := authFile{ID: "x", Provider: "codex"}
	f.Quota.ObservedAt = at("Dec 19 20:00")
	f.Quota.Signals = map[string]string{
		// No window minutes: primary is the 5-hour window, secondary the week.
		"X-Codex-Primary-Used-Percent":          "40",
		"X-Codex-Primary-Reset-After-Seconds":   "3600",
		"X-Codex-Secondary-Used-Percent":        "10",
		"X-Codex-Secondary-Reset-After-Seconds": "86400",
		"X-Codex-Limit-Reached":                 "true",
	}
	a := accountFrom(f)
	if !a.short.resetAt.Equal(at("Dec 19 21:00")) || a.short.used != 40 || a.short.length != shortLength {
		t.Errorf("primary from reset-after-seconds: %+v", a.short)
	}
	if !a.week.resetAt.Equal(at("Dec 20 20:00")) || a.week.used != 10 || a.week.length != weekLength {
		t.Errorf("secondary from reset-after-seconds: %+v", a.week)
	}
	if !a.blocked {
		t.Error("x-codex-limit-reached: true marks the account refused")
	}
}

// A Codex plan with only a 30-day limit sends that as the primary window and
// an empty secondary one of 0 minutes. Neither is the 5-hour or weekly limit.
func monthlyCodex(id string) account {
	f := authFile{ID: id, Provider: "codex"}
	f.Quota.ObservedAt = at("Dec 1 11:00")
	f.Quota.Signals = map[string]string{
		"X-Codex-Primary-Used-Percent":          "0",
		"X-Codex-Primary-Window-Minutes":        "43200",
		"X-Codex-Primary-Reset-After-Seconds":   "2592000",
		"X-Codex-Secondary-Used-Percent":        "0",
		"X-Codex-Secondary-Window-Minutes":      "0",
		"X-Codex-Secondary-Reset-After-Seconds": "0",
	}
	return accountFrom(f)
}

func TestReadCodexWithoutWeeklyLimit(t *testing.T) {
	if a := monthlyCodex("x"); a.hasData() {
		t.Errorf("a 30-day and an empty window: want no reading, got 5-hour %+v, week %+v", a.short, a.week)
	}
	f := authFile{ID: "x", Provider: "codex"}
	f.Quota.Signals = map[string]string{
		"X-Codex-Primary-Used-Percent": "0", "X-Codex-Primary-Window-Minutes": "0",
		"X-Codex-Secondary-Used-Percent": "25", "X-Codex-Secondary-Window-Minutes": "10080",
	}
	if a := accountFrom(f); a.short.known || !a.week.known || a.week.used != 25 {
		t.Errorf("an empty 5-hour window next to a real week: got 5-hour %+v, week %+v", a.short, a.week)
	}
}

func TestFetch(t *testing.T) {
	var gotAuth string
	var gotPaths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPaths = append(gotPaths, r.URL.Path)
		if gotAuth != "Bearer right" {
			http.Error(w, `{"error":"invalid management key"}`, http.StatusUnauthorized)
			return
		}
		w.Write([]byte(authFilesJSON))
	}))
	defer srv.Close()

	keyFile := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(keyFile, []byte("right\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := settings{url: srv.URL, keyFile: keyFile}
	snap, err := fetch(context.Background(), s, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// The credentials body has no routing key, so the config read finds the defaults.
	if strings.Join(gotPaths, " ") != "/v8/management/credentials /v8/management/config" || len(snap.accounts) != 4 || !snap.routing.read {
		t.Errorf("paths %v, %d accounts, routing %+v", gotPaths, len(snap.accounts), snap.routing)
	}

	s = settings{url: srv.URL, key: "wrong"}
	if _, err := fetch(context.Background(), s, time.Now()); err == nil || !strings.Contains(err.Error(), "refused the key (HTTP 401)") {
		t.Errorf("wrong key: %v", err)
	}
	if _, err := fetch(context.Background(), settings{url: srv.URL}, time.Now()); err == nil || !strings.Contains(err.Error(), "management_key") {
		t.Errorf("no key: %v", err)
	}
	if _, err := fetch(context.Background(), settings{url: srv.URL, keyFile: keyFile + ".missing"}, time.Now()); err == nil {
		t.Error("missing key file")
	}
}
