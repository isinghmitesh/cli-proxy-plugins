package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseRouting(t *testing.T) {
	r, err := parseRouting([]byte(`{
		"routing": {"strategy": "fill-first", "session-affinity": true},
		"access": {"api-keys": ["client"]},
		"api-keys": {
			"claude": [{"keys": [{"api-key": "k1"}, {"api-key": "k2", "priority": 15}]}],
			"codex": [{"priority": 100, "keys": [{"api-key": "k3"}, {"api-key": "k4", "priority": null}, {"api-key": "k5", "priority": 0}]}],
			"gemini": null,
			"openai-compatibility": [{"name": "x", "priority": 5, "keys": [{"api-key": "k6"}, {"api-key": "k7"}]}],
			"xai": "not a list"
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if !r.read || !r.sessionAffinity || r.strategy != "fill-first" || fmt.Sprint(r.keyPriorities) != "[0 15 100 100 0 5]" {
		t.Errorf("routing: %+v", r)
	}

	r, err = parseRouting([]byte(`{"debug": false}`))
	if err != nil || r.sessionAffinity || r.strategy != "round-robin" || len(r.keyPriorities) != 0 {
		t.Errorf("defaults: %+v %v", r, err)
	}
	for in, want := range map[string]string{"ff": "fill-first", "WRR": "weighted-round-robin", "unknown": "round-robin"} {
		if got, err := parseRouting([]byte(`{"routing": {"strategy": "` + in + `"}}`)); err != nil || got.strategy != want {
			t.Errorf("strategy %q: got %q, %v", in, got.strategy, err)
		}
	}
	if _, err := parseRouting([]byte(`{"routing": "fill-first"}`)); err == nil {
		t.Error("a routing value that isn't an object should fail")
	}
}

func TestTiers(t *testing.T) {
	snap := &snapshot{accounts: map[string]account{
		"a": {priority: 30}, "b": {priority: 20}, "c": {priority: 10}, "d": {priority: 10, disabled: true},
	}, routing: routingConfig{keyPriorities: []int{0, 20}}}
	tiers := tierList(snap)
	if fmt.Sprint(tiers) != "[30 20 10 0]" {
		t.Fatalf("tiers: %v", tiers)
	}
	if tierOf(tiers, 30) != 1 || tierOf(tiers, 0) != 4 || tierOf(tiers, 7) != 0 {
		t.Error("tierOf")
	}

	// The order new sessions get: a tier 2 account first, then tier 1, then tier 3.
	places := []place{{ID: "b", Priority: 20}, {ID: "x", Priority: 7}, {ID: "a", Priority: 30}, {ID: "c", Priority: 10}}
	markTiers(places, tiers)
	var got []string
	for _, p := range places {
		got = append(got, fmt.Sprintf("%s:%d>%d", p.ID, p.Tier, p.AheadOf))
	}
	if strings.Join(got, " ") != "b:2>1 x:0>0 a:1>0 c:3>0" {
		t.Errorf("tier marks: %v", got)
	}
}

func TestCorePick(t *testing.T) {
	a, b, c := candidate{"a", "claude", 10}, candidate{"b", "claude", 20}, candidate{"c", "claude", 20}
	for _, x := range []struct {
		strategy string
		cands    []candidate
		want     string
	}{
		{"fill-first", []candidate{a, b, c}, "b"},
		{"fill-first", []candidate{{"a", "claude", -5}, {"n", "xai", -9}}, "a"},
		{"fill-first", []candidate{a, {"x", "codex", 0}}, ""},
		{"fill-first", nil, ""},
		{"round-robin", []candidate{a, b, c}, ""},
		{"weighted-round-robin", []candidate{a, b, c}, ""},
		{"", []candidate{a, b, c}, ""},
	} {
		if got := corePick(x.cands, x.strategy); got != x.want {
			t.Errorf("%s of %v: got %q, want %q", x.strategy, x.cands, got, x.want)
		}
	}
}

// TestFetchRouting reads a fake core: the config read fills the routing
// settings, and a failed config read keeps the quota.
func TestFetchRouting(t *testing.T) {
	config := `{"routing": {"strategy": "fill-first", "session-affinity": true}, "api-keys": {"claude": [{"keys": [{"priority": 5}]}]}}`
	configStatus := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/v8/management/credentials":
			fmt.Fprint(w, `{"files": [{"id": "a", "provider": "claude", "priority": 30}]}`)
		case "/v8/management/config":
			w.WriteHeader(configStatus)
			fmt.Fprint(w, config)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	s := settings{url: srv.URL, key: "k"}

	snap, err := fetch(t.Context(), s, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if r := snap.routing; !r.read || !r.sessionAffinity || r.strategy != "fill-first" || fmt.Sprint(tierList(snap)) != "[30 5]" {
		t.Errorf("routing: %+v", r)
	}

	configStatus = http.StatusForbidden
	snap, err = fetch(t.Context(), s, time.Now())
	if err != nil || len(snap.accounts) != 1 {
		t.Fatalf("a failed config read should keep the quota: %v", err)
	}
	if r := snap.routing; r.read || !strings.Contains(r.err, "HTTP 403") {
		t.Errorf("failed config read: %+v", r)
	}
}
