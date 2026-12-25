package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
	"testing"
	"time"
)

const testOrg = "0b9f1c52-6a0e-4a7e-9a51-0c6f5f3f7a11"

// resetProvider is a core whose api-call route plays Claude or Codex with one
// account that has banked resets.
type resetProvider struct {
	*httptest.Server
	sync.Mutex
	provider string
	left     int
	expires  time.Time
	used     float64       // weekly percent
	week     time.Duration // until the weekly reset
	answers  []string      // to the requests to use a reset, "" for HTTP 500; then it works
	spends   bool          // a failed answer uses the reset all the same
	noWeek   bool          // Codex leaves out the weekly window
	sent     []map[string]string
	urls     []string
	reads    int
	cleared  []string // accounts whose cooldown was cleared
}

func startResetProvider(t *testing.T, provider string) *resetProvider {
	t.Helper()
	p := &resetProvider{provider: provider, left: 1, expires: time.Now().Add(5 * time.Minute).Truncate(time.Second), used: 100, week: 5 * 24 * time.Hour}
	p.Server = httptest.NewServer(http.HandlerFunc(p.serve))
	t.Cleanup(p.Close)
	return p
}

func (p *resetProvider) serve(w http.ResponseWriter, r *http.Request) {
	p.Lock()
	defer p.Unlock()
	var req struct {
		Index  string `json:"auth_index"`
		Method string
		URL    string
		Data   string
	}
	json.NewDecoder(r.Body).Decode(&req)
	switch path.Base(r.URL.Path) {
	case "auth-files":
		fmt.Fprintf(w, `{"files":[{"id":"a","label":"alex","provider":%q,"auth_index":"i"}]}`, p.provider)
		return
	case "reset-quota":
		p.cleared = append(p.cleared, req.Index)
		return
	case "api-call":
	default:
		fmt.Fprint(w, `{}`)
		return
	}
	status, body := 200, ""
	resetAt := time.Now().Add(p.week)
	switch {
	case req.Method == "POST":
		var data map[string]string
		json.Unmarshal([]byte(req.Data), &data)
		p.sent, p.urls = append(p.sent, data), append(p.urls, req.URL)
		body = map[string]string{"claude": `{"result":"reset"}`, "codex": `{"code":"reset","windows_reset":2}`}[p.provider]
		worked := true
		if len(p.answers) > 0 {
			body, p.answers = p.answers[0], p.answers[1:]
			if worked = p.spends; body == "" {
				status = 500
			}
		}
		if worked {
			p.left, p.used = p.left-1, 0
		}
	case req.URL == claudeUsageURL:
		p.reads++
		body = fmt.Sprintf(`{"five_hour":{"utilization":10},"seven_day":{"utilization":%v,"resets_at":%q},"cedar_ember":{"eligible":true,"grants":[{"id":"g1","label":"Full","resets_left":%d,"ends_at":%q,"clears":["seven_day"],"usable_now":true}]}}`,
			p.used, resetAt.Format(time.RFC3339), p.left, p.expires.Format(time.RFC3339))
	case req.URL == claudeProfileURL:
		body = `{"organization":{"uuid":"` + testOrg + `"}}`
	case req.URL == codexUsageURL:
		p.reads++
		body = fmt.Sprintf(`{"rate_limit":{"secondary_window":{"used_percent":%v,"limit_window_seconds":604800,"reset_at":%d}},"rate_limit_reset_credits":{"available_count":%d}}`, p.used, resetAt.Unix(), p.left)
		if p.noWeek {
			body = strings.Replace(body, "604800", "18000", 1)
		}
	case req.URL == codexResetsURL:
		var credits []string
		for i := range p.left {
			credits = append(credits, fmt.Sprintf(`{"id":"c%d","reset_type":"codex_rate_limits","status":"available","expires_at":%q}`, i, p.expires.Format(time.RFC3339)))
		}
		body = `{"credits":[` + strings.Join(credits, ",") + `]}`
	default:
		status = 404
	}
	json.NewEncoder(w).Encode(map[string]any{"status_code": status, "body": body})
}

// read loads the account the way the poller and the worker do, without them.
func (p *resetProvider) read(t *testing.T, autoUse bool) settings {
	t.Helper()
	s := settings{url: p.URL, key: "k", refresh: time.Minute, usageRefresh: 10 * time.Minute, rules: defaults, autoUse: autoUse}
	t.Cleanup(func() {
		st.Lock()
		st.cfg, st.snap, st.autoUses, st.autoResults, st.history, st.historyNew, st.stopped = settings{}, nil, nil, nil, nil, nil, false
		st.Unlock()
	})
	st.Lock()
	st.cfg, st.snap, st.lastErr, st.stopped, st.autoUses, st.autoResults = s, nil, "", false, nil, nil
	st.Unlock()
	if !pollOnce(context.Background(), s) {
		t.Fatal("couldn't read the accounts")
	}
	st.Lock()
	a := st.snap.accounts["a"]
	st.Unlock()
	reading, err := fetchUsage(context.Background(), s, a)
	st.Lock()
	keepUsage(s, a, reading, err)
	st.Unlock()
	return s
}

// try does what the worker does at now, and reports whether a reset was due.
func try(s settings, now time.Time) bool {
	st.Lock()
	a, r, ok := nextAutoUse(now)
	st.Unlock()
	if ok {
		useReset(context.Background(), s, a, r)
	}
	return ok
}

func results() []autoResult {
	st.Lock()
	defer st.Unlock()
	return st.autoResults
}

func TestAutoUse(t *testing.T) {
	for provider, want := range map[string]struct {
		url  string
		data map[string]string
	}{
		"claude": {"https://api.anthropic.com/api/organizations/" + testOrg + "/reset_rate_limits", map[string]string{"program": "cedar_ember", "grant_id": "g1"}},
		"codex":  {"https://chatgpt.com/backend-api/wham/rate-limit-reset-credits/consume", map[string]string{"credit_id": "c0"}},
	} {
		t.Run(provider, func(t *testing.T) {
			p := startResetProvider(t, provider)
			s := p.read(t, true)
			if try(s, p.expires.Add(-autoUseLead-time.Second)) {
				t.Fatal("tried more than 10 minutes before the expiry")
			}
			if !try(s, time.Now()) || len(p.sent) != 1 || p.urls[0] != want.url {
				t.Fatalf("sent %v to %v", p.sent, p.urls)
			}
			for k, v := range want.data {
				if p.sent[0][k] != v {
					t.Errorf("%s is %q, want %q", k, p.sent[0][k], v)
				}
			}
			if id := p.sent[0]["request_id"] + p.sent[0]["redeem_request_id"]; !claudeOrgID.MatchString(id) {
				t.Errorf("request ID %q is not a UUID", id)
			}
			if r := results(); len(r) != 1 || r[0].Outcome != autoUsed || r[0].Label != "alex" {
				t.Errorf("results %+v", r)
			}
			if len(p.cleared) != 1 || p.cleared[0] != "i" {
				t.Errorf("cleared cooldowns %v", p.cleared)
			}
			st.Lock()
			due := st.snap.accounts["a"].usageDue(time.Now(), s.usageRefresh)
			st.Unlock()
			if !due {
				t.Error("the refilled account isn't read again")
			}
			if try(s, time.Now()) || try(s, p.expires.Add(time.Second)) || len(results()) != 1 {
				t.Errorf("went on after the reset was used: %+v", results())
			}
		})
	}
}

// The worker does it by itself, and only with the setting on.
func TestAutoUseSetting(t *testing.T) {
	p := startResetProvider(t, "claude")
	s := p.read(t, false)
	if try(s, time.Now()) || len(p.sent) != 0 {
		t.Fatal("used a reset with the setting off")
	}
	register(t, "management_url: "+p.URL+"\nmanagement_key: k\nauto_use_resets: true\n")
	waitFor(t, "the reset to be used", func() bool { return len(results()) == 1 })
	s2 := manage(t, "GET", "ranking", time.Now())
	if len(s2.AutoResults) != 1 || s2.AutoResults[0].Outcome != autoUsed || s2.Rules["auto_use_resets"] != true {
		t.Errorf("ranking says %+v", s2.AutoResults)
	}
	if _, err := parseConfig([]byte("auto_use_resets: true\nusage_refresh_seconds: 0")); err == nil {
		t.Error("accepted auto_use_resets without provider checks")
	}
}

// After an unclear answer the next try reads the account first. If the reset
// is still there it repeats the same request, and if not it sends nothing.
func TestAutoUseRetries(t *testing.T) {
	for _, spends := range []bool{false, true} {
		t.Run(fmt.Sprintf("spends=%v", spends), func(t *testing.T) {
			p := startResetProvider(t, "claude")
			p.answers, p.spends = []string{""}, spends
			s := p.read(t, true)
			try(s, time.Now())
			if len(p.sent) != 1 || len(results()) != 0 {
				t.Fatalf("first try: %v %+v", p.sent, results())
			}
			if try(s, time.Now().Add(autoUseRetry/2)) {
				t.Fatal("tried again too soon")
			}
			try(s, time.Now().Add(autoUseRetry+time.Second))
			try(s, time.Now().Add(2*autoUseRetry+2*time.Second))
			r := results()
			if spends {
				if len(p.sent) != 1 || len(r) != 1 || r[0].Outcome != autoUnsure {
					t.Fatalf("sent %d times, results %+v", len(p.sent), r)
				}
				return
			}
			if len(p.sent) != 2 || p.sent[0]["request_id"] != p.sent[1]["request_id"] || len(r) != 1 || r[0].Outcome != autoUsed {
				t.Fatalf("sent %v, results %+v", p.sent, r)
			}
		})
	}
}

// A clear no is tried again until the reset expires, and then its reason stays.
func TestAutoUseRefused(t *testing.T) {
	p := startResetProvider(t, "claude")
	p.answers = []string{`{"result":"cooldown"}`}
	s := p.read(t, true)
	try(s, time.Now())
	st.Lock()
	settleAutoUses(p.expires)
	st.Unlock()
	if r := results(); len(r) != 1 || r[0].Outcome != autoLost || !strings.Contains(r[0].Note, "more time between") {
		t.Errorf("results %+v", r)
	}
}

// With two Codex resets expiring together, the second would only throw away
// the week the first one started.
func TestAutoUseSpendsOneCodexReset(t *testing.T) {
	p := startResetProvider(t, "codex")
	p.left, p.week = 2, 4*24*time.Hour
	s := p.read(t, true)
	try(s, time.Now())
	p.Lock()
	p.week = weekLength - time.Minute
	p.Unlock()
	try(s, time.Now())
	if len(p.sent) != 1 {
		t.Errorf("sent %v", p.sent)
	}
}

// The account is read again before a reset is used, so an old reading can't
// spend one that is gone or no longer worth it.
func TestAutoUseReadsFirst(t *testing.T) {
	for name, change := range map[string]func(p *resetProvider){
		"used by hand":     func(p *resetProvider) { p.left = 0 },
		"not worth it now": func(p *resetProvider) { p.used, p.week = 5, 48*time.Hour },
		"no weekly use":    func(p *resetProvider) { p.noWeek = true },
	} {
		t.Run(name, func(t *testing.T) {
			p := startResetProvider(t, "codex")
			s := p.read(t, true)
			p.Lock()
			change(p)
			p.Unlock()
			if !try(s, time.Now()) || len(p.sent) != 0 {
				t.Errorf("sent %v", p.sent)
			}
		})
	}
}

// Two resets of one Claude grant are tried one after the other. A failed try
// holds back the second too, and that one waits for a new count.
func TestAutoUseOneOfAGrantAtATime(t *testing.T) {
	p := startResetProvider(t, "claude")
	p.left, p.answers = 2, []string{""}
	s := p.read(t, true)
	try(s, time.Now())
	if try(s, time.Now().Add(2*time.Second)) || len(p.sent) != 1 {
		t.Fatalf("didn't wait after a failed try: %v", p.sent)
	}
	try(s, time.Now().Add(autoUseRetry+time.Second))
	try(s, time.Now().Add(autoUseRetry+3*time.Second))
	if r := results(); len(p.sent) != 3 || p.left != 0 || len(r) != 2 || p.sent[0]["request_id"] != p.sent[1]["request_id"] || p.sent[1]["request_id"] == p.sent[2]["request_id"] {
		t.Errorf("%d left, sent %v, results %+v", p.left, p.sent, r)
	}
}

// Use outside the proxy can make a held reset worth using, so a held one is
// checked again, but not at every turn.
func TestAutoUseRechecksHeld(t *testing.T) {
	p := startResetProvider(t, "codex")
	p.used, p.week = 5, 48*time.Hour
	s := p.read(t, true)
	p.used, p.week = 100, 5*24*time.Hour
	if try(s, time.Now()) {
		t.Fatal("checked a held reset again right after a reading")
	}
	st.Lock()
	a := st.snap.accounts["a"]
	a.usage.last = a.usage.last.Add(-heldRecheck)
	a.week.observedAt = a.usage.last
	st.snap.accounts["a"] = a
	st.Unlock()
	if !try(s, time.Now()) || len(p.sent) != 1 {
		t.Errorf("sent %v", p.sent)
	}
}

func TestHoldReset(t *testing.T) {
	now := at("Dec 23 12:00")
	with := func(provider string, used, days float64) account {
		a := weekOf("a", provider, used, "Dec 25 12:00")
		a.week.resetAt = now.Add(time.Duration(days * 24 * float64(time.Hour)))
		return a
	}
	limitOnly := bankedReset{weekly: true, needsLimit: true}
	unknown := with("codex", 50, 2)
	unknown.week.missingUse = true
	paused := with("claude", 50, 2)
	paused.usage.told = now.Add(time.Minute)
	for _, c := range []struct {
		name string
		a    account
		r    bankedReset
		held bool
	}{
		{"codex, 10% used, 2 days left", with("codex", 10, 2), full("Dec 23 12:05"), true},
		{"codex, used up, 5 days left", with("codex", 100, 5), full("Dec 23 12:05"), false},
		{"codex, at the gate", with("codex", 98, 1), full("Dec 23 12:05"), false},
		{"codex, week over", with("codex", 100, -1), full("Dec 23 12:05"), true},
		{"codex, use unknown", unknown, full("Dec 23 12:05"), true},
		{"claude never loses quota", with("claude", 10, 2), full("Dec 23 12:05"), false},
		{"claude, only at a limit", with("claude", 60, 2), limitOnly, true},
		{"claude, at the limit", with("claude", 100, 2), limitOnly, false},
		{"claude, a model's own limit isn't known here", with("claude", 60, 2), bankedReset{needsLimit: true}, false},
		{"told to wait", paused, full("Dec 23 12:05"), true},
	} {
		if why := holdReset(c.a, c.r, now, 98); (why != "") != c.held {
			t.Errorf("%s: %q", c.name, why)
		}
	}
}

// Resets without an ID or an expiry, and unknown kinds, are left alone.
func TestAutoUsable(t *testing.T) {
	soon := at("Dec 23 12:05")
	for _, c := range []struct {
		provider string
		r        bankedReset
		want     bool
	}{
		{"claude", bankedReset{id: "g1", expiresAt: soon}, true},
		{"claude", bankedReset{id: "../g", expiresAt: soon}, false},
		{"claude", bankedReset{id: "g1"}, false},
		{"codex", bankedReset{id: "c", expiresAt: soon, weekly: true}, true},
		{"codex", bankedReset{id: "c", expiresAt: soon}, false},
		{"codex", bankedReset{expiresAt: soon, weekly: true}, false},
	} {
		if got := c.r.autoUsable(c.provider); got != c.want {
			t.Errorf("%s %+v: %v", c.provider, c.r, got)
		}
	}
}
