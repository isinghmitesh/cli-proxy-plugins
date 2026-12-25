package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type env struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
	Error  *struct{ Code, Message string }
}

func call(t *testing.T, method string, body any) env {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	out, err := safeHandle(method, raw)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	var e env
	if err := json.Unmarshal(out, &e); err != nil {
		t.Fatalf("%s: %v: %s", method, err, out)
	}
	return e
}

// register configures the plugin against a closed port, so the poller never
// reaches a real core, with its history file in a temporary folder.
func register(t *testing.T, yaml string) env {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history.db")
	t.Cleanup(func() {
		stopPoller()
		closeHistory()
		st.Lock()
		st.configured, st.stopped, st.clicked = false, false, time.Time{}
		st.snap, st.lastErr, st.decisions = nil, "", nil
		st.history, st.historyNew, st.historyOpen, st.historyPath, st.historyErr = nil, nil, false, "", ""
		st.historyChanged, st.decisionsNew = false, nil
		st.Unlock()
	})
	yaml += fmt.Sprintf("\nhistory_file: %q\n", path)
	return call(t, "plugin.register", map[string]any{"schema_version": 16, "config_yaml": []byte(yaml)})
}

const testConfig = "management_url: http://127.0.0.1:9\nmanagement_key: k\n"

func TestRegistration(t *testing.T) {
	if _, err := safeHandle("plugin.register", []byte(`{"schema_version": 13}`)); err == nil || !strings.Contains(err.Error(), "schema version 14") {
		t.Errorf("schema 13 should be refused: %v", err)
	}
	e := register(t, testConfig)
	var reg struct {
		SchemaVersion int             `json:"schema_version"`
		Capabilities  map[string]bool `json:"capabilities"`
		Metadata      struct {
			Name, Logo   string
			ConfigFields []struct {
				Name    string
				Default any
			}
		}
	}
	if err := json.Unmarshal(e.Result, &reg); err != nil {
		t.Fatal(err)
	}
	if reg.SchemaVersion != 14 || !reg.Capabilities["session_binding_advisor"] || !reg.Capabilities["management_api"] || reg.Capabilities["scheduler"] {
		t.Errorf("registration: %+v", reg)
	}
	if reg.Metadata.Name != "Best Before" || reg.Metadata.Logo != logoURL {
		t.Errorf("metadata: %+v", reg.Metadata)
	}
	for _, f := range reg.Metadata.ConfigFields {
		if f.Name == "usage_refresh_seconds" && f.Default != 600.0 {
			t.Errorf("the config form shows %v seconds between checks, want 600", f.Default)
		}
	}
	if _, err := safeHandle("plugin.reconfigure", []byte(`{"schema_version": 16, "config_yaml": "Z2F0ZV81aDogMjAw"}`)); err == nil {
		t.Error("gate_5h: 200 should be refused")
	}
}

func TestConfig(t *testing.T) {
	s, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.url != defaultURL || s.refresh != 30*time.Second || s.rules != (rules{gate5h: 90, gate7d: 98, tie: 12 * time.Hour}) {
		t.Errorf("defaults: %+v", s)
	}
	if !filepath.IsAbs(s.historyFile) || !strings.HasSuffix(s.historyFile, filepath.Join(".config", "bestbefore", "history.db")) {
		t.Errorf("default history file: %q", s.historyFile)
	}
	s, err = parseConfig([]byte("management_url: https://proxy.example.com/\nrefresh_seconds: 10\ngate_5h: 80\ngate_7d: 95\ntie_hours: 0\nmanagement_key_file: ~/k\nhistory_file: ~/h.json\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.url != "https://proxy.example.com" || s.refresh != 10*time.Second || s.rules.gate5h != 80 || s.rules.gate7d != 95 || s.rules.tie != 0 || strings.HasPrefix(s.keyFile, "~") || !filepath.IsAbs(s.historyFile) {
		t.Errorf("parsed: %+v", s)
	}
	for _, bad := range []string{
		"management_url: http://proxy.example.com",
		"management_url: ftp://127.0.0.1",
		"refresh_seconds: 1",
		"gate_5h: 0",
		"gate_7d: 101",
		"tie_hours: -1",
		"gate_5h: [",
		"history_file: history.json",
	} {
		if _, err := parseConfig([]byte(bad)); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
	if _, err := parseConfig([]byte("management_url: http://localhost:8317")); err != nil {
		t.Errorf("localhost over http is fine: %v", err)
	}
}

// pick sends a scheduler.pick body the way the core encodes it.
func pick(t *testing.T, ids ...string) (authID string, handled bool) {
	t.Helper()
	var cs []map[string]any
	for _, id := range ids {
		cs = append(cs, map[string]any{"ID": id, "Provider": "claude", "Priority": 0})
	}
	e := call(t, "scheduler.pick", map[string]any{"Plugin": map[string]any{"Name": "Best Before"}, "Candidates": cs, "host_callback_id": "cb-1"})
	if !e.OK {
		t.Fatalf("pick failed: %+v", e.Error)
	}
	var r struct {
		AuthID  string
		Handled bool
	}
	if err := json.Unmarshal(e.Result, &r); err != nil {
		t.Fatal(err)
	}
	return r.AuthID, r.Handled
}

func setSnapshot(fetched time.Time, as ...account) {
	st.Lock()
	defer st.Unlock()
	snap := &snapshot{fetchedAt: fetched, accounts: map[string]account{}}
	for _, a := range as {
		snap.accounts[a.id] = a
		snap.order = append(snap.order, a.id)
	}
	st.snap = snap
}

func TestAdvise(t *testing.T) {
	register(t, testConfig)
	if _, handled := pick(t, "a", "b"); handled {
		t.Error("no quota read yet: the core should decide")
	}

	// Times relative to now, because the plugin uses the clock.
	now := time.Now()
	w := func(used float64, in time.Duration) window {
		return window{known: true, used: used, resetAt: now.Add(in)}
	}
	setSnapshot(now,
		account{id: "a", provider: "claude", label: "a@example.com", week: w(10, 96*time.Hour), short: w(10, 3*time.Hour)},
		account{id: "b", provider: "claude", label: "b@example.com", week: w(50, 30*time.Hour), short: w(20, 2*time.Hour)},
		account{id: "c", provider: "claude", label: "c@example.com", week: w(5, 20*time.Hour), short: w(95, time.Hour)},
	)
	if id, handled := pick(t, "a", "b", "c"); !handled || id != "b" {
		t.Errorf("pick = %q, %v; want b, the soonest weekly reset under its gates", id, handled)
	}
	if id, handled := pick(t, "a", "c"); !handled || id != "a" {
		t.Errorf("pick = %q, %v; want a, since c is held back", id, handled)
	}
	if _, handled := pick(t, "x", "y"); handled {
		t.Error("candidates without data: the core should decide")
	}

	setSnapshot(now.Add(-10*time.Minute), account{id: "a", provider: "claude", week: w(10, 96*time.Hour)})
	if _, handled := pick(t, "a", "b"); handled {
		t.Error("a 10-minute-old read is stale: the core should decide")
	}

	st.Lock()
	d := append([]decision{}, st.decisions...)
	st.Unlock()
	if len(d) != 5 || d[0].Reason != "The last quota read is 10m old" || d[2].Label != "a@example.com" || d[3].Chosen != "b" || d[3].Group != groupReady || d[3].Tier != 1 || d[4].Chosen != "" || d[4].Tier != 0 || strings.Join(d[3].Candidates, " ") != "a b c" {
		t.Errorf("decisions, newest first: %+v", d)
	}
}

func TestSpan(t *testing.T) {
	for d, want := range map[time.Duration]string{
		20 * time.Second:                "under 1m",
		3*time.Minute + 12*time.Second:  "3m",
		59*time.Minute + 40*time.Second: "1h 0m",
		2*time.Hour + 5*time.Minute:     "2h 5m",
		26*time.Hour + 59*time.Minute:   "1d 2h",
		24*time.Hour - 10*time.Second:   "1d 0h",
		9*24*time.Hour + 23*time.Hour:   "9d 23h",
	} {
		if got := span(d); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}

func TestManagement(t *testing.T) {
	register(t, testConfig)
	e := call(t, "management.register", struct{}{})
	if r := string(e.Result); !strings.Contains(r, `"Method":"GET","Path":"bestbefore/ranking"`) || !strings.Contains(r, `"Method":"GET","Path":"bestbefore/rates"`) || !strings.Contains(r, `"Method":"POST","Path":"bestbefore/refresh"`) || !strings.Contains(r, `"Menu":"Best Before"`) {
		t.Errorf("management.register: %s", e.Result)
	}

	now := time.Now()
	setSnapshot(now,
		account{id: "a", provider: "claude", label: "a", priority: 20, week: window{known: true, used: 10, resetAt: now.Add(48 * time.Hour)}},
		account{id: "b", provider: "claude", label: "b", priority: 30, unavailable: true, week: window{known: true, used: 20, resetAt: now.Add(72 * time.Hour)}},
		account{id: "c", provider: "claude", label: "c", priority: 30},
		account{id: "g", provider: "antigravity", label: "g"},
		account{id: "x", provider: "codex", label: "x", disabled: true},
	)
	st.Lock()
	st.snap.routing = routingConfig{read: true, sessionAffinity: true, strategy: "fill-first", keyPriorities: []int{5}}
	recordHistory(st.snap)
	st.Unlock()
	resp := func(path string) (int, http.Header, []byte) {
		e := call(t, "management.handle", map[string]any{"Method": "GET", "Path": path})
		var r struct {
			StatusCode int
			Headers    http.Header
			Body       []byte
		}
		if err := json.Unmarshal(e.Result, &r); err != nil {
			t.Fatal(err)
		}
		return r.StatusCode, r.Headers, r.Body
	}

	code, _, body := resp("/v0/management/bestbefore/ranking")
	var s status
	if err := json.Unmarshal(body, &s); err != nil || code != 200 {
		t.Fatalf("ranking: %d %v %s", code, err, body)
	}
	var names []string
	for _, p := range s.Providers {
		names = append(names, p.Provider)
	}
	if strings.Join(names, " ") != "claude codex antigravity" {
		t.Errorf("providers: %v", names)
	}
	// a has quota data and goes first, ahead of c in tier 1.
	if c := s.Providers[0]; len(c.Places) != 2 || c.Places[0].ID != "a" || c.Places[0].Tier != 2 || c.Places[0].AheadOf != 1 ||
		c.Places[1].Tier != 1 || c.Places[1].AheadOf != 0 || len(c.NotOffered) != 1 || c.NotOffered[0].Why != "Cooling down" || c.NotOffered[0].Tier != 1 {
		t.Errorf("claude: %+v", c)
	}
	// An account cooling down keeps its history, so its card can chart it.
	if c := s.Providers[0]; len(c.Places[0].History) != 1 || len(c.NotOffered[0].History) != 1 || c.Places[1].History != nil || s.HistoryError != "" {
		t.Errorf("history: a %v, b %v, c %v, error %q", c.Places[0].History, c.NotOffered[0].History, c.Places[1].History, s.HistoryError)
	}
	if r := s.Routing; !r.Read || !r.SessionAffinity || r.Strategy != "fill-first" || fmt.Sprint(r.Tiers) != "[30 20 5 0]" {
		t.Errorf("routing: %+v", r)
	}
	if x := s.Providers[1]; len(x.Places) != 0 || x.NotOffered[0].Why != "Disabled" {
		t.Errorf("codex: %+v", x)
	}
	if s.KeySource != "management_key" || s.Rules["gate_5h"] != 90.0 || s.Stale {
		t.Errorf("status: %+v", s)
	}
	if c, g := s.Providers[0], s.Providers[2]; !c.QuotaSupported || c.Next != "a" || g.QuotaSupported || g.Next != "" {
		t.Errorf("quota support and next account: claude %+v, antigravity %+v", c, g)
	}

	code, h, body := resp("/v0/resource/plugins/bestbefore/status")
	if code != 200 || !strings.Contains(string(body), "<title>Best Before</title>") || !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Errorf("status page: %d %v", code, h)
	}
	if code, _, _ := resp("/v0/resource/plugins/bestbefore/nope"); code != 404 {
		t.Errorf("unknown path: %d", code)
	}
}
