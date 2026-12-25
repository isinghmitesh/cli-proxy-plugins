package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func call(t *testing.T, method string, req any) map[string]any {
	t.Helper()
	body, _ := json.Marshal(req)
	raw, err := safeHandle(method, body)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	var env struct {
		OK     bool
		Result map[string]any
		Error  *envelopeError
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("%s: bad envelope %s", method, raw)
	}
	if !env.OK {
		t.Fatalf("%s: error %+v", method, env.Error)
	}
	return env.Result
}

const aliceKey = "sk-team-aaaaaaaaaaaaaaaaaaaaaaaa"
const bobKey = "sk-team-bbbbbbbbbbbbbbbbbbbbbbbb"

func setup(t *testing.T, extra string) {
	t.Helper()
	dir := t.TempDir()
	yml := "data_file: " + filepath.Join(dir, "usage.jsonl") + `
limit_5h: 1
limit_7d: 10
users:
  - name: alice
    key: ` + aliceKey + `
  - name: bob
    key: ` + bobKey + `
    limit_5h: 0
    models: ["claude-*"]
    max_concurrent: 1
` + extra
	// Tests never download prices or read this computer's app database.
	if !strings.Contains(extra, "price_sync:") {
		yml += "\nprice_sync: false"
	}
	if !strings.Contains(extra, "app_prices_db:") {
		yml += "\napp_prices_db: off"
	}
	st.led.close()
	st.led = nil
	// Windows can't delete the folder while the database is open.
	t.Cleanup(func() { st.led.close() })
	st.active = map[string]activeRequest{}
	st.recent = map[string][]time.Time{}
	st.seenUsage = map[string]time.Time{}
	call(t, "plugin.register", map[string]any{"config_yaml": []byte(yml), "schema_version": 13})
	// Stop the refresh loop so tests can set prices without a race.
	stopPriceSync()
	resetPrices()
}

func resetPrices() {
	book.Lock()
	book.app, book.appFound, book.appReadAt, book.appErr = nil, false, time.Time{}, ""
	book.dev, book.devAt, book.devTried, book.devErr = nil, time.Time{}, time.Time{}, ""
	book.Unlock()
	unpriced.Store(false)
}

func auth(t *testing.T, key string) map[string]any {
	return call(t, "frontend_auth.authenticate", map[string]any{
		"Method": "POST", "Path": "/v1/messages",
		"Headers": map[string][]string{"X-Api-Key": {key}},
	})
}

func intercept(t *testing.T, principal, id, model string) map[string]any {
	return call(t, "request.intercept_before", map[string]any{
		"RequestID": id, "SourceFormat": "claude", "RequestedModel": model, "Model": model,
		"CallerScope": callerScopeFor(principal), "Metadata": map[string]any{"request_path": "/v1/messages"},
	})
}

func usage(t *testing.T, principal, id, model string, in, out int64) {
	call(t, "usage.handle", map[string]any{
		"RequestID": id, "Provider": "claude", "Model": model, "APIKey": principal,
		"Detail": map[string]any{"InputTokens": in, "OutputTokens": out, "TotalTokens": in + out},
	})
}

func TestAuth(t *testing.T) {
	setup(t, "")
	r := auth(t, aliceKey)
	if r["Authenticated"] != true || r["Principal"] != "fairshare:alice" {
		t.Fatalf("alice: %v", r)
	}
	if r := auth(t, "sk-team-unknownunknownunknown"); r["Authenticated"] != false || r["DenyStatusCode"] != nil {
		t.Fatalf("unknown key should be passed on: %v", r)
	}
	r = call(t, "frontend_auth.authenticate", map[string]any{"Headers": map[string][]string{"Authorization": {"Bearer " + bobKey}}})
	if r["Principal"] != "fairshare:bob" {
		t.Fatalf("bearer: %v", r)
	}
}

func TestLimitsAndUsage(t *testing.T) {
	setup(t, "")
	if r := intercept(t, "fairshare:alice", "r1", "claude-opus-5-5"); r["Terminate"] == true {
		t.Fatalf("first request blocked: %v", r)
	}
	call(t, "request.complete", map[string]any{"RequestID": "r1"})
	// 200k input at $4/M = $0.80; 10k output at $20/M = $0.20; total $1.00 hits the $1 5h limit.
	usage(t, "fairshare:alice", "r1", "claude-opus-5-5", 200_000, 10_000)
	usage(t, "fairshare:alice", "r1", "claude-opus-5-5", 200_000, 10_000) // duplicate delivery is ignored
	r := intercept(t, "fairshare:alice", "r2", "claude-opus-5-5")
	if r["Terminate"] != true || r["StatusCode"].(float64) != 429 {
		t.Fatalf("expected 429, got %v", r)
	}
	h := r["ResponseHeaders"].(map[string]any)
	if h["X-Should-Retry"].([]any)[0] != "false" || h["Retry-After"] == nil {
		t.Fatalf("headers: %v", h)
	}
	var body map[string]any
	raw, _ := json.Marshal(r["ResponseBody"])
	var b64 []byte
	json.Unmarshal(raw, &b64)
	json.Unmarshal(b64, &body)
	if body["type"] != "error" || !strings.Contains(body["error"].(map[string]any)["message"].(string), "$1.00 of the $1 limit for the last 5 hours. Usage frees up in 5h, ") {
		t.Fatalf("body: %s", b64)
	}
	// bob has no 5h limit and is unaffected by alice.
	if r := intercept(t, "fairshare:bob", "r3", "claude-sonnet-5-5"); r["Terminate"] == true {
		t.Fatalf("bob blocked: %v", r)
	}
	// Native keys are never touched.
	if r := intercept(t, "owner-native-key", "r4", "claude-opus-5-5"); r["Terminate"] == true {
		t.Fatalf("native key blocked: %v", r)
	}
}

func TestWaitUntil(t *testing.T) {
	now := time.Date(2026, 12, 24, 22, 31, 20, 0, time.FixedZone("IST", 19800))
	for wait, want := range map[time.Duration]string{
		0:                             "1m, Thu 24 Dec 22:32 IST",
		41 * time.Second:              "1m, Thu 24 Dec 22:33 IST",
		59*time.Minute + time.Second:  "1h, Thu 24 Dec 23:31 IST",
		4*time.Hour + 10*time.Minute:  "4h 10m, Fri 25 Dec 02:42 IST",
		23*time.Hour + 59*time.Minute: "23h 59m, Fri 25 Dec 22:31 IST",
		23*time.Hour + 59*time.Minute + time.Second: "1d, Fri 25 Dec 22:31 IST",
		6*window24h + 3*time.Hour:                   "6d 3h, Thu 31 Dec 01:32 IST",
		6*window24h + 3*time.Hour + time.Second:     "6d 4h, Thu 31 Dec 01:32 IST",
		window7d - time.Second:                      "7d, Thu 31 Dec 22:32 IST",
	} {
		if got := waitUntil(now.Add(wait), now); got != want {
			t.Errorf("%v: got %q, want %q", wait, got, want)
		}
	}
}

func TestModelsAndConcurrency(t *testing.T) {
	setup(t, "")
	if r := intercept(t, "fairshare:bob", "b1", "gpt-6-luna"); r["Terminate"] != true || r["StatusCode"].(float64) != 403 {
		t.Fatalf("model not allowed should be 403: %v", r)
	}
	if r := intercept(t, "fairshare:bob", "b2", "claude-haiku-5-5"); r["Terminate"] == true {
		t.Fatalf("allowed model blocked: %v", r)
	}
	if r := intercept(t, "fairshare:bob", "b2", "claude-haiku-5-5"); r["Terminate"] == true {
		t.Fatalf("same request id again should pass: %v", r)
	}
	if r := intercept(t, "fairshare:bob", "b3", "claude-haiku-5-5"); r["Terminate"] != true {
		t.Fatalf("second concurrent request should be refused: %v", r)
	}
	call(t, "request.complete", map[string]any{"RequestID": "b2"})
	if r := intercept(t, "fairshare:bob", "b4", "claude-haiku-5-5"); r["Terminate"] == true {
		t.Fatalf("slot should be free after completion: %v", r)
	}
}

func rejectMessage(t *testing.T, r map[string]any) string {
	t.Helper()
	raw, _ := json.Marshal(r["ResponseBody"])
	var b64 []byte
	json.Unmarshal(raw, &b64)
	var body struct{ Error struct{ Message string } }
	json.Unmarshal(b64, &body)
	return body.Error.Message
}

func TestFable(t *testing.T) {
	// The indented line belongs to bob, the last user in setup's config.
	setup(t, "    fable: false\nfable_limit_5h: 0.5\n")
	r := intercept(t, "fairshare:bob", "b1", "claude-fable-5-2")
	if r["Terminate"] != true || r["StatusCode"].(float64) != 403 || !strings.Contains(rejectMessage(t, r), "Fable is turned off for bob") {
		t.Fatalf("Fable should be off for bob: %v", r)
	}
	if r := intercept(t, "fairshare:bob", "b2", "claude-sonnet-5-5"); r["Terminate"] == true {
		t.Fatalf("bob's other models blocked: %v", r)
	}

	if r := intercept(t, "fairshare:alice", "a1", "claude-fable-5-2"); r["Terminate"] == true {
		t.Fatalf("alice's first Fable request blocked: %v", r)
	}
	call(t, "request.complete", map[string]any{"RequestID": "a1"})
	// 50k input at $8/M = $0.40; 5k output at $40/M = $0.20; $0.60 is over the $0.50 Fable limit
	// and under the $1 limit for every model.
	usage(t, "fairshare:alice", "a1", "claude-fable-5-2", 50_000, 5_000)
	r = intercept(t, "fairshare:alice", "a2", "claude-fable-5-2-thinking")
	if r["Terminate"] != true || r["StatusCode"].(float64) != 429 {
		t.Fatalf("expected 429 at the Fable limit, got %v", r)
	}
	if m := rejectMessage(t, r); !strings.Contains(m, "$0.60 of the $0.5 Fable limit for the last 5 hours") || !strings.Contains(m, "Other models still work.") {
		t.Fatalf("message: %s", m)
	}
	if r := intercept(t, "fairshare:alice", "a3", "claude-opus-5-5"); r["Terminate"] == true {
		t.Fatalf("the Fable limit blocked another model: %v", r)
	}

	st.Lock()
	var alice, bob report
	for _, u := range st.cfg.users {
		if u.Name == "alice" {
			alice = reportFor(u, time.Now())
		} else {
			bob = reportFor(u, time.Now())
		}
	}
	st.Unlock()
	if !alice.Fable || alice.FableSpend5h != 0.6 || alice.FableRequests7d != 1 || alice.FableLimit5h != 0.5 || alice.FableBlocked == "" || alice.Blocked != "" {
		t.Fatalf("alice's report: %+v", alice)
	}
	if bob.Fable || bob.FableBlocked != "" {
		t.Fatalf("bob's report: %+v", bob)
	}
}

func TestFableDefaults(t *testing.T) {
	p, err := parseConfig([]byte("users: [{name: a, key: " + aliceKey + "}]"))
	if err != nil || !p.users[0].Fable {
		t.Fatalf("Fable should be on when the config doesn't say: %v", err)
	}
	p, err = parseConfig([]byte("fable: false\nfable_limit_7d: 20\nusers: [{name: a, key: " + aliceKey + "}, {name: b, key: " + bobKey + ", fable: true, fable_limit_7d: 0}]"))
	if err != nil {
		t.Fatal(err)
	}
	if a, b := p.users[0], p.users[1]; a.Fable || a.FableLimit7d != 20 || !b.Fable || b.FableLimit7d != 0 {
		t.Fatalf("a %+v, b %+v", a, b)
	}
	for _, m := range []string{"claude-fable-5-2", "Claude-Fable-5-2-thinking", "anthropic/claude-fable-5-2"} {
		if !isFable(m) {
			t.Errorf("%s should be Fable", m)
		}
	}
	if isFable("claude-opus-5-5") {
		t.Error("opus is not Fable")
	}
}

func TestLedgerSurvivesReload(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "x1", "claude-sonnet-5-5", 100_000, 0) // $0.20
	path := st.led.path
	st.led.close()
	st.led = nil
	call(t, "plugin.reconfigure", map[string]any{"config_yaml": []byte("data_file: " + path + "\nusers: [{name: alice, key: " + aliceKey + "}]"), "schema_version": 13})
	if c, n := st.led.spend("alice", window7d, time.Now()); n != 1 || c < 0.199 || c > 0.201 {
		t.Fatalf("after reload: cost %v requests %d", c, n)
	}
}

func TestSplitTokens(t *testing.T) {
	// Anthropic: cache counted separately, total includes it.
	if in, _, cr, cw := splitTokens("claude", tokenCounts{InputTokens: 10, OutputTokens: 5, CachedTokens: 100, CacheReadTokens: 100, CacheCreationTokens: 50, TotalTokens: 165}); in != 10 || cr != 100 || cw != 50 {
		t.Fatalf("claude: %d %d %d", in, cr, cw)
	}
	// OpenAI style: cached tokens are part of input.
	if in, _, cr, _ := splitTokens("codex", tokenCounts{InputTokens: 110, OutputTokens: 5, CachedTokens: 100, TotalTokens: 115}); in != 10 || cr != 100 {
		t.Fatalf("openai: %d %d", in, cr)
	}
}

// Each record is what the core's usage_helpers.go makes of a provider's answer:
// parseClaudeUsageNode, parseOpenAIStyleUsageNode, parseGeminiFamilyUsageDetail
// and parseInteractionsUsageDetail. Only Gemini's thinking is apart from the
// output, and all of them bill it at the output price.
func TestPricePerProvider(t *testing.T) {
	setup(t, `prices:
  - {match: "gemini-4-hydrogen*", input: 1.5, output: 7.5, cache_read: 0.15, cache_write: 1.5}
  - {match: "claude-own", input: 4, output: 20, cache_read: 0.2}
`)
	claude := func(in, out, thinking, read, write int64, hour any) map[string]any {
		cached := read
		if cached == 0 {
			cached = write
		}
		return map[string]any{"InputTokens": in, "OutputTokens": out, "ReasoningTokens": thinking, "CachedTokens": cached, "CacheReadTokens": read,
			"CacheCreationTokens": write, "TotalTokens": in + out + read + write, "CacheCreation1hTokens": hour}
	}
	openai := func(in, out, thinking, cached int64) map[string]any {
		return map[string]any{"InputTokens": in, "OutputTokens": out, "ReasoningTokens": thinking, "CachedTokens": cached, "CacheReadTokens": cached, "TotalTokens": in + out}
	}
	gemini := func(in, out, thinking, cached, total int64) map[string]any {
		return map[string]any{"InputTokens": in, "OutputTokens": out, "ReasoningTokens": thinking, "CachedTokens": cached, "CacheReadTokens": cached, "TotalTokens": total}
	}
	for i, tc := range []struct {
		name, provider, model string
		detail                map[string]any
		want                  float64 // millionths of a dollar at list prices
	}{
		{"Claude thinks", "claude", "claude-opus-5-5", claude(2_000, 3_000, 1_200, 80_000, 10_000, 0), 2_000*4 + 3_000*20 + 80_000*.2 + 10_000*5},
		{"Claude, as much thinking as cache", "claude", "claude-opus-5-5", claude(2_000, 3_000, 1_200, 1_200, 0, nil), 2_000*4 + 3_000*20 + 1_200*.2},
		{"Claude through Copilot, the same", "copilot", "claude-opus-5-5", claude(2_000, 3_000, 1_200, 1_200, 0, nil), 2_000*4 + 3_000*20 + 1_200*.2},
		{"Claude writes for an hour", "claude", "claude-opus-5-5", claude(100, 10, 0, 0, 100_000, 100_000), 100*4 + 10*20 + 100_000*8},
		{"Claude writes for both times", "claude", "claude-opus-5-5", claude(100, 10, 0, 5_000, 100_000, 60_000), 100*4 + 10*20 + 5_000*.2 + 40_000*5 + 60_000*8},
		{"more for an hour than at all", "claude", "claude-opus-5-5", claude(100, 10, 0, 0, 1_000, 5_000), 100*4 + 10*20 + 1_000*8},
		{"a price with free cache writes", "claude", "claude-own", claude(100, 10, 0, 0, 100_000, 100_000), 100*4 + 10*20},
		{"another maker's cache for an hour", "claude", "gpt-6.2-sol", claude(100, 10, 0, 0, 100_000, 100_000), 100*2 + 10*10 + 100_000*2.5},
		{"OpenAI thinks", "codex", "gpt-6.2-sol", openai(50_000, 5_000, 3_000, 40_000), 10_000*2 + 40_000*.1 + 5_000*10},
		{"OpenAI, as much thinking as cache", "openai-compatibility", "gpt-6.2-sol", openai(50_000, 5_000, 3_000, 3_000), 47_000*2 + 3_000*.1 + 5_000*10},
		{"OpenAI's API with thinking apart", "xai", "gpt-6.2-sol", gemini(50_000, 5_000, 3_000, 40_000, 58_000), 10_000*2 + 40_000*.1 + 8_000*10},
		{"Gemini thinks", "gemini", "gemini-4-hydrogen-high", gemini(100_000, 1_000, 6_000, 80_000, 107_000), 20_000*1.5 + 80_000*.15 + 7_000*7.5},
		{"Gemini thinks more than it had cached", "antigravity", "gemini-4-hydrogen-high", gemini(10_000, 500, 8_000, 4_000, 18_500), 6_000*1.5 + 4_000*.15 + 8_500*7.5},
		{"Gemini, as much thinking as cache", "vertex", "gemini-4-hydrogen", gemini(10_000, 500, 4_000, 4_000, 14_500), 6_000*1.5 + 4_000*.15 + 4_500*7.5},
		{"Gemini without cache", "gemini-interactions", "gemini-4-hydrogen", gemini(60_000, 800, 5_000, 0, 65_800), 60_000*1.5 + 5_800*7.5},
		{"Gemini, a total that doesn't add up", "aistudio", "gemini-4-hydrogen", gemini(60_000, 800, 5_000, 0, 65_900), 60_000*1.5 + 5_800*7.5},
		{"Gemini, no total", "gemini", "gemini-4-hydrogen", gemini(10_000, 500, 8_000, 4_000, 0), 6_000*1.5 + 4_000*.15 + 8_500*7.5},
		{"Gemini doesn't think", "gemini", "gemini-4-hydrogen", gemini(10_000, 500, 0, 4_000, 10_500), 6_000*1.5 + 4_000*.15 + 500*7.5},
	} {
		call(t, "usage.handle", map[string]any{"RequestID": fmt.Sprint("p", i), "Provider": tc.provider, "Model": tc.model, "APIKey": nativeKey, "Detail": tc.detail})
		evs := st.led.events[""]
		if e := evs[len(evs)-1]; len(evs) != i+1 || !near(e.Cost, tc.want/1e6) {
			t.Errorf("%s: $%.6f, want $%.6f, from %+v", tc.name, e.Cost, tc.want/1e6, e)
		}
	}
}

// A write for an hour costs twice the input price, so it saves less.
func TestHourWritesInReport(t *testing.T) {
	setup(t, "")
	call(t, "usage.handle", map[string]any{"RequestID": "h1", "Provider": "claude", "Model": "claude-opus-5-5", "APIKey": "fairshare:alice", "Detail": map[string]any{
		"CacheReadTokens": 1_000_000, "CacheCreationTokens": 100_000, "CacheCreation1hTokens": 60_000, "TotalTokens": 1_100_000}})
	if got := stored(t, st.led); len(got) != 1 || got[0].CW != 100_000 || got[0].CW1h != 60_000 {
		t.Errorf("stored %+v", got)
	}
	got, _ := admin(t)
	// Reads save $3.80 per million. Writes cost $1 more than input for five
	// minutes and $4 more for an hour.
	if want := 3.8 - 0.04*1 - 0.06*4; !near(got.CachingSaved7d, want) || !near(got.Users[0].CachingSaved7d, want) {
		t.Errorf("saved %v and %v, want %v", got.CachingSaved7d, got.Users[0].CachingSaved7d, want)
	}
	if r := got.Rates; r == nil || !near(r.NewPerM, 0.4*5+0.6*8) {
		t.Errorf("rates: %+v", r)
	}
}

func TestConfigErrors(t *testing.T) {
	bad := []string{
		"users: [{name: a, key: short}]",
		"users: [{name: a, key: " + aliceKey + "}, {name: A, key: " + bobKey + "}]",
		"users: [{name: a, key: " + aliceKey + "}, {name: b, key: " + aliceKey + "}]",
		"users: [{name: 'a b', key: " + aliceKey + "}]",
		"limit_5h: -1",
		"fable_limit_5h: -1",
		"subscriptions_per_month: -1",
		"subscriptions_per_month: .nan",
		"subscriptions_per_month: .inf",
		"users: [{name: a, key: " + aliceKey + ", fable_limit_7d: -1}]",
		"public_url: mac-mini.example.ts.net",
		"public_url: 'https://h.example/$(touch x)'",
		"public_url: \"https://h.example/'; calc; '\"",
		"agy_model: 'Gemini \"4\"'",
		"agy_model: \"it's\"",
		"agy_models: ['$(touch x)']",
		"agy_models: ['a b']",
	}
	for _, y := range bad {
		if _, err := parseConfig([]byte(y)); err == nil {
			t.Errorf("expected error for %q", y)
		}
	}
	if _, err := parseConfig([]byte("public_url: https://mac-mini.example.ts.net")); err != nil {
		t.Errorf("https public_url rejected: %v", err)
	}
}

func TestGlob(t *testing.T) {
	cases := map[[2]string]bool{
		{"claude-*", "claude-opus-5-5"}: true, {"gpt-*luna*", "gpt-6-luna"}: true,
		{"gpt-*luna*", "gpt-6-sol"}: false, {"*", "x/y"}: true, {"a*b*c", "abc"}: true, {"a*b*c", "acb"}: false,
	}
	for c, want := range cases {
		if glob(c[0], c[1]) != want {
			t.Errorf("glob(%q, %q) != %v", c[0], c[1], want)
		}
	}
}

func TestManagement(t *testing.T) {
	setup(t, "")
	r := call(t, "management.handle", map[string]any{"Method": "GET", "Path": "/v0/management/fairshare/usage"})
	if r["StatusCode"].(float64) != 200 {
		t.Fatalf("admin usage: %v", r)
	}
}

// Resource routes are public, and the plugin store allows only static pages
// there: the usage page, never usage data or setup scripts.
func TestOnlyThePageIsAResource(t *testing.T) {
	setup(t, "")
	raw, err := registerManagement()
	if err != nil {
		t.Fatal(err)
	}
	var reg struct {
		Result struct{ Resources []struct{ Path string } }
	}
	if err := json.Unmarshal(raw, &reg); err != nil || len(reg.Result.Resources) != 1 || reg.Result.Resources[0].Path != "usage" {
		t.Fatalf("resources should be the usage page only: %s", raw)
	}
	for _, p := range []string{"me", "setup.sh", "setup.ps1"} {
		r := call(t, "management.handle", map[string]any{"Method": "GET", "Path": "/v0/resource/plugins/fairshare/" + p,
			"Headers": map[string][]string{"Authorization": {"Bearer " + aliceKey}}})
		if r["StatusCode"].(float64) != 404 {
			t.Errorf("%s should not be served: %v", p, r)
		}
	}
}

// modelListFrame is a model-list response as the core hands it to response
// interceptors, with Kind as the first field.
type modelListFrame struct {
	Kind           string
	RequestHeaders map[string][]string
	Body           []byte
	StatusCode     int
	Metadata       map[string]any
}

func modelList(t *testing.T, kind, principal string, ask bool) map[string]any {
	t.Helper()
	h := map[string][]string{"Authorization": {"Bearer x"}}
	if ask {
		h["X-Fairshare-Usage"] = []string{"1"}
	}
	return call(t, "response.intercept_after", modelListFrame{Kind: kind, RequestHeaders: h,
		Body: []byte(`{"object":"list","data":[]}`), StatusCode: 200,
		Metadata: map[string]any{"caller_scope": callerScopeFor(principal)}})
}

func TestTeammateUsageOnModelList(t *testing.T) {
	setup(t, "public_url: https://proxy.example.ts.net/\nagy_model: Gemini 4 Hydrogen (High)\nagy_models: [claude-opus-5-5, gpt-6.1-sol]\n")
	caps := registration(maxSchema)["capabilities"].(map[string]any)
	if caps["response_interceptor"] != true || caps["response_interceptor_omit_request_bodies"] != true {
		t.Fatalf("response interceptor not declared: %v", caps)
	}
	usage(t, "fairshare:alice", "a", "claude-sonnet-5-5", 100_000, 0)
	r := modelList(t, "model_list", "fairshare:alice", true)
	raw, err := base64.StdEncoding.DecodeString(fmt.Sprint(r["Body"]))
	var me teammateReport
	if err != nil || json.Unmarshal(raw, &me) != nil {
		t.Fatalf("no usage in the model list: %v", r)
	}
	if me.Name != "alice" || me.Spend5h != 0.2 || strings.Contains(string(raw), "bob") {
		t.Errorf("wrong usage: %s", raw)
	}
	want := setupSettings{"https://proxy.example.ts.net", "Gemini 4 Hydrogen (High)", []string{"claude-opus-5-5", "gpt-6.1-sol"}}
	if fmt.Sprint(me.Setup) != fmt.Sprint(want) {
		t.Errorf("setup settings: got %+v, want %+v", me.Setup, want)
	}
	if h, _ := r["Headers"].(map[string]any); fmt.Sprint(h["X-Fairshare-Usage"]) != "[1]" {
		t.Errorf("the page tells usage from a model list by this header: %v", r["Headers"])
	}
	// Everything else passes through untouched.
	for name, r := range map[string]map[string]any{
		"no header":    modelList(t, "model_list", "fairshare:alice", false),
		"unknown key":  modelList(t, "model_list", "someone-else", true),
		"model reply":  modelList(t, "execution", "fairshare:alice", true),
		"count tokens": modelList(t, "count_tokens", "fairshare:alice", true),
	} {
		if len(r) != 0 {
			t.Errorf("%s: response changed: %v", name, r)
		}
	}
}

// Teammates download the setup scripts from GitHub at the plugin's release
// tag, so the script that runs is the one published with that version.
func TestScriptsURL(t *testing.T) {
	for v, want := range map[string]string{
		"0.7.0":     "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/fairshare-v0.7.0/fairshare/",
		"12.0.3":    "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/fairshare-v12.0.3/fairshare/",
		"0.0.0-dev": "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/fairshare/",
		"":          "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/fairshare/",
	} {
		if got := scriptsURL(v); got != want {
			t.Errorf("scriptsURL(%q) = %s, want %s", v, got, want)
		}
	}
	if !strings.Contains(string(usagePageHTML), `const SCRIPTS = "`+scriptsURL(pluginVersion)+`";`) {
		t.Error("usage page does not use this version's scripts")
	}
}

func TestUsagePageVersion(t *testing.T) {
	setup(t, "")
	r := call(t, "management.handle", map[string]any{"Method": "GET", "Path": "/v0/resource/plugins/fairshare/usage"})
	if r["StatusCode"].(float64) != 200 {
		t.Fatalf("usage page: %v", r)
	}
	raw, err := base64.StdEncoding.DecodeString(r["Body"].(string))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if want := `<span class="version">v` + pluginVersion + `</span>`; !strings.Contains(body, want) {
		t.Errorf("usage page is missing %s", want)
	}
	if strings.Contains(body, "{{") {
		t.Error("usage page still has a placeholder")
	}
	if want := `<path d="` + markPath + `"/>`; !strings.Contains(body, want) {
		t.Errorf("usage page is missing the mark %s", want)
	}
}

func TestSidebarEntry(t *testing.T) {
	// EasyCLIProxyAPI drops logos that are not http or https URLs.
	logo, _ := registration(maxSchema)["metadata"].(map[string]any)["Logo"].(string)
	if logo != logoURL || !strings.HasPrefix(logo, "https://") {
		t.Errorf("logo should be %s, got %q", logoURL, logo)
	}
	// The core HTML-escapes the logo before the Management Center sees it.
	if html.EscapeString(logo) != logo {
		t.Errorf("logo changes when HTML-escaped: %q", logo)
	}
	raw, err := registerManagement()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"Menu":"Fair Share"`) {
		t.Errorf("usage page menu entry is not named Fair Share: %s", raw)
	}
}

// The plugin store shows the registry logo before install and the plugin's own
// logo after it. Both are logo.svg, which draws the usage page's mark.
func TestStoreLogo(t *testing.T) {
	file, err := os.ReadFile("logo.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(file), `<path d="`+markPath+`"/>`) {
		t.Errorf("logo.svg does not draw the mark:\n%s", file)
	}
	// store.json is what the release tool copies into the repository's registry.json.
	raw, err := os.ReadFile("store.json")
	if err != nil {
		t.Fatal(err)
	}
	var store struct{ ID, Logo string }
	if err := json.Unmarshal(raw, &store); err != nil {
		t.Fatal(err)
	}
	if store.ID != pluginID || store.Logo != logoURL {
		t.Errorf("store.json should be %s with logo %s: %+v", pluginID, logoURL, store)
	}
}

// The setup scripts are plain files that teammates download from GitHub. sh
// stops at "set: -\r: invalid option" on CRLF line endings, and Windows
// PowerShell 5.1 reads a download without a byte order mark as Latin-1 in some
// paths, so both stay LF-only ASCII.
func TestSetupScriptFiles(t *testing.T) {
	for _, name := range []string{"setup.sh", "setup.ps1"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		body := string(raw)
		for i, c := range body {
			if c > 126 || (c < 32 && c != '\n' && c != '\t') {
				t.Fatalf("%s has a character other than LF-only ASCII at byte %d", name, i)
			}
		}
		for _, gone := range []string{"__FAIRSHARE_URL__", "__AGY_MODEL", "/v0/resource/plugins/"} {
			if strings.Contains(body, gone) {
				t.Errorf("%s still mentions %s", name, gone)
			}
		}
		if !strings.Contains(body, "/v1/models") {
			t.Errorf("%s does not check the key on /v1/models", name)
		}
	}
}

func TestGeminiCountTokensNeverBlocked(t *testing.T) {
	setup(t, "")
	r := call(t, "request.intercept_before", map[string]any{"RequestID": "ct1", "SourceFormat": "gemini", "Model": "gemini-4-hydrogen",
		"CallerScope": callerScopeFor(principalFor("bob")), "Metadata": map[string]any{"request_path": "/v1beta/models/gemini-4-hydrogen:countTokens"}})
	if r["Terminate"] == true {
		t.Fatalf("countTokens was blocked: %v", r)
	}
	// bob may only use claude-* models, so the same model on a real call is refused.
	r = call(t, "request.intercept_before", map[string]any{"RequestID": "gc1", "SourceFormat": "gemini", "Model": "gemini-4-hydrogen",
		"CallerScope": callerScopeFor(principalFor("bob")), "Metadata": map[string]any{"request_path": "/v1beta/models/gemini-4-hydrogen:streamGenerateContent"}})
	if r["Terminate"] != true {
		t.Fatalf("expected the generate call to be refused: %v", r)
	}
}

func TestSeriesBoundaries(t *testing.T) {
	// Now is 450000 ms into a 10-minute interval, so the series ends at
	// the next boundary, 150000 ms later.
	now := time.UnixMilli(1700000250000)
	if end := seriesEnd(now); end != 1700000400000 {
		t.Fatalf("series end %d", end)
	}
	e := func(at time.Time, age time.Duration, cost float64) event {
		return event{T: at.Add(-age).UnixMilli(), User: "alice", Cost: cost}
	}
	l := ledger{events: map[string][]event{"alice": {
		e(now, window5h, 99), e(now, window5h-time.Millisecond, 1),
		e(now, 4*time.Hour, 2), e(now, 4*time.Hour-time.Millisecond, 3),
		e(now, bucketWidth, 4), e(now, bucketWidth-time.Millisecond, 0.5),
		e(now, 0, 0), e(now, -time.Millisecond, 99),
	}}}
	bins := l.series("alice", now)
	if len(bins) != 31 {
		t.Fatalf("got %d buckets", len(bins))
	}
	want := map[int]bucket{0: {1, 1}, 6: {5, 2}, 29: {4.5, 2}, 30: {0, 1}}
	for i, b := range bins {
		if b != want[i] {
			t.Errorf("bucket %d: got %+v, want %+v", i, b, want[i])
		}
	}
	for i, b := range l.series("bob", now) {
		if b != (bucket{}) {
			t.Errorf("unexpected usage for bob in bucket %d", i)
		}
	}

	// On a boundary the series ends now. A bucket excludes its start and
	// includes its end.
	on := time.UnixMilli(1700000400000)
	if end := seriesEnd(on); end != on.UnixMilli() {
		t.Fatalf("series end on a boundary %d", end)
	}
	l = ledger{events: map[string][]event{"alice": {
		e(on, window5h, 99), e(on, window5h-time.Millisecond, 1),
		e(on, bucketWidth, 2), e(on, bucketWidth-time.Millisecond, 3), e(on, 0, 4),
	}}}
	want = map[int]bucket{1: {1, 1}, 29: {2, 1}, 30: {7, 2}}
	for i, b := range l.series("alice", on) {
		if b != want[i] {
			t.Errorf("on a boundary, bucket %d: got %+v, want %+v", i, b, want[i])
		}
	}
}

// sum adds a series. Tests compare sums because a request recorded just
// before a 10-minute boundary lands in the bucket before the newest one.
func sum(bins []bucket) (b bucket) {
	for _, x := range bins {
		b.Cost += x.Cost
		b.Requests += x.Requests
	}
	return b
}

func TestQuarters(t *testing.T) {
	const q = int64(900000)
	for _, now := range []int64{1700000250000, 1700002800000} {
		from := now - window24h.Milliseconds()
		end := (now + q - 1) / q * q
		l := ledger{events: map[string][]event{"alice": {
			{T: from, Cost: 99}, {T: from + 1, Cost: 1},
			{T: end - 4*q, Cost: 2}, {T: end - 4*q + 1, Cost: 3},
			{T: end - q, Cost: 4}, {T: end - q + 1, Cost: 0.00001},
			{T: now, Cost: 0.25}, {T: now + 1, Cost: 99},
		}}}
		first := 0
		if now == end {
			first = 1 // The leading bucket is empty on a quarter hour.
		}
		want := map[int]float64{first: 1, 92: 2, 93: 3, 95: 4, 96: 0.25001}
		wantRequests := map[int]int{first: 1, 92: 1, 93: 1, 95: 1, 96: 2}
		costs, requests := l.quarters("alice", time.UnixMilli(now))
		if len(costs) != 97 || len(requests) != 97 {
			t.Fatalf("got %d quarters of costs and %d of requests", len(costs), len(requests))
		}
		for i, cost := range costs {
			if cost != want[i] || requests[i] != wantRequests[i] {
				t.Errorf("now %d, quarter %d: got %v and %d requests, want %v and %d", now, i, cost, requests[i], want[i], wantRequests[i])
			}
		}
		if costs, requests := l.quarters("bob", time.UnixMilli(now)); len(costs) != 97 || sumCosts(costs) != 0 || len(requests) != 97 || sumCounts(requests) != 0 {
			t.Fatalf("unexpected quarters for bob: %v %v", costs, requests)
		}
	}
}

// The burn-up charts draw costs_1h as a running total and rolling_5h as it is,
// so both have to end at the spend the limits count.
func TestBurnUp(t *testing.T) {
	const h = int64(3600000)
	for _, now := range []int64{1700000250000, 1700002800000} {
		at := time.UnixMilli(now)
		l := ledger{events: map[string][]event{"alice": {
			{T: now - 7*24*h, Cost: 99}, {T: now - 7*24*h + 1, Cost: 1},
			{T: now - 27*h, Cost: 8}, {T: now - 6*h, Cost: 16},
			{T: now - 5*h, Cost: 32}, {T: now - 5*h + 1, Cost: 2},
			{T: now, Cost: 4}, {T: now + 1, Cost: 99},
		}}}
		costs, _ := l.split("alice", window7d, time.Hour, at)
		if spent, _ := l.spend("alice", window7d, at); len(costs) != 169 || sumCosts(costs) != spent || costs[168] < 4 {
			t.Errorf("now %d: %d hours adding up to %v, want 169 and %v", now, len(costs), sumCosts(costs), spent)
		}
		rolling := l.rolling5h("alice", at)
		if spent, _ := l.spend("alice", window5h, at); len(rolling) != 97 || rolling[96] != spent || spent != 6 {
			t.Errorf("now %d: %d rolling values ending at %v, want 97 and %v", now, len(rolling), rolling[len(rolling)-1], spent)
		}
		// The first quarter still counts a request from before the last 24 hours.
		if rolling[0] != 8 {
			t.Errorf("now %d: the oldest rolling value is %v, want 8", now, rolling[0])
		}
		// The window that ended over an hour ago still counts the request from
		// 6 hours back. The next one has dropped it.
		if rolling[91] != 50 || rolling[92] != 34 {
			t.Errorf("now %d: rolling values %v and %v, want 50 and 34", now, rolling[91], rolling[92])
		}
	}
}

func sumCosts(costs []float64) (total float64) {
	for _, cost := range costs {
		total += cost
	}
	return total
}

func sumCounts(counts []int) (total int) {
	for _, n := range counts {
		total += n
	}
	return total
}

func TestSeriesReports(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:alice", "a", "claude-sonnet-5-5", 100_000, 0)
	usage(t, "fairshare:bob", "b", "claude-sonnet-5-5", 200_000, 0)
	get := func(path string, dst any) string {
		t.Helper()
		r := call(t, "management.handle", map[string]any{"Path": path, "Method": "GET",
			"Headers": map[string][]string{"Authorization": {"Bearer " + aliceKey}}})
		raw, err := base64.StdEncoding.DecodeString(r["Body"].(string))
		if err != nil || json.Unmarshal(raw, dst) != nil {
			t.Fatalf("bad report: %s", raw)
		}
		return string(raw)
	}
	var me report
	r := modelList(t, "model_list", "fairshare:alice", true)
	body, _ := base64.StdEncoding.DecodeString(fmt.Sprint(r["Body"]))
	if json.Unmarshal(body, &me) != nil {
		t.Fatalf("bad report: %s", body)
	}
	raw := string(body)
	if strings.Contains(raw, "bob") || me.Name != "alice" || me.SeriesEnd == 0 || me.BucketSeconds != 600 || len(me.Series) != 31 || sum(me.Series) != (bucket{0.2, 1}) || me.SeriesEnd%600000 != 0 {
		t.Fatalf("unexpected personal series: %s", raw)
	}
	if me.DollarsPerHour != 0.2 || me.Projected5hMS != me.AsOfMS+(4*time.Hour).Milliseconds() {
		t.Fatalf("unexpected personal pace: %s", raw)
	}
	if me.AsOfMS == 0 || len(me.Costs15m) != 97 || sumCosts(me.Costs15m) != 0.2 || len(me.Requests15m) != 97 || sumCounts(me.Requests15m) != 1 {
		t.Fatalf("unexpected personal costs: %s", raw)
	}
	var team struct {
		Users []report `json:"users"`
	}
	get("/v0/management/fairshare/usage", &team)
	if len(team.Users) != 2 || team.Users[0].SeriesEnd != team.Users[1].SeriesEnd {
		t.Fatalf("expected two aligned reports: %+v", team)
	}
	for _, u := range team.Users {
		if u.DollarsPerHour != u.Spend5h || (u.Name == "alice" && u.Projected5hMS != u.AsOfMS+(4*time.Hour).Milliseconds()) || (u.Name == "bob" && u.Projected5hMS != 0) {
			t.Errorf("unexpected pace for %s: %+v", u.Name, u)
		}
		if u.AsOfMS != team.Users[0].AsOfMS || len(u.Costs15m) != 97 || sumCosts(u.Costs15m) != u.Spend5h ||
			len(u.Requests15m) != 97 || sumCounts(u.Requests15m) != u.Requests5h {
			t.Errorf("unexpected daily costs for %s: %+v", u.Name, u)
		}
		if len(u.Costs1h) != 169 || sumCosts(u.Costs1h) != u.Spend7d || len(u.Rolling5h) != 97 || u.Rolling5h[96] != u.Spend5h {
			t.Errorf("unexpected burn-up for %s: %+v", u.Name, u)
		}
		if len(u.Series) != 31 || sum(u.Series) != (bucket{u.Spend5h, u.Requests5h}) || u.Spend5h != map[string]float64{"alice": 0.2, "bob": 0.4}[u.Name] {
			t.Errorf("incorrect series for %s: %+v", u.Name, u)
		}
	}
}

const nativeKey = "sk-native-cccccccccccccccccccccccc"

// cachedUsage records one finished call with cache tokens, by a person's
// principal or by a key that isn't on the people list.
func cachedUsage(t *testing.T, key, id, model string, in, read, write int64) {
	t.Helper()
	call(t, "usage.handle", map[string]any{
		"RequestID": id, "Provider": "claude", "Model": model, "APIKey": key, "AuthID": "claude-a.json",
		"Detail": map[string]any{"InputTokens": in, "CacheReadTokens": read, "CacheCreationTokens": write, "TotalTokens": in + read + write},
	})
}

type adminReport struct {
	Users []report `json:"users"`
	teamReport
}

// admin returns the management response and its top-level fields.
func admin(t *testing.T) (out adminReport, fields map[string]json.RawMessage) {
	t.Helper()
	r := call(t, "management.handle", map[string]any{"Path": "/v0/management/fairshare/usage", "Method": "GET"})
	raw, err := base64.StdEncoding.DecodeString(r["Body"].(string))
	if err != nil || json.Unmarshal(raw, &out) != nil || json.Unmarshal(raw, &fields) != nil {
		t.Fatalf("bad report: %v %s", err, raw)
	}
	return out, fields
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestUnlistedKeys(t *testing.T) {
	setup(t, "")
	path := st.led.path
	usage(t, "fairshare:alice", "a1", "claude-sonnet-5-5", 100_000, 0) // $0.20 of alice's $1
	usage(t, "fairshare:bob", "b1", "claude-sonnet-5-5", 200_000, 0)   // $0.40
	was, _ := admin(t)
	cachedUsage(t, nativeKey, "n1", "claude-opus-5-5", 1_000_000, 0, 0) // $4
	cachedUsage(t, nativeKey, "n1", "claude-opus-5-5", 1_000_000, 0, 0) // delivered twice

	got := stored(t, st.led)
	if len(got) != 3 || got[2].User != "" || got[2].Cost != 4 || got[2].Account != "claude-a.json" {
		t.Fatalf("the database holds %+v", got)
	}
	for _, principal := range []string{"fairshare:alice", "fairshare:bob", nativeKey} {
		if r := intercept(t, principal, "next-"+principal, "claude-opus-5-5"); r["Terminate"] == true {
			t.Errorf("%s is blocked: %v", principal, r)
		}
	}
	now, _ := admin(t)
	if len(now.Users) != 2 {
		t.Fatalf("users: %+v", now.Users)
	}
	for i, u := range now.Users {
		old := was.Users[i]
		if u.Name != old.Name || u.Spend5h != old.Spend5h || u.Spend7d != old.Spend7d || u.Requests7d != old.Requests7d ||
			u.Blocked != "" || fmt.Sprint(u.ByModel) != fmt.Sprint(old.ByModel) {
			t.Errorf("%s changed from %+v to %+v", u.Name, old, u)
		}
	}
	if n := now.Unlisted; n.Cost5h != 4 || n.Cost7d != 4 || n.Requests7d != 1 {
		t.Errorf("unlisted: %+v", n)
	}

	// A restart keeps them. Bob is off the list now, so his request joins them.
	call(t, "plugin.shutdown", map[string]any{})
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*"))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{nativeKey, fmt.Sprintf("%x", keyHash(nativeKey)), callerScopeFor(nativeKey)} {
			if strings.Contains(string(raw), secret) {
				t.Errorf("%s holds the key or a hash of it", f)
			}
		}
	}
	call(t, "plugin.register", map[string]any{"config_yaml": []byte("price_sync: false\napp_prices_db: off\ndata_file: " + path + "\nusers: [{name: alice, key: " + aliceKey + "}]"), "schema_version": 13})
	stopPriceSync()
	after, _ := admin(t)
	if len(after.Users) != 1 || after.Users[0].Spend7d != 0.2 || len(st.led.events[""]) != 1 {
		t.Errorf("after a restart: users %+v, unlisted requests %+v", after.Users, st.led.events[""])
	}
	if n := after.Unlisted; !near(n.Cost5h, 4.4) || !near(n.Cost7d, 4.4) || n.Requests7d != 2 {
		t.Errorf("unlisted after a restart: %+v", n)
	}
	if since := now.Accounts.CompleteSinceMS; since == 0 || after.Accounts.CompleteSinceMS != since {
		t.Errorf("complete since %d, and %d after a restart", since, after.Accounts.CompleteSinceMS)
	}
}

// people changes the running plugin's config to these names. Each has the key
// aliceKey or bobKey.
func people(t *testing.T, method string, users ...string) {
	t.Helper()
	yml := "price_sync: false\napp_prices_db: off\nlimit_5h: 1\ndata_file: " + st.led.path + "\nusers:\n"
	for i, name := range users {
		yml += "  - {name: " + name + ", key: " + []string{aliceKey, bobKey}[i] + "}\n"
	}
	if len(users) == 0 {
		yml += "  []\n"
	}
	call(t, method, map[string]any{"config_yaml": []byte(yml), "schema_version": 13})
	stopPriceSync()
}

// own is what a teammate gets from the model list.
func own(t *testing.T, name string) (me teammateReport, raw string) {
	t.Helper()
	body, err := base64.StdEncoding.DecodeString(fmt.Sprint(modelList(t, "model_list", principalFor(name), true)["Body"]))
	if err != nil || json.Unmarshal(body, &me) != nil {
		t.Fatalf("bad report for %s: %s", name, body)
	}
	return me, string(body)
}

// A new person can get the name of someone who left. Their limits and reports
// begin when the name was added again, also after a restart and without SQLite.
// The admin still gets the old requests, as those of someone removed.
func TestNameUsedAgain(t *testing.T) {
	for _, tc := range []struct {
		name   string
		sqlite bool
	}{{"database", true}, {"lines file", false}} {
		t.Run(tc.name, func(t *testing.T) {
			if had := hasSQLite(); !had {
				t.Skip("this system has no SQLite library")
			}
			sqliteAvailable = tc.sqlite
			defer func() { sqliteAvailable = true }()
			setup(t, "")
			empty := func(when string) {
				t.Helper()
				me, raw := own(t, "alice")
				if me.Spend7d != 0 || me.Requests7d != 0 || me.Running != 0 || me.Blocked != "" || len(me.ByModel) != 0 || me.CachingSaved7d != 0 ||
					sumCosts(me.Costs15m)+sumCosts(me.Costs1h)+sumCosts(me.Rolling5h) != 0 || strings.Contains(raw, "opus") {
					t.Errorf("%s, the new alice gets %s", when, raw)
				}
				got, _ := admin(t)
				if u := got.Users[0]; u.Name != "alice" || u.Requests7d != 0 || math.Round(got.Unlisted.Cost7d*1000) != 1100 || len(got.ByModel) != 1 {
					t.Errorf("%s, the admin gets %d requests by %s, %+v by nobody and %+v in all", when, u.Requests7d, u.Name, got.Unlisted, got.ByModel)
				}
			}
			start := time.Now()
			intercept(t, "fairshare:alice", "running", "claude-opus-5-5")
			cachedUsage(t, "fairshare:alice", "a1", "claude-opus-5-5", 250_000, 500_000, 0) // $1.10 of $1
			if r := intercept(t, "fairshare:alice", "a2", "claude-opus-5-5"); r["Terminate"] != true {
				t.Fatal("alice isn't at her limit")
			}
			people(t, "plugin.reconfigure", "alice", "bob")
			if me, _ := own(t, "alice"); !near(me.Spend7d, 1.1) || me.Running != 1 {
				t.Errorf("a config change took alice's requests: %+v", me)
			}
			people(t, "plugin.reconfigure", "bob")
			time.Sleep(2 * time.Millisecond) // the times are in whole milliseconds
			people(t, "plugin.reconfigure", "alice")
			empty("after she is added")

			// The old alice's last request ends now.
			call(t, "usage.handle", map[string]any{"RequestID": "a3", "Provider": "claude", "Model": "claude-opus-5-5", "APIKey": "fairshare:alice", "RequestedAt": start,
				"Detail": map[string]any{"InputTokens": 0, "OutputTokens": 1, "TotalTokens": 1}})
			empty("after an old request ended")
			for range 2 {
				call(t, "plugin.shutdown", map[string]any{})
				people(t, "plugin.register", "alice")
				empty("after a restart")
			}
			if r := intercept(t, "fairshare:alice", "a4", "claude-opus-5-5"); r["Terminate"] == true {
				t.Errorf("the old alice's use blocks the new one: %v", r)
			}
			usage(t, "fairshare:alice", "a4", "claude-haiku-5-5", 1_000_000, 0)
			call(t, "plugin.shutdown", map[string]any{})
			people(t, "plugin.register", "alice")
			if me, raw := own(t, "alice"); me.Spend7d != 0.1 || me.Requests7d != 1 || strings.Contains(raw, "opus") {
				t.Errorf("the new alice's own request: %s", raw)
			}
			if tc.sqlite {
				if got := stored(t, st.led); len(got) != 3 || got[0].User != "alice" || got[1].User != "" || got[2].User != "alice" {
					t.Errorf("the database holds %+v", got)
				}
			}
		})
	}
}

func TestTeamReport(t *testing.T) {
	setup(t, "")
	empty, fields := admin(t)
	if fields["rates"] != nil || fields["cost_30d"] != nil || fields["cost_30d_from_ms"] != nil || string(fields["by_model"]) != "[]" ||
		string(fields["subscriptions_per_month"]) != "0" || empty.Accounts.List == nil || empty.Users[0].ByModel == nil {
		t.Errorf("before any request: %s", fields)
	}

	// The app prices only input and output for half-priced, so its cache prices
	// are the catch-all's guess.
	book.Lock()
	book.app = map[string]appRow{"half-priced": {Price: Price{Input: 3, Output: 15}, hasIn: true, hasOut: true}}
	book.Unlock()
	start := time.Now().UnixMilli()
	cachedUsage(t, nativeKey, "n1", "mystery-model", 1_000_000, 5_000_000, 0)
	cachedUsage(t, nativeKey, "n2", "half-priced", 1_000_000, 5_000_000, 0)
	if _, fields := admin(t); fields["rates"] != nil {
		t.Errorf("rates from guessed prices: %s", fields["rates"])
	}
	cachedUsage(t, "fairshare:alice", "a1", "claude-opus-5-5", 100_000, 800_000, 100_000)
	cachedUsage(t, nativeKey, "n3", "claude-haiku-5-5", 200_000, 200_000, 0)

	st.led.month.asked = time.Time{} // skip the minute's wait
	got, fields := admin(t)
	// New: 100k at $4, 100k at $5 and 200k at $0.10. Reread: 800k at $0.20 and 200k at $0.01.
	if r := got.Rates; r == nil || r.Requests != 2 || !near(r.NewPerM, 2.3) || !near(r.RereadPerM, 0.162) || !near(r.Rereads, 2.5) ||
		r.FromMS < start || r.FromMS > time.Now().UnixMilli() {
		t.Errorf("rates: %s", fields["rates"])
	}
	byModel := func(name string, got []modelCost, want ...modelCost) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s: got %+v, want %+v", name, got, want)
		}
		for i, m := range got {
			if m.Model != want[i].Model || !near(m.Cost7d, want[i].Cost7d) || m.Requests7d != want[i].Requests7d {
				t.Errorf("%s: got %+v, want %+v", name, m, want[i])
			}
		}
	}
	byModel("team", got.ByModel, modelCost{"half-priced", 3.5, 1}, modelCost{"mystery-model", 1.5, 1},
		modelCost{"claude-opus-5-5", 1.06, 1}, modelCost{"claude-haiku-5-5", 0.022, 1})
	// Opus: 800k reads save $3.80 per million, 100k writes cost $1 more per million.
	const alice, native = 2.94, 5*2.9 + 5*0.9 + 0.018
	if !near(got.CachingSaved7d, alice+native) || !near(got.Unlisted.CachingSaved7d, native) || !near(got.Unlisted.Cost7d, 5.022) || got.Unlisted.Requests7d != 3 {
		t.Errorf("saved %v, unlisted %+v", got.CachingSaved7d, got.Unlisted)
	}
	for _, u := range got.Users {
		if u.Name == "bob" {
			byModel("bob", u.ByModel)
			continue
		}
		byModel("alice", u.ByModel, modelCost{"claude-opus-5-5", 1.06, 1})
		if !near(u.CachingSaved7d, alice) {
			t.Errorf("alice saved %v", u.CachingSaved7d)
		}
	}
	if a := got.Accounts; len(a.List) != 1 || a.List[0].ID != "claude-a.json" || a.List[0].Provider != "claude" ||
		!near(sumCosts(a.List[0].Costs1h), 6.082) || a.HoursFromMS%3600000 != 0 || a.CompleteSinceMS != st.led.since {
		t.Errorf("accounts: %s", fields["accounts"])
	}
	if st.led.db != nil && (got.Cost30d == nil || !near(*got.Cost30d, 6.082) || got.Cost30dFromMS < start) {
		t.Errorf("30 days: %s from %s", fields["cost_30d"], fields["cost_30d_from_ms"])
	}

	// The teammate's own view has the person's by_model, caching_saved_7d and
	// since_ms, and nothing else that the management response has at the top.
	r := modelList(t, "model_list", "fairshare:alice", true)
	raw, _ := base64.StdEncoding.DecodeString(fmt.Sprint(r["Body"]))
	var me teammateReport
	var mine map[string]json.RawMessage
	if json.Unmarshal(raw, &me) != nil || json.Unmarshal(raw, &mine) != nil {
		t.Fatalf("bad report: %s", raw)
	}
	byModel("alice's own view", me.ByModel, modelCost{"claude-opus-5-5", 1.06, 1})
	if !near(me.CachingSaved7d, alice) {
		t.Errorf("alice's own view: saved %v", me.CachingSaved7d)
	}
	for name := range fields {
		if name != "by_model" && name != "caching_saved_7d" && name != "since_ms" && mine[name] != nil {
			t.Errorf("a teammate gets the team's %s: %s", name, mine[name])
		}
	}
	for _, model := range []string{"mystery-model", "half-priced", "claude-haiku-5-5"} {
		if strings.Contains(string(raw), model) {
			t.Errorf("a teammate sees that someone else used %s", model)
		}
	}
}

// The page colors people by their place in the config, also when it draws an
// answer it kept, so the answer has to have that place. A teammate has no use
// for it.
func TestOrder(t *testing.T) {
	setup(t, "")
	usage(t, "fairshare:bob", "b1", "claude-sonnet-5-5", 100_000, 0)
	_, fields := admin(t)
	var users []memberReport
	if err := json.Unmarshal(fields["users"], &users); err != nil || len(users) != 2 {
		t.Fatalf("users: %s", fields["users"])
	}
	if users[0].Name != "bob" || users[0].Order != 1 || users[1].Name != "alice" || users[1].Order != 0 {
		t.Errorf("want bob first with order 1, then alice with 0: %s", fields["users"])
	}
	raw, _ := base64.StdEncoding.DecodeString(fmt.Sprint(modelList(t, "model_list", "fairshare:bob", true)["Body"]))
	if !strings.Contains(string(raw), `"name":"bob"`) || strings.Contains(string(raw), `"order"`) {
		t.Errorf("a teammate's own answer: %s", raw)
	}
}

func TestNo30DaysWithoutSQLite(t *testing.T) {
	had := hasSQLite()
	sqliteAvailable = false
	defer func() { sqliteAvailable = had }()
	setup(t, "")
	cachedUsage(t, nativeKey, "n1", "claude-opus-5-5", 1_000_000, 0, 0)
	got, fields := admin(t)
	if fields["cost_30d"] != nil || fields["cost_30d_from_ms"] != nil || got.Unlisted.Cost7d != 4 || got.Accounts.CompleteSinceMS != st.led.since || st.led.since == 0 {
		t.Errorf("without SQLite: %s", fields)
	}
}

func TestSubscriptionsPerMonth(t *testing.T) {
	setup(t, "")
	listed := false
	for _, f := range registration(maxSchema)["metadata"].(map[string]any)["ConfigFields"].([]any) {
		listed = listed || f.(map[string]any)["Name"] == "subscriptions_per_month"
	}
	if !listed {
		t.Error("the setting is not in ConfigFields")
	}
	// The page saves the whole config as JSON.
	for _, want := range []float64{1200, 1200.5, 0} {
		cfg, _ := json.Marshal(map[string]any{"subscriptions_per_month": want, "price_sync": false, "app_prices_db": "off", "data_file": st.led.path,
			"users": []any{map[string]any{"name": "alice", "key": aliceKey}}})
		call(t, "plugin.reconfigure", map[string]any{"config_yaml": cfg, "schema_version": 13})
		stopPriceSync()
		if got, _ := admin(t); got.SubscriptionsPerMonth != want {
			t.Errorf("got %v, want %v", got.SubscriptionsPerMonth, want)
		}
	}
}
