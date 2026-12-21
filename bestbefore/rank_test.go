package main

import (
	"strings"
	"testing"
	"time"
)

var ist = time.FixedZone("IST", 5*3600+1800)

// at parses "Jan 2 15:04" in 2026, India time.
func at(s string) time.Time {
	t, err := time.ParseInLocation("2006 Jan 2 15:04", "2026 "+s, ist)
	if err != nil {
		panic(err)
	}
	return t
}

var defaults = rules{gate5h: 90, gate7d: 98, tie: 12 * time.Hour}

// acct builds an account. An empty reset leaves that window unknown.
func acct(id string, weekUsed float64, weekReset string, shortUsed float64, shortReset string) account {
	a := account{id: id, provider: "claude", label: id}
	if weekReset != "" {
		a.week = window{known: true, used: weekUsed, resetAt: at(weekReset)}
	}
	if shortReset != "" {
		a.short = window{known: true, used: shortUsed, resetAt: at(shortReset)}
	}
	return a
}

func accounts(as ...account) map[string]account {
	m := map[string]account{}
	for _, a := range as {
		m[a.id] = a
	}
	return m
}

func cands(ids ...string) []candidate {
	out := make([]candidate, len(ids))
	for i, id := range ids {
		out[i] = candidate{ID: id, Provider: "claude"}
	}
	return out
}

func order(ps []place) string {
	ids := make([]string, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	return strings.Join(ids, " ")
}

func find(ps []place, id string) place {
	for _, p := range ps {
		if p.ID == id {
			return p
		}
	}
	return place{}
}

// The two Claude accounts as the core saw them on Dec 19, 2026 at 20:15.
func TestRankYourClaudeAccounts(t *testing.T) {
	m := accounts(
		acct("claude-1", 4, "Dec 26 08:30", 4, "Dec 19 23:50"),
		acct("claude-2", 40, "Dec 21 16:30", 99, "Dec 20 00:10"),
	)
	ps := rank(cands("claude-1", "claude-2"), m, at("Dec 19 20:15"), defaults)
	if got := order(ps); got != "claude-1 claude-2" {
		t.Fatalf("order = %s", got)
	}
	if p := find(ps, "claude-2"); p.Group != groupHeldBack || !strings.Contains(p.Reason, "5-hour window 99% used, limit 90%") {
		t.Errorf("claude-2 should be held back by its 5-hour window: %+v", p)
	}
	if p, ok := choose(ps); !ok || p.ID != "claude-1" {
		t.Errorf("choose = %+v, %v", p, ok)
	}

	// Once claude-2's 5-hour window resets, its sooner weekly reset wins.
	ps = rank(cands("claude-1", "claude-2"), m, at("Dec 20 00:15"), defaults)
	if got := order(ps); got != "claude-2 claude-1" {
		t.Fatalf("after 00:10, order = %s", got)
	}
	if p := find(ps, "claude-2"); p.Group != groupReady || p.FiveHour == nil || p.FiveHour.Running || p.FiveHour.UsedPercent != 0 {
		t.Errorf("claude-2's 5-hour window should be over: %+v %+v", p, p.FiveHour)
	}
}

func TestSoonestWeeklyResetFirst(t *testing.T) {
	m := accounts(
		acct("a", 10, "Dec 25 10:00", 10, "Dec 19 22:00"),
		acct("b", 70, "Dec 21 10:00", 10, "Dec 19 23:00"),
		acct("c", 5, "Dec 23 10:00", 10, "Dec 19 21:00"),
	)
	if got := order(rank(cands("a", "b", "c"), m, at("Dec 19 20:00"), defaults)); got != "b c a" {
		t.Fatalf("order = %s", got)
	}
}

func TestTieGoesToSoonerFiveHourReset(t *testing.T) {
	m := accounts(
		acct("a", 10, "Dec 21 10:00", 10, "Dec 20 00:00"),
		acct("b", 10, "Dec 21 18:00", 10, "Dec 19 21:00"),
	)
	ps := rank(cands("a", "b"), m, at("Dec 19 20:00"), defaults)
	if got := order(ps); got != "b a" {
		t.Fatalf("weekly resets 8 hours apart tie, and b's 5-hour window resets first: %s", got)
	}
	if ps[0].TieGroup != 1 || ps[1].TieGroup != 1 {
		t.Errorf("both should be in tie group 1: %+v", ps)
	}

	// With the tie window at 6 hours they no longer tie.
	narrow := defaults
	narrow.tie = 6 * time.Hour
	if got := order(rank(cands("a", "b"), m, at("Dec 19 20:00"), narrow)); got != "a b" {
		t.Fatalf("with a 6-hour tie: %s", got)
	}
}

// An account with no 5-hour window running loses a tie, so a fresh window
// isn't opened while another account has one running.
func TestTieAvoidsOpeningAFreshWindow(t *testing.T) {
	m := accounts(
		acct("a", 10, "Dec 21 10:00", 0, ""),
		acct("b", 10, "Dec 21 12:00", 50, "Dec 20 01:00"),
	)
	if got := order(rank(cands("a", "b"), m, at("Dec 19 20:00"), defaults)); got != "b a" {
		t.Fatalf("order = %s", got)
	}
}

// A tie group is measured from its first account, so ties don't chain.
func TestTieGroupsDontChain(t *testing.T) {
	m := accounts(
		acct("a", 10, "Dec 21 00:00", 10, "Dec 19 23:00"),
		acct("b", 10, "Dec 21 10:00", 10, "Dec 19 22:00"),
		acct("c", 10, "Dec 21 20:00", 10, "Dec 19 21:00"),
	)
	ps := rank(cands("a", "b", "c"), m, at("Dec 19 20:00"), defaults)
	if got := order(ps); got != "b a c" {
		t.Fatalf("order = %s", got)
	}
	if find(ps, "c").TieGroup != 0 || find(ps, "c").Reason != "Ordered by weekly reset" {
		t.Errorf("c is 20 hours after a and alone: %+v", find(ps, "c"))
	}
}

func TestNoWeeklyWindowGoesAfterDeadlines(t *testing.T) {
	m := accounts(
		acct("a", 0, "Dec 19 10:00", 0, ""), // weekly window ended this morning
		acct("b", 30, "Dec 25 10:00", 10, "Dec 19 23:00"),
	)
	ps := rank(cands("a", "b"), m, at("Dec 19 20:00"), defaults)
	if got := order(ps); got != "b a" {
		t.Fatalf("order = %s", got)
	}
	if p := find(ps, "a"); p.Group != groupReady || p.Reason != "No weekly window running" {
		t.Errorf("a: %+v", p)
	}
}

func TestGroupsAndHeldBackOrder(t *testing.T) {
	m := accounts(
		acct("held-late", 20, "Dec 22 10:00", 95, "Dec 19 23:00"),
		acct("held-soon", 20, "Dec 22 10:00", 91, "Dec 19 21:00"),
		acct("ready", 20, "Dec 24 10:00", 10, "Dec 19 22:00"),
		account{id: "fresh", provider: "claude", label: "fresh"},
	)
	c := cands("held-late", "held-soon", "ready", "fresh", "unknown")
	c[4].Priority = 5
	ps := rank(c, m, at("Dec 19 20:00"), defaults)
	if got := order(ps); got != "ready unknown fresh held-soon held-late" {
		t.Fatalf("order = %s", got)
	}
	if find(ps, "unknown").Group != groupNoData || find(ps, "held-soon").Group != groupHeldBack {
		t.Errorf("groups: %+v", ps)
	}
}

func TestGates(t *testing.T) {
	now := at("Dec 19 20:00")
	for name, c := range map[string]struct {
		a    account
		held string
	}{
		"5-hour at the gate":     {acct("x", 10, "Dec 22 10:00", 90, "Dec 19 22:00"), "5-hour window 90% used, limit 90%"},
		"5-hour under the gate":  {acct("x", 10, "Dec 22 10:00", 89.9, "Dec 19 22:00"), ""},
		"weekly over the gate":   {acct("x", 98.5, "Dec 22 10:00", 10, "Dec 19 22:00"), "Weekly window 98.5% used, limit 98%"},
		"5-hour over but ended":  {acct("x", 10, "Dec 22 10:00", 100, "Dec 19 19:00"), ""},
		"weekly over but ended":  {acct("x", 100, "Dec 19 10:00", 10, "Dec 19 22:00"), ""},
		"5-hour without a reset": {account{id: "x", short: window{known: true, used: 95}}, "5-hour window 95% used"},
	} {
		p := rank(cands("x"), accounts(c.a), now, defaults)[0]
		if c.held == "" {
			if p.Group != groupReady {
				t.Errorf("%s: want ready, got %+v", name, p)
			}
			continue
		}
		if p.Group != groupHeldBack || !strings.Contains(p.Reason, c.held) {
			t.Errorf("%s: want held back for %q, got %+v", name, c.held, p)
		}
	}
}

func TestRefusedAccounts(t *testing.T) {
	now := at("Dec 19 20:00")
	rejected := acct("x", 10, "Dec 22 10:00", 30, "Dec 19 22:00")
	rejected.short.blocked = true
	if p := rank(cands("x"), accounts(rejected), now, defaults)[0]; p.Group != groupHeldBack || !strings.Contains(p.Reason, "5-hour window refused requests") || p.FiveHour == nil || !p.FiveHour.Blocked {
		t.Errorf("a refused 5-hour window holds the account back: %+v", p)
	}
	ended := acct("x", 10, "Dec 22 10:00", 30, "Dec 19 19:00")
	ended.short.blocked = true
	if p := rank(cands("x"), accounts(ended), now, defaults)[0]; p.Group != groupReady {
		t.Errorf("a refusal in an ended window no longer counts: %+v", p)
	}
	limit := acct("x", 10, "Dec 22 10:00", 30, "Dec 19 22:00")
	limit.blocked = true
	if p := rank(cands("x"), accounts(limit), now, defaults)[0]; p.Group != groupHeldBack || !strings.Contains(p.Reason, "The provider refused requests") {
		t.Errorf("an account-wide refusal holds the account back: %+v", p)
	}
	// The 5-hour window reset since the refusal was seen, so it no longer
	// counts, even though the weekly window is still running.
	limit.short.resetAt = at("Dec 19 19:00")
	if p := rank(cands("x"), accounts(limit), now, defaults)[0]; p.Group != groupReady {
		t.Errorf("a refusal from before a window reset no longer counts: %+v", p)
	}
	// Held-back accounts free up at the first reset after the refusal.
	other := acct("y", 10, "Dec 22 10:00", 92, "Dec 19 23:00")
	limit.short.resetAt = at("Dec 19 21:00")
	if got := order(rank(cands("y", "x"), accounts(limit, other), now, defaults)); got != "x y" {
		t.Errorf("x frees up at 21:00, before y at 23:00: %s", got)
	}
}

func TestChoose(t *testing.T) {
	now := at("Dec 19 20:00")
	empty := accounts(account{id: "a"}, account{id: "b"})
	if _, ok := choose(rank(cands("a", "b"), empty, now, defaults)); ok {
		t.Error("with no quota data the core should decide")
	}
	if _, ok := choose(nil); ok {
		t.Error("no candidates")
	}
	// Every account with data is held back: an account without data goes first.
	m := accounts(acct("held", 10, "Dec 22 10:00", 95, "Dec 19 22:00"), account{id: "fresh"})
	if p, ok := choose(rank(cands("held", "fresh"), m, now, defaults)); !ok || p.ID != "fresh" {
		t.Errorf("choose = %+v, %v", p, ok)
	}
	// Only held-back accounts: the one that frees up first.
	m = accounts(acct("late", 10, "Dec 22 10:00", 95, "Dec 19 23:00"), acct("soon", 10, "Dec 22 10:00", 95, "Dec 19 21:00"))
	if p, ok := choose(rank(cands("late", "soon"), m, now, defaults)); !ok || p.ID != "soon" {
		t.Errorf("choose = %+v, %v", p, ok)
	}
}
