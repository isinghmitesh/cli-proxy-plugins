package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const wait = 3 * time.Minute

func reset(t *testing.T) {
	t.Helper()
	clear := func() {
		st.Lock()
		st.cfg, st.accounts, st.order, st.requests = settings{wait: wait}, map[string]*tracked{}, nil, map[string]request{}
		st.fetchedAt, st.lastErr, st.histErr = time.Time{}, nil, ""
		st.Unlock()
	}
	clear()
	t.Cleanup(clear)
}

func TestPlan(t *testing.T) {
	now := time.Date(2026, 12, 28, 15, 0, 0, 0, time.UTC)
	ends := func(d time.Duration, used float64) window {
		return window{known: true, used: used, resetAt: now.Add(d), observedAt: now.Add(-time.Hour)}
	}
	for name, c := range map[string]struct {
		t     tracked
		busy  bool
		state state
		at    time.Duration
		check bool
	}{
		"switched off":               {t: tracked{account: account{disabled: true}, short: ends(-time.Hour, 5)}, state: stateOff},
		"never read":                 {t: tracked{}, state: stateUnknown, check: true},
		"window running":             {t: tracked{short: ends(time.Hour, 5)}, state: stateRunning, at: time.Hour + wait},
		"running, week used up":      {t: tracked{short: ends(time.Hour, 5), week: ends(48*time.Hour, 100)}, state: stateRunning, at: 48*time.Hour + wait},
		"just ended":                 {t: tracked{short: ends(-time.Minute, 5)}, state: stateWaiting, at: 2 * time.Minute},
		"ended, used since":          {t: tracked{short: ends(-time.Hour, 5), lastUse: now.Add(-time.Minute)}, state: stateWaiting, at: 2 * time.Minute},
		"ended, computer just awake": {t: tracked{short: ends(-time.Hour, 5), quietFrom: now}, state: stateWaiting, at: wait},
		"ended, request running":     {t: tracked{short: ends(-time.Hour, 5)}, busy: true, state: stateBusy},
		"ended and unused":           {t: tracked{short: ends(-wait, 5), lastUse: now.Add(-time.Hour)}, state: stateDue, check: true},
		"no window since long":       {t: tracked{short: window{known: true}, lastUse: now.Add(-time.Hour)}, state: stateDue, check: true},
		"week used up":               {t: tracked{short: ends(-time.Hour, 5), week: ends(48*time.Hour, 100), checkedAt: now.Add(-time.Minute)}, state: stateWeek, at: 48*time.Hour + wait},
		"week used up, look again":   {t: tracked{short: ends(-time.Hour, 5), week: ends(48*time.Hour, 100), checkedAt: now.Add(-time.Hour)}, state: stateWeek, at: 48*time.Hour + wait, check: true},
		"week just reset":            {t: tracked{short: ends(-time.Hour, 5), week: ends(-time.Minute, 100)}, state: stateWaiting, at: 2 * time.Minute},
		"no 5-hour limit":            {t: tracked{noShort: true, checkedAt: now}, state: stateNoLimit, at: planRecheck},
		"failed":                     {t: tracked{short: ends(-time.Hour, 5), retryAt: now.Add(time.Minute)}, state: stateRetry, at: time.Minute},
		"failed, but used since":     {t: tracked{short: ends(time.Hour, 5), retryAt: now.Add(time.Minute)}, state: stateRunning, at: time.Hour + wait},
	} {
		p := c.t.plan(now, wait, c.busy)
		if p.State != c.state || p.check != c.check || c.at != 0 && !p.At.Equal(now.Add(c.at)) {
			t.Errorf("%s: got %s, check %v, at %s; want %s, %v, %s", name, p.State, p.check, p.At.Sub(now), c.state, c.check, c.at)
		}
	}
}

func TestParseUsage(t *testing.T) {
	now := time.Date(2026, 12, 28, 15, 0, 0, 0, time.UTC)
	in := func(d time.Duration) int64 { return now.Add(d).Unix() }
	for name, c := range map[string]struct {
		provider, body string
		known, running bool
		week, refused  bool
		fails          bool
	}{
		"claude running":       {provider: "claude", body: `{"five_hour":{"utilization":3,"resets_at":"2026-12-28T19:00:00.5+00:00"},"seven_day":{"utilization":27,"resets_at":"2026-12-30T00:00:00Z"}}`, known: true, running: true, week: true},
		"claude idle":          {provider: "claude", body: `{"five_hour":{"utilization":0,"resets_at":null},"seven_day":{"utilization":27,"resets_at":"2026-12-30T00:00:00Z"}}`, known: true, week: true},
		"claude idle, null":    {provider: "claude", body: `{"five_hour":null,"seven_day":null}`, known: true, week: true},
		"claude without quota": {provider: "claude", body: `{"error":"x"}`, fails: true},
		"codex running":        {provider: "codex", body: fmt.Sprintf(`{"rate_limit":{"allowed":true,"primary_window":{"used_percent":4,"limit_window_seconds":18000,"reset_at":%d},"secondary_window":{"used_percent":9,"limit_window_seconds":604800,"reset_at":%d}}}`, in(time.Hour), in(50*time.Hour)), known: true, running: true, week: true},
		"codex barely used":    {provider: "codex", body: fmt.Sprintf(`{"rate_limit":{"primary_window":{"used_percent":0,"limit_window_seconds":18000,"reset_at":%d}}}`, in(4*time.Hour)), known: true, running: true},
		"codex idle":           {provider: "codex", body: fmt.Sprintf(`{"rate_limit":{"primary_window":{"used_percent":0,"limit_window_seconds":18000,"reset_after_seconds":18000,"reset_at":%d}}}`, in(5*time.Hour)), known: true},
		"codex free plan":      {provider: "codex", body: fmt.Sprintf(`{"rate_limit":{"primary_window":{"used_percent":0,"limit_window_seconds":2592000,"reset_at":%d},"secondary_window":null}}`, in(99*time.Hour))},
		"codex at its limit":   {provider: "codex", body: fmt.Sprintf(`{"rate_limit":{"limit_reached":true,"primary_window":{"used_percent":100,"limit_window_seconds":18000,"reset_at":%d}}}`, in(time.Hour)), known: true, running: true, refused: true},
	} {
		r, err := parseUsage(c.provider, []byte(c.body), now)
		if (err != nil) != c.fails || r.short.known != c.known || r.short.running(now) != c.running || r.week.known != c.week || r.refused != c.refused {
			t.Errorf("%s: %+v, %v", name, r, err)
		}
	}
}

func TestReadHeaders(t *testing.T) {
	now := time.Unix(1798460000, 0)
	r := readHeaders("claude", map[string]string{
		"Anthropic-Ratelimit-Unified-5h-Reset": "1798472400", "Anthropic-Ratelimit-Unified-5h-Utilization": "0.25",
		"Anthropic-Ratelimit-Unified-7d-Reset": "1798858800", "Anthropic-Ratelimit-Unified-7d-Status": "rejected"}, now)
	if !r.short.running(now) || r.short.used != 25 || !r.week.usedUp(now) {
		t.Errorf("claude: %+v", r)
	}
	r = readHeaders("codex", map[string]string{
		"X-Codex-Primary-Used-Percent": "12", "X-Codex-Primary-Window-Minutes": "10080", "X-Codex-Primary-Reset-At": "1798858800",
		"X-Codex-Secondary-Used-Percent": "0", "X-Codex-Secondary-Window-Minutes": "0", "X-Codex-Secondary-Reset-At": "1798472400"}, now)
	if r.short.known || !r.week.running(now) || r.week.used != 12 {
		t.Errorf("codex with only a week: %+v", r)
	}
	if r = readHeaders("claude", nil, now); r.short.known || r.week.known {
		t.Errorf("no headers: %+v", r)
	}
}

func TestCodexCompleted(t *testing.T) {
	if err := codexCompleted("event: x\ndata: {\"type\":\"response.created\"}\n\ndata: {\"type\":\"response.completed\"}\n"); err != nil {
		t.Error(err)
	}
	if err := codexCompleted(`data: {"type":"response.failed","response":{"error":{"message":"no such model"}}}`); err == nil || !strings.Contains(err.Error(), "no such model") {
		t.Errorf("a failed response: %v", err)
	}
	if codexCompleted("") == nil {
		t.Error("an empty stream passed")
	}
}

// core plays the core's management API and both providers behind it.
type core struct {
	sync.Mutex
	*httptest.Server
	files    []map[string]any
	windows  map[string]time.Time // end of each account's 5-hour window, by auth_index
	calls    []string             // "check a", "message a"
	status   int                  // of the answer to a message
	onCheck  func()
	messages []string
	tooSmall bool // no message starts a window
}

func newCore(t *testing.T) (*core, settings) {
	c := &core{windows: map[string]time.Time{}, status: 200}
	c.Server = httptest.NewServer(http.HandlerFunc(c.serve))
	t.Cleanup(c.Close)
	s, err := parseConfig([]byte("management_key: k\nmanagement_url: " + c.URL + "\nhistory_file: " + filepath.ToSlash(filepath.Join(t.TempDir(), "h.db"))))
	if err != nil {
		t.Fatal(err)
	}
	st.Lock()
	st.cfg = s
	st.Unlock()
	return c, s
}

func (c *core) serve(w http.ResponseWriter, r *http.Request) {
	c.Lock()
	defer c.Unlock()
	if r.Header.Get("Authorization") != "Bearer k" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch r.URL.Path {
	case "/v8/management/credentials":
		json.NewEncoder(w).Encode(map[string]any{"files": c.files})
		return
	case "/v8/management/requests/api-call":
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var call struct {
		Index  string            `json:"auth_index"`
		Method string            `json:"method"`
		URL    string            `json:"url"`
		Header map[string]string `json:"header"`
		Data   string            `json:"data"`
	}
	json.NewDecoder(r.Body).Decode(&call)
	end, running := c.windows[call.Index], c.windows[call.Index].After(time.Now())
	h, body, status := http.Header{}, "", 200
	switch call.URL {
	case claudeUsageURL:
		c.calls = append(c.calls, "check "+call.Index)
		at := "null"
		if running {
			at = end.UTC().Format(`"` + time.RFC3339 + `"`)
		}
		body = `{"five_hour":{"utilization":0,"resets_at":` + at + `},"seven_day":null}`
		if c.onCheck != nil {
			c.onCheck()
		}
	case codexUsageURL:
		c.calls = append(c.calls, "check "+call.Index)
		if !running {
			end = time.Now().Add(shortLength)
		}
		body = fmt.Sprintf(`{"rate_limit":{"primary_window":{"used_percent":0,"limit_window_seconds":18000,"reset_at":%d}}}`, end.Unix())
	case claudeMessageURL, codexMessageURL:
		c.calls = append(c.calls, "message "+call.Index)
		c.messages = append(c.messages, call.Data)
		if status = c.status; status != 200 {
			body = `{"error":{"message":"nope"}}`
			break
		}
		// Both name a reset in the headers, also when no window started.
		end = time.Now().Add(shortLength)
		if !c.tooSmall && (call.URL == codexMessageURL || len(call.Data) > 2000*len("hi ")) {
			c.windows[call.Index] = end
		}
		if call.URL == codexMessageURL {
			body = `data: {"type":"response.completed"}`
			h.Set("X-Codex-Primary-Used-Percent", "0")
			h.Set("X-Codex-Primary-Window-Minutes", "300")
			h.Set("X-Codex-Primary-Reset-At", fmt.Sprint(end.Unix()))
		} else {
			h.Set("Anthropic-Ratelimit-Unified-5h-Utilization", "0.0")
			h.Set("Anthropic-Ratelimit-Unified-5h-Reset", fmt.Sprint(end.Unix()))
		}
	}
	json.NewEncoder(w).Encode(map[string]any{"status_code": status, "header": h, "body": body})
}

func (c *core) took(t *testing.T, want ...string) {
	t.Helper()
	c.Lock()
	defer c.Unlock()
	if got := strings.Join(c.calls, ", "); got != strings.Join(want, ", ") {
		t.Errorf("calls to the provider: %q, want %q", got, strings.Join(want, ", "))
	}
	c.calls = nil
}

func file(id, provider string) map[string]any {
	return map[string]any{"id": id, "auth_index": id, "provider": provider, "label": id + "@example.com"}
}

// quiet makes the plugin think it has watched the account since long ago.
func quiet(ids ...string) {
	st.Lock()
	defer st.Unlock()
	for _, id := range ids {
		st.accounts[id].quietFrom = wallNow().Add(-time.Hour)
	}
}

// round is what the loop does in one tick, for each account that needs the provider.
func round(t *testing.T, s settings) {
	t.Helper()
	if !poll(context.Background(), s) {
		t.Fatalf("poll: %v", lastPollErr())
	}
	for range 5 {
		id := nextCheck(wallNow())
		if id == "" {
			return
		}
		act(context.Background(), s, id)
	}
	t.Fatal("the plugin keeps asking the provider")
}

// later moves an account's last message and check back, as if time had passed.
func later(id string, d time.Duration) {
	st.Lock()
	defer st.Unlock()
	a := st.accounts[id]
	a.sent, a.checkedAt = a.sent.Add(-d), a.checkedAt.Add(-d)
	if n := len(a.windows); n > 0 && !a.windows[n-1].sentAt.IsZero() {
		panic("the window is already confirmed")
	}
}

func stateOf(id string) state {
	st.Lock()
	defer st.Unlock()
	return planFor(st.accounts[id], wallNow()).State
}

func event(t *testing.T, method, id, account, outcome string) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"RequestID": id, "Outcome": outcome, "Metadata": map[string]any{"selected_auth_id": account}})
	if raw, err := handleMethod(method, body); err != nil || !strings.Contains(string(raw), `"ok":true`) {
		t.Fatalf("%s: %s, %v", method, raw, err)
	}
}

func TestSendsOneMessageToAnIdleAccount(t *testing.T) {
	for _, provider := range []string{"claude", "codex"} {
		reset(t)
		c, s := newCore(t)
		c.files = []map[string]any{file("a", provider)}
		round(t, s)
		c.took(t, "check a") // the first look at the account
		if got := stateOf("a"); got != stateWaiting {
			t.Fatalf("%s: an idle account starts as %s", provider, got)
		}
		round(t, s)
		c.took(t) // nothing while it waits
		quiet("a")
		round(t, s)
		c.took(t, "check a", "message a")
		if got := stateOf("a"); got != stateSent || len(st.accounts["a"].windows) != 0 {
			t.Errorf("%s: before the provider confirms the window, the account is %s", provider, got)
		}
		round(t, s)
		c.took(t)
		c.windows["a"] = c.windows["a"].Add(-confirmAfter)
		later("a", confirmAfter)
		round(t, s)
		c.took(t, "check a")
		if got := stateOf("a"); got != stateRunning {
			t.Errorf("%s: after the message the account is %s", provider, got)
		}
		round(t, s)
		c.took(t)
		w := st.accounts["a"].windows
		if len(w) != 1 || w[0].by != byMessage || w[0].sentAt.IsZero() || !w[0].firstUse.IsZero() {
			t.Errorf("%s: windows %+v", provider, w)
		}
		if m := c.messages[0]; !strings.Contains(m, `"hi`) || strings.Contains(m, "max_tokens\":1,") != (provider == "claude") {
			t.Errorf("%s: message %s", provider, m)
		}
	}
}

// Claude answers a message that is too small as if it had started a window.
func TestAMessageThatStartsNoWindow(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files, c.tooSmall = []map[string]any{file("a", "claude")}, true
	round(t, s)
	quiet("a")
	c.took(t, "check a")
	var before time.Duration
	for range 3 {
		round(t, s)
		c.took(t, "check a", "message a")
		later("a", confirmAfter)
		round(t, s)
		c.took(t, "check a") // the usage may lag, so it looks once more
		if got := stateOf("a"); got != stateSent {
			t.Fatalf("after one check: %s", got)
		}
		later("a", confirmAfter)
		round(t, s)
		c.took(t, "check a")
		a := st.accounts["a"]
		wait := a.retryAt.Sub(wallNow()).Round(time.Minute)
		if stateOf("a") != stateRetry || a.err != errNoWindow.Error() || len(a.windows) != 0 || wait <= before {
			t.Fatalf("%s, %q, %+v, %s after %s", stateOf("a"), a.err, a.windows, wait, before)
		}
		before, a.retryAt = wait, time.Time{}
	}
	c.tooSmall = false
	round(t, s)
	c.took(t, "check a", "message a")
	later("a", confirmAfter)
	round(t, s)
	c.took(t, "check a")
	if a := st.accounts["a"]; stateOf("a") != stateRunning || a.failures != 0 || len(a.windows) != 1 || a.windows[0].by != byMessage {
		t.Errorf("once a window started: %s, %d failures, %+v", stateOf("a"), a.failures, a.windows)
	}
}

func TestNoMessageWhileTheAccountIsUsed(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files = []map[string]any{file("a", "claude"), file("b", "claude")}
	round(t, s)
	quiet("a", "b")
	c.took(t, "check a", "check b")

	// A request that waits for an account may get any of them.
	event(t, "request.intercept_before", "r1", "", "")
	round(t, s)
	c.took(t)
	// Now it runs on a, so b gets its message.
	event(t, "request.intercept_after", "r1", "a", "")
	round(t, s)
	c.took(t, "check b", "message b")
	if got := stateOf("a"); got != stateBusy {
		t.Errorf("a is %s while a request runs on it", got)
	}
	// The wait starts over once it's done.
	event(t, "request.complete", "r1", "", "succeeded")
	round(t, s)
	c.took(t)
	if got := stateOf("a"); got != stateWaiting {
		t.Errorf("a is %s right after a request", got)
	}
	// Its headers show that it started the window.
	now := wallNow()
	c.files[0]["quota"] = map[string]any{"observed_at": now, "signals": map[string]string{
		"Anthropic-Ratelimit-Unified-5h-Utilization": "0.01", "Anthropic-Ratelimit-Unified-5h-Reset": fmt.Sprint(now.Add(shortLength).Unix())}}
	st.Lock()
	st.accounts["a"].firstSeen = now.Add(-time.Hour)
	st.Unlock()
	round(t, s)
	c.took(t)
	if w := st.accounts["a"].windows; len(w) != 1 || w[0].by != byUse || stateOf("a") != stateRunning {
		t.Errorf("windows after real use: %+v", w)
	}
}

func TestAFailedRequestIsNoUse(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files = []map[string]any{file("a", "claude")}
	round(t, s)
	quiet("a")
	event(t, "request.intercept_after", "r1", "a", "")
	event(t, "request.complete", "r1", "", "failed")
	if !st.accounts["a"].lastUse.IsZero() || stateOf("a") != stateDue {
		t.Errorf("after a failed request the account is %s, last used %s", stateOf("a"), st.accounts["a"].lastUse)
	}
}

func TestNoMessageWhenTheProviderHasAWindow(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files = []map[string]any{file("a", "claude")}
	round(t, s)
	quiet("a")
	c.took(t, "check a")
	// Someone used the account outside the proxy.
	c.windows["a"] = time.Now().Add(4 * time.Hour)
	round(t, s)
	c.took(t, "check a")
	if stateOf("a") != stateRunning {
		t.Errorf("the account is %s", stateOf("a"))
	}
}

func TestNoMessageForARequestDuringTheCheck(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files = []map[string]any{file("a", "claude")}
	round(t, s)
	quiet("a")
	c.took(t, "check a")
	c.onCheck = func() { requestCame([]byte(`{"RequestID":"r1"}`), wallNow()) }
	round(t, s)
	c.took(t, "check a")
}

func TestFailuresBackOff(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files, c.status = []map[string]any{file("a", "claude")}, 500
	round(t, s)
	quiet("a")
	c.took(t, "check a")
	var before time.Duration
	for range 9 {
		round(t, s)
		c.took(t, "check a", "message a")
		a := st.accounts["a"]
		wait := a.retryAt.Sub(wallNow()).Round(time.Minute)
		if stateOf("a") != stateRetry || !strings.Contains(a.err, "nope") || wait < before || wait > time.Hour {
			t.Fatalf("after a failure: %s, %q, %s after %s", stateOf("a"), a.err, wait, before)
		}
		before, a.retryAt = wait, time.Time{}
	}
	if before != time.Hour {
		t.Errorf("the longest wait is %s", before)
	}
	c.status = 401
	st.accounts["a"].failures = 0
	round(t, s)
	c.took(t, "check a", "message a")
	if a := st.accounts["a"]; a.retryAt.Sub(wallNow()) < 14*time.Minute || !strings.Contains(a.err, "Sign in") {
		t.Errorf("after HTTP 401: %q, %s", a.err, a.retryAt.Sub(wallNow()))
	}
	c.status, st.accounts["a"].retryAt = 200, time.Time{}
	round(t, s)
	c.took(t, "check a", "message a")
	later("a", confirmAfter)
	round(t, s)
	c.took(t, "check a")
	if a := st.accounts["a"]; a.err != "" || a.failures != 0 || stateOf("a") != stateRunning {
		t.Errorf("after a message that worked: %q, %d", a.err, a.failures)
	}
}

func TestLeavesOtherAccountsAlone(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	off, key := file("off", "claude"), file("key", "claude")
	off["disabled"], key["account_type"] = true, "api_key"
	c.files = []map[string]any{off, key, file("x", "xai")}
	round(t, s)
	c.took(t)
	if len(st.order) != 1 || stateOf("off") != stateOff {
		t.Errorf("listed: %v", st.order)
	}
	// Switched on, it gets the whole wait first.
	delete(off, "disabled")
	quiet("off")
	round(t, s)
	c.took(t, "check off")
	if stateOf("off") != stateWaiting {
		t.Errorf("switched on: %s", stateOf("off"))
	}
}

func TestWindows(t *testing.T) {
	now := wallNow()
	a := &tracked{firstSeen: now.Add(-time.Hour)}
	at := func(end, seen time.Duration) reading {
		return reading{short: window{known: true, resetAt: now.Add(end), observedAt: now.Add(seen)}}
	}
	a.take(at(time.Hour, 0), now)
	a.take(at(time.Hour+3*time.Second, time.Second), now) // the same one
	if len(a.windows) != 1 || a.windows[0].by != byUnknown {
		t.Fatalf("a window from before the plugin: %+v", a.windows)
	}
	a.take(at(5*time.Hour, 2*time.Second), now) // a banked reset was used
	if len(a.windows) != 2 || a.windows[1].by != byUse || !a.windows[0].end.Equal(a.windows[1].start) {
		t.Fatalf("after a banked reset: %+v", a.windows)
	}
	a.take(at(9*time.Hour, -time.Minute), now) // an older reading
	if len(a.windows) != 2 {
		t.Fatalf("an old reading counted: %+v", a.windows)
	}
	b := &tracked{firstSeen: now.Add(-time.Hour)}
	b.sent = now
	b.take(at(5*time.Hour, 0), now)
	b.used(now.Add(-time.Minute))
	if !b.windows[0].firstUse.IsZero() {
		t.Error("use before the message counts as use of its window")
	}
	b.used(now.Add(2 * time.Hour))
	b.used(now.Add(3 * time.Hour))
	if got := b.windows[0].firstUse.Sub(now); got != 2*time.Hour {
		t.Errorf("first use after %s", got)
	}
}

func TestHistory(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files = []map[string]any{file("a", "claude")}
	h := openHistory(s.historyFile)
	round(t, s)
	quiet("a")
	round(t, s)
	later("a", confirmAfter)
	round(t, s)
	event(t, "request.intercept_after", "r1", "a", "")
	event(t, "request.complete", "r1", "", "succeeded")
	st.Lock()
	st.accounts["a"].used(wallNow().Add(time.Minute))
	st.Unlock()
	h.close()
	before := report(wallNow())
	if before.HistoryError != "" || len(before.Accounts[0].Windows) != 1 || before.Accounts[0].Windows[0].FirstUse == 0 {
		t.Fatalf("before the restart: %+v", before)
	}
	c.calls = nil

	reset(t)
	st.Lock()
	st.cfg = s
	st.Unlock()
	h = openHistory(s.historyFile)
	defer h.close()
	round(t, s)
	c.took(t, "check a") // no second message
	after := report(wallNow())
	b, _ := json.Marshal(before.Accounts[0].Windows)
	a, _ := json.Marshal(after.Accounts[0].Windows)
	if string(a) != string(b) || after.Accounts[0].LastUse != before.Accounts[0].LastUse || after.Since != before.Since {
		t.Errorf("after the restart:\n%s\nwant\n%s", a, b)
	}
}

func TestColorsFollowBestBefore(t *testing.T) {
	reset(t)
	week := reading{week: window{known: true}}
	keepList([]account{
		{id: "z", provider: "codex", quota: week}, {id: "b", provider: "claude", quota: week},
		{id: "none", provider: "claude", priority: 9}, {id: "a", provider: "claude", quota: week},
		{id: "c", provider: "claude", priority: 5, quota: week, disabled: true},
	}, wallNow())
	if got := fmt.Sprint(colors()); got != "map[a:2 b:3 c:1 z:4]" {
		t.Errorf("colors: %s", got)
	}
}

// Reading the page's data never reaches a provider.
func TestStatusAsksNoProvider(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files = []map[string]any{file("a", "claude")}
	round(t, s)
	quiet("a")
	c.took(t, "check a")
	for range 50 {
		raw, err := handleMethod("management.handle", []byte(`{"Method":"GET","Path":"/v0/management/headstart/status"}`))
		if err != nil || !strings.Contains(string(raw), `"StatusCode":200`) {
			t.Fatalf("%s, %v", raw, err)
		}
	}
	c.took(t)
	raw, _ := handleMethod("management.handle", []byte(`{"Path":"/v0/resource/plugins/headstart/status"}`))
	if !strings.Contains(string(raw), "Content-Security-Policy") {
		t.Errorf("the page: %.200s", raw)
	}
}

func TestLoopStops(t *testing.T) {
	reset(t)
	c, s := newCore(t)
	c.files = []map[string]any{file("a", "claude")}
	cfg := fmt.Sprintf("management_key: k\nmanagement_url: %s\nhistory_file: %s", c.URL, filepath.ToSlash(s.historyFile))
	body, _ := json.Marshal(map[string]any{"config_yaml": []byte(cfg), "schema_version": minSchema})
	if _, err := handleMethod("plugin.register", body); err != nil {
		t.Fatal(err)
	}
	for i := 0; report(wallNow()).Since == 0; i++ {
		if i > 100 {
			t.Fatal("the loop never read the accounts")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := handleMethod("plugin.quiesce", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-loop.done:
	default:
		t.Error("the loop still runs after plugin.quiesce")
	}
	if _, err := handleMethod("plugin.register", []byte(`{"schema_version":1}`)); err == nil {
		t.Error("an old core was accepted")
	}
}

func TestConfig(t *testing.T) {
	s, err := parseConfig(nil)
	if err != nil || s.wait != 3*time.Minute || s.url != defaultURL || s.claudeModel != defaultClaudeModel {
		t.Errorf("defaults: %+v, %v", s, err)
	}
	if _, err := s.managementKey(); err == nil {
		t.Error("no key and no error")
	}
	for _, bad := range []string{"wait_minutes: 0", "wait_minutes: 61", "wait_minutes: .nan", "management_url: http://example.com", "management_url: x", "history_file: x.db", "a: [", "wait_minutes: x"} {
		if _, err := parseConfig([]byte(bad)); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
