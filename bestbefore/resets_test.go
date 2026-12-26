package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func full(expires string) bankedReset { return bankedReset{weekly: true, expiresAt: at(expires)} }

func withResets(a account, rs ...bankedReset) account {
	a.resets.list = rs
	a.resets.sort()
	return a
}

// weekOf is an account with only a weekly window.
func weekOf(id, provider string, used float64, reset string) account {
	a := acct(id, used, reset, 0, "")
	a.provider, a.week.length = provider, weekLength
	return a
}

func views(a account, now time.Time) []resetView {
	return rank([]candidate{{ID: a.id, Provider: a.provider}}, accounts(a), now, defaults)[0].Resets
}

// The accounts as they stood on Dec 22, 2026 at 17:00.
func TestRankYourResets(t *testing.T) {
	now := at("Dec 22 17:00")
	max := withResets(weekOf("max", "claude", 32, "Dec 26 08:30"), full("Dec 25 13:29"), bankedReset{label: "Fable", expiresAt: at("Dec 24 13:29")})
	pro := withResets(weekOf("pro", "claude", 0, "Dec 28 16:30"), full("Dec 25 13:29"))
	plain := weekOf("plain", "claude", 10, "Dec 25 20:00")
	cs := cands("plain", "pro", "max")

	// max keeps its reset day, so its refill needs the 48 hours before Dec 26
	// 08:30. pro has room for that after its reset expires, so the expiry counts.
	ps := rank(cs, accounts(plain, pro, max), now, defaults)
	if got := order(ps); got != "max pro plain" {
		t.Fatalf("order = %s", got)
	}
	if p := find(ps, "max"); !p.UseUpBy.Equal(at("Dec 24 08:30")) || p.Reason != "Using up this week first makes its banked reset add the most" {
		t.Errorf("max: %v %q", p.UseUpBy, p.Reason)
	}
	if p := find(ps, "pro"); !p.UseUpBy.Equal(at("Dec 25 13:29")) {
		t.Errorf("pro: %v", p.UseUpBy)
	}
	v := find(ps, "max").Resets
	if len(v) != 2 || v[0].Action != resetOther || v[1].Action != resetBurn || *v[1].Worth != 32 || *v[1].BestWorth != 100 {
		t.Errorf("max's resets: %+v", v)
	}

	// max is used up: its reset is due, and new sessions go to pro meanwhile.
	max.week.used = 98
	ps = rank(cs, accounts(plain, pro, max), at("Dec 23 20:00"), defaults)
	if got := order(ps); got != "pro plain max" {
		t.Fatalf("with max used up, order = %s", got)
	}
	if v := find(ps, "max").Resets[1]; v.Action != resetUse || *v.Worth != 100 {
		t.Errorf("max's reset is due: %+v", v)
	}

	// After the reset max has a fresh week that still ends Dec 26. pro's reset
	// goes first, then max's refill, then pro's.
	max.week.used, max.resets.list = 0, nil
	if got := order(rank(cs, accounts(plain, pro, max), at("Dec 23 20:30"), defaults)); got != "pro plain max" {
		t.Fatalf("after max's reset, order = %s", got)
	}
	pro.resets.list = nil
	if got := order(rank(cs, accounts(plain, pro, max), at("Dec 25 13:00"), defaults)); got != "plain max pro" {
		t.Fatalf("after both resets, order = %s", got)
	}
}

// Two resets: the first sets the pace now, the second is saved for the last
// week with room for it and leaves the account at its normal pace until then.
func TestSecondResetWaitsForItsWeek(t *testing.T) {
	now := at("Dec 1 12:00")
	for _, provider := range []string{"claude", "codex"} {
		a := withResets(weekOf("a", provider, 40, "Dec 6 12:00"), full("Dec 28 12:00"), full("Dec 4 12:00"))
		p := rank([]candidate{{ID: "a", Provider: provider}}, accounts(a), now, defaults)[0]
		if !p.UseUpBy.Equal(at("Dec 4 12:00")) || p.Resets[0].Action != resetBurn {
			t.Errorf("%s: the first reset should set the deadline: %+v", provider, p)
		}
		// Claude's weeks stay put. Codex's move, so its week ends at the expiry.
		second, from, to := p.Resets[1], at("Dec 20 12:00"), at("Dec 27 12:00")
		if provider == "codex" {
			from, to = from.AddDate(0, 0, 1), to.AddDate(0, 0, 1)
		}
		if second.Action != resetSave || !second.WeekFrom.Equal(from) || !second.WeekTo.Equal(to) {
			t.Errorf("%s: the second reset: %+v", provider, second)
		}
		// With the first one used, the account is back to its weekly reset.
		a.resets.list = a.resets.list[1:]
		if p := rank([]candidate{{ID: "a", Provider: provider}}, accounts(a), now, defaults)[0]; !p.UseUpBy.IsZero() || p.Reason != "Ordered by weekly reset" {
			t.Errorf("%s: a saved reset shouldn't hurry the account: %+v", provider, p)
		}
		// In its own week it does set the deadline.
		a.week.resetAt = at("Dec 27 12:00")
		if p := rank([]candidate{{ID: "a", Provider: provider}}, accounts(a), at("Dec 21 12:00"), defaults)[0]; p.Resets[0].Action != resetBurn || provider == "claude" && !p.UseUpBy.Equal(at("Dec 25 12:00")) {
			t.Errorf("%s: in its week: %+v", provider, p)
		}
	}
	// Two that expire together: the first has to leave 48 hours for the second.
	a := withResets(weekOf("a", "codex", 40, "Dec 6 12:00"), full("Dec 5 12:00"), full("Dec 5 12:00"))
	if p := rank([]candidate{{ID: "a", Provider: "codex"}}, accounts(a), now, defaults)[0]; !p.UseUpBy.Equal(at("Dec 3 12:00")) {
		t.Errorf("chained resets: %v", p.UseUpBy)
	}
}

func TestResetActions(t *testing.T) {
	now := at("Dec 19 20:00")
	for name, c := range map[string]struct {
		a    account
		want string
	}{
		"used up with days left":             {withResets(weekOf("a", "codex", 98, "Dec 24 20:00"), full("Dec 22 20:00")), resetUse},
		"saved, but worth it early":          {withResets(weekOf("a", "codex", 99, "Dec 24 20:00"), full("Dec 31 20:00")), resetUse},
		"saved, and the week is nearly over": {withResets(weekOf("a", "codex", 99, "Dec 20 20:00"), full("Dec 31 20:00")), resetSave},
		"adds more after the weekly reset":   {withResets(weekOf("a", "codex", 99, "Dec 20 06:00"), full("Dec 25 20:00")), resetSave},
		"Claude, just after it too":          {withResets(weekOf("a", "claude", 99, "Dec 20 02:00"), full("Dec 21 23:00")), resetSave},
		"a model's limit used up":            {withResets(weekOf("a", "claude", 60, "Dec 23 20:00"), bankedReset{model: "m", modelUsed: 100, expiresAt: at("Dec 29 20:00")}), resetUse},
		"a model's limit, week nearly over":  {withResets(weekOf("a", "claude", 60, "Dec 20 20:00"), bankedReset{model: "m", modelUsed: 100, expiresAt: at("Dec 29 20:00")}), resetOther},
		"about to expire":                    {withResets(weekOf("a", "claude", 60, "Dec 23 20:00"), full("Dec 19 22:00")), resetUse},
		"expires before it can add much":     {withResets(weekOf("a", "claude", 2, "Dec 23 20:00"), full("Dec 19 21:00")), resetLow},
		"only at a limit":                    {withResets(weekOf("a", "claude", 60, "Dec 23 20:00"), bankedReset{weekly: true, needsLimit: true, expiresAt: at("Dec 19 22:00")}), resetBurn},
		"no expiry":                          {withResets(weekOf("a", "codex", 30, "Dec 23 20:00"), bankedReset{weekly: true}), resetSave},
		"one model only":                     {withResets(weekOf("a", "claude", 30, "Dec 23 20:00"), bankedReset{expiresAt: at("Dec 22 20:00")}), resetOther},
	} {
		if v := views(c.a, now); len(v) != 1 || v[0].Action != c.want {
			t.Errorf("%s: want %s, got %+v", name, c.want, v)
		}
	}
	if v := views(withResets(weekOf("a", "claude", 30, "Dec 23 20:00"), full("Dec 19 19:00")), now); len(v) != 0 {
		t.Errorf("an expired reset is gone: %+v", v)
	}
	// A reset too small to matter doesn't jump the account ahead.
	low := withResets(weekOf("low", "claude", 2, "Dec 25 20:00"), full("Dec 19 21:00"))
	if got := order(rank(cands("low", "soon"), accounts(low, weekOf("soon", "claude", 50, "Dec 22 20:00")), now, defaults)); got != "soon low" {
		t.Errorf("order = %s", got)
	}
	// Opening a week early is worth it when a reset would expire unused.
	idle := withResets(weekOf("idle", "claude", 0, "Dec 19 10:00"), full("Dec 23 20:00"))
	if got := order(rank(cands("late", "idle"), accounts(idle, weekOf("late", "claude", 50, "Dec 25 20:00")), now, defaults)); got != "idle late" {
		t.Errorf("order = %s", got)
	}
}

// With an account's week used up, its reset is used at once when that adds
// more than any hour in the week after the weekly reset. The simulation uses a
// week's quota up in weekLasts.
func TestUseNow(t *testing.T) {
	now, lasts := at("Dec 1 00:00"), weekLasts.Hours()
	hours := func(h int) time.Duration { return time.Duration(h) * time.Hour }
	resets := func(expiries ...int) (out []bankedReset) {
		for _, h := range expiries {
			out = append(out, bankedReset{weekly: true, expiresAt: now.Add(hours(h))})
		}
		return out
	}
	for _, provider := range []string{"claude", "codex"} {
		for left := 6; left < 168; left += 12 {
			never := simulate(provider, 1, left, -1, lasts)
			for expiry := 6; expiry <= left+168; expiry += 12 {
				first, later := simulate(provider, 1, left, 0, lasts)-never, 0.0
				for h := left; h < expiry; h++ {
					later = math.Max(later, simulate(provider, 1, left, h, lasts)-never)
				}
				if got := useNow(provider, hours(left), resets(expiry), now, false); got != (first >= later) && math.Abs(first-later) > 0.02 {
					t.Errorf("%s, %dh left, expires in %dh: %v, but now adds %.2f and later %.2f", provider, left, expiry, got, first, later)
				}
			}
		}
	}
	for _, c := range []struct {
		name      string
		left      int
		resets    []bankedReset
		othersOut bool
		want      bool
	}{
		{"one reset waits for the next week", 10, resets(110), true, false},
		{"with a second one it has to make room", 10, resets(110, 110), true, true},
		{"good for weeks, another account has quota", 120, resets(840), false, false},
		{"two good for weeks, another account has quota", 120, resets(336, 336), false, false},
		{"good for weeks, no other account has quota", 120, resets(840), true, true},
		{"good for weeks, the week is nearly over", 24, resets(840), true, false},
		{"no expiry", 120, []bankedReset{{weekly: true}}, false, false},
	} {
		if got := useNow("codex", hours(c.left), c.resets, now, c.othersOut); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

// A reset that is good for weeks is kept while another account of the provider
// has quota, or may have some.
func TestLongResetWaitsForTheOthers(t *testing.T) {
	now := at("Dec 1 12:00")
	a := withResets(weekOf("a", "codex", 99, "Dec 6 12:00"), full("Dec 31 12:00"))
	b := func(used float64, change func(b *account)) account {
		b := weekOf("b", "codex", used, "Dec 6 12:00")
		b.resets.readAt = now
		if change != nil {
			change(&b)
		}
		return b
	}
	for name, c := range map[string]struct {
		b    account
		want string
	}{
		"has quota":            {b(40, nil), resetSave},
		"is used up":           {b(99, nil), resetUse},
		"isn't read yet":       {account{id: "b", provider: "codex"}, resetSave},
		"has only headers":     {b(99, func(b *account) { b.resets.readAt = time.Time{} }), resetSave},
		"has no quota to read": {account{id: "b", provider: "codex", usage: usageState{err: errNoQuota.Error()}}, resetUse},
		"has only a 30-day limit": {func() account {
			b := monthlyCodex("b")
			b.usage.err = errNoQuota.Error()
			return b
		}(), resetUse},
		"just used a reset, so the reading is old": {b(99, func(b *account) { b.resets.usedAt = now.Add(-time.Minute) }), resetSave},
		"has a reset with an unread expiry": {b(99, func(b *account) {
			b.resets = resetState{list: []bankedReset{{weekly: true}}, readAt: now, err: "The provider returned HTTP 503"}
		}), resetSave},
		"has a reset that expires sooner": {b(99, func(b *account) { b.resets.list = []bankedReset{full("Dec 30 12:00")} }), resetSave},
		"has a reset that expires later":  {b(99, func(b *account) { b.resets.list = []bankedReset{full("Dec 31 18:00")} }), resetUse},
		"has one that can't be used": {b(99, func(b *account) {
			b.resets.list = []bankedReset{{weekly: true, unusable: true, expiresAt: at("Dec 30 12:00")}}
		}), resetUse},
		"is of another provider": {b(40, func(b *account) { b.provider = "claude" }), resetUse},
		"is disabled":            {b(40, func(b *account) { b.disabled = true }), resetUse},
	} {
		p := find(rank([]candidate{{ID: "a", Provider: "codex"}}, accounts(a, c.b), now, defaults), "a")
		if p.Resets[0].Action != c.want {
			t.Errorf("the other account %s: want %s, got %+v", name, c.want, p.Resets[0])
		}
	}
}

// By hand the same rules hold: one reset at a time, none right after another,
// and one that would expire first is used even when it adds little.
func TestAdviceByHand(t *testing.T) {
	now := at("Dec 19 20:00")
	model := func(left int) bankedReset {
		return bankedReset{id: "g", left: left, model: "m", modelUsed: 100, expiresAt: at("Dec 29 20:00")}
	}
	justUsed := func(a account) account {
		a.resets.usedAt = now.Add(-time.Minute)
		return a
	}
	for name, c := range map[string]struct {
		a    account
		want string
	}{
		"two for one model":       {withResets(weekOf("a", "claude", 60, "Dec 23 20:00"), model(2), model(1)), "use scoped"},
		"a minute after a reset":  {justUsed(withResets(weekOf("a", "claude", 100, "Dec 21 12:00"), full("Dec 21 02:00"))), "burn"},
		"and for one model":       {justUsed(withResets(weekOf("a", "claude", 60, "Dec 23 20:00"), model(1))), "scoped"},
		"expires before the week": {withResets(weekOf("a", "codex", 100, "Dec 20 08:00"), full("Dec 20 02:00")), "use"},
		"the first is refused":    {withResets(weekOf("a", "codex", 100, "Dec 23 20:00"), bankedReset{weekly: true, unusable: true, expiresAt: at("Dec 22 20:00")}, full("Dec 23 10:00")), "burn use"},
	} {
		var got []string
		for _, v := range views(c.a, now) {
			got = append(got, v.Action)
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("%s: want %s, got %s", name, c.want, s)
		}
	}
}

// simulate is the quota used in weeks, hour by hour, when a week's quota lasts
// that many hours and the reset is used at hour use, or never when use is
// negative. Codex moves later weeks, so the total is averaged over every end
// hour in the seventh week.
func simulate(provider string, used float64, left, use int, lasts float64) float64 {
	const week = 168
	quota, sum, ends, next := 1-used, 0.0, 0.0, left
	for h := 0; h < 7*week; h++ {
		if h >= 6*week {
			ends += sum
		}
		if h == next {
			quota, next = 1, next+week
		}
		if h == use {
			quota = 1
			if provider == "codex" {
				next = h + week
			}
		}
		u := math.Min(quota, 1/lasts)
		quota, sum = quota-u, sum+u
	}
	return ends / week
}

// The plan against a simulation that uses quota at full speed and tries every
// hour to use the reset in.
func TestPlanMatchesSimulation(t *testing.T) {
	now, burn := at("Dec 1 00:00"), weekBurn.Hours()
	for _, provider := range []string{"claude", "codex"} {
		for _, used := range []float64{0, 0.25, 0.5, 0.75, 1} {
			for left := 12; left <= 156; left += 24 {
				never := simulate(provider, used, left, -1, burn)
				for expiry := 6; expiry <= left; expiry += 18 {
					best := 0.0
					for h := 0; h < expiry; h++ {
						best = math.Max(best, simulate(provider, used, left, h, burn)-never)
					}
					w := window{known: true, used: used * 100, resetAt: now.Add(time.Duration(left) * time.Hour)}
					p := planResets(provider, w, true, []bankedReset{{weekly: true, expiresAt: now.Add(time.Duration(expiry) * time.Hour)}}, now)
					if p.worth == 0 && best < resetMinWorth+0.03 {
						continue
					}
					if math.Abs(p.worth-best) > 0.03 {
						t.Errorf("%s used %.0f%%, %dh left, expires in %dh: plan %.2f, simulation %.2f", provider, used*100, left, expiry, p.worth, best)
					}
				}
			}
		}
	}
}

const claudeResetsJSON = `{"five_hour":{"utilization":2,"resets_at":null},"seven_day":{"utilization":33,"resets_at":"2026-12-26T03:00:00Z"},"cedar_ember":{"eligible":true,"grants":[
	{"label":"Fable","resets_left":1,"ends_at":"2027-03-09T07:59:00Z","clears":["five_hour","seven_day_overage_included"],"percent_used":{"five_hour":47,"seven_day_overage_included":12.5,"seven_day":null}},
	{"label":"Full","resets_left":2,"starts_at":"2026-12-21T19:00:00Z","ends_at":"2026-12-25T07:59:00Z","clears":["five_hour","seven_day"]},
	{"label":"Used","resets_left":0,"ends_at":"2026-12-25T07:59:00Z","clears":["seven_day"]},
	{"label":"Paused","resets_left":1,"paused":true,"clears":["seven_day"]}]}}`

func TestParseResets(t *testing.T) {
	now := at("Dec 22 17:00")
	a, err := parseUsage("claude", []byte(claudeResetsJSON), now)
	if l := a.resets.list; err != nil || len(l) != 3 || l[0].label != "Full" || !l[0].weekly || !l[0].expiresAt.Equal(at("Dec 25 13:29")) || l[2].label != "Fable" || l[2].weekly {
		t.Errorf("claude: %+v %v", a.resets, err)
	}
	if l := a.resets.list; l[0].model != "" || l[2].model != "seven_day_overage_included" || l[2].modelUsed != 12.5 {
		t.Errorf("a model's own limit: %+v", l)
	}
	if a, err := parseUsage("claude", []byte(strings.Replace(claudeResetsJSON, `{"five_hour":47,"seven_day_overage_included":12.5,"seven_day":null}`, `"new shape"`, 1)), now); err != nil || len(a.resets.list) != 3 || a.resets.list[2].modelUsed != 0 {
		t.Errorf("unreadable use of a model's limit: %+v %v", a.resets, err)
	}
	for _, body := range []string{strings.Replace(claudeResetsJSON, `"eligible":true`, `"eligible":false`, 1), `{"seven_day":{"utilization":1},"cedar_ember":null}`, `{"seven_day":{"utilization":1},"cedar_ember":"new shape"}`} {
		if a, err := parseUsage("claude", []byte(body), now); err != nil || len(a.resets.list) != 0 || !a.week.known {
			t.Errorf("%s: %+v %v", body, a, err)
		}
	}
	list, err := parseCodexResets([]byte(`{"credits":[
		{"reset_type":"codex_rate_limits","status":"available","is_supported_by_plan":true,"expires_at":"2026-12-26T05:07:39.734106Z","title":"Full reset (Weekly + 5 hr)"},
		{"reset_type":"codex_rate_limits","status":"available","expires_at":null},
		{"reset_type":"codex_rate_limits","status":"redeemed"},
		{"reset_type":"codex_rate_limits","status":"available","is_supported_by_plan":false}]}`))
	if err != nil || len(list) != 2 || !list[0].weekly || list[0].expiresAt.IsZero() || !list[1].expiresAt.IsZero() {
		t.Errorf("codex: %+v %v", list, err)
	}
	for _, body := range []string{"", "null", "{}", `{"credits":7}`} {
		if _, err := parseCodexResets([]byte(body)); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestCodexResetDetails(t *testing.T) {
	details := `{"credits":[{"reset_type":"codex_rate_limits","status":"available","expires_at":"2026-12-26T05:07:39Z"}]}`
	count, status, asked := "1", 200, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ URL string }
		json.NewDecoder(r.Body).Decode(&req)
		body, code := `{"rate_limit":{"secondary_window":{"used_percent":25,"limit_window_seconds":604800}},"rate_limit_reset_credits":{"available_count":`+count+`}}`, 200
		if req.URL == codexResetsURL {
			asked++
			body, code = details, status
		}
		json.NewEncoder(w).Encode(map[string]any{"status_code": code, "body": body})
	}))
	defer srv.Close()
	a := account{id: "a", provider: "codex", authIndex: "i"}
	check := func() {
		r, err := fetchUsage(context.Background(), settings{key: "management", url: srv.URL}, a)
		if err != nil {
			t.Fatal(err)
		}
		a.applyUsage(r, err, time.Now(), 5*time.Minute)
	}
	check()
	want := at("Dec 26 10:37").Add(39 * time.Second)
	if l := a.resets.list; len(l) != 1 || !l[0].expiresAt.Equal(want) || a.resets.err != "" {
		t.Fatalf("details: %+v", a.resets)
	}
	// A failed detail request keeps the quota and the expiry already known.
	status = 500
	check()
	if l := a.resets.list; a.week.used != 25 || len(l) != 1 || !l[0].expiresAt.Equal(want) || a.resets.err != "The provider returned HTTP 500" {
		t.Fatalf("failed details: %+v", a)
	}
	// With no resets there is nothing more to ask.
	count, asked = "0", 0
	check()
	if asked != 0 || len(a.resets.list) != 0 || a.resets.err != "" {
		t.Fatalf("no resets: %d %+v", asked, a.resets)
	}
}

func TestResetsAreRereadBehindFreshHeaders(t *testing.T) {
	now := at("Dec 19 20:00")
	fresh := window{known: true, used: 10, observedAt: now, source: "headers"}
	a := account{id: "a", provider: "claude", short: fresh, week: fresh, resets: resetState{readAt: now.Add(-resetRefresh)}}
	if !a.usageDue(now, 5*time.Minute) || a.usageDue(now, 0) || a.usageDue(now.Add(-time.Second), 5*time.Minute) {
		t.Error("resets should be reread every half hour, and not with provider checks off")
	}
}

// A used Claude reset keeps the weekly reset time, so a refusal from before
// it would otherwise hold the account back until then.
func TestResetLiftsRefusal(t *testing.T) {
	now := at("Dec 19 20:00")
	f := authFile{ID: "a", Provider: "claude"}
	f.Quota.ObservedAt = now
	f.Quota.Signals = map[string]string{
		"anthropic-ratelimit-unified-status":         "rejected",
		"anthropic-ratelimit-unified-7d-status":      "rejected",
		"anthropic-ratelimit-unified-7d-utilization": "1",
		"anthropic-ratelimit-unified-7d-reset":       "1798254000", // Dec 26 08:30
	}
	a := accountFrom(f)
	if p := rank(cands("a"), accounts(a), now, defaults)[0]; p.Group != groupHeldBack {
		t.Fatalf("refused: %+v", p)
	}
	later := now.Add(time.Hour)
	reading, err := parseUsage("claude", []byte(`{"seven_day":{"utilization":0,"resets_at":"2026-12-26T03:00:00Z"}}`), later)
	if err != nil {
		t.Fatal(err)
	}
	a.merge(reading)
	// The next account list still carries the old headers.
	again := accountFrom(f)
	again.merge(a)
	for _, x := range []account{a, again} {
		if p := rank(cands("a"), accounts(x), later, defaults)[0]; p.Group != groupReady || p.Week.UsedPercent != 0 {
			t.Errorf("after the reset: %+v", p)
		}
	}
}

func TestPaceCountsFromTheRefill(t *testing.T) {
	now := at("Dec 22 08:30")
	week := window{known: true, used: 10, resetAt: at("Dec 26 08:30"), length: weekLength}
	h := []sample{{at("Dec 20 08:30"), 60, 0}, {at("Dec 21 08:20"), 97, 0}, {at("Dec 21 08:30"), 0, 0}, {at("Dec 22 08:20"), 10, 0}}
	r := lastRefill(h, week, now)
	if !r.Equal(at("Dec 21 08:30")) {
		t.Fatalf("refill at %v", r)
	}
	w := view(week, true)
	w.RefilledAt = r
	w.project(h, now, 45, time.Hour)
	if w.Unused == nil || *w.Unused != 50 || !w.GateAt.Equal(at("Dec 25 20:30")) {
		t.Errorf("10%% a day from the refill leaves 50%%: %v %v", *w.Unused, w.GateAt)
	}
	// The week's own start isn't a refill, and a point of rounding isn't either.
	for _, h := range [][]sample{{{at("Dec 19 08:20"), 90, 0}, {at("Dec 19 08:30"), 0, 0}}, {{at("Dec 20 08:30"), 33, 0}, {at("Dec 20 08:40"), 32, 0}}, nil} {
		if r := lastRefill(h, week, now); !r.IsZero() {
			t.Errorf("no refill in %v: %v", h, r)
		}
	}
}

func TestForecastSeesAResetExpire(t *testing.T) {
	now := at("Dec 19 20:00")
	// a leads only because of its reset, which expires in 20 hours.
	a := withResets(weekOf("a", "claude", 50, "Dec 26 20:00"), full("Dec 20 16:00"))
	b := weekOf("b", "claude", 10, "Dec 22 20:00")
	cs, m := cands("a", "b"), accounts(a, b)
	p := providerRanking{Places: rank(cs, m, now, defaults), Next: "a"}
	if order(p.Places) != "a b" {
		t.Fatalf("order = %s", order(p.Places))
	}
	p.forecast(cs, m, nil, now, defaults)
	if p.Switch == nil || p.Switch.Window != "banked reset" || p.Switch.To != "b" || !p.Switch.At.Equal(at("Dec 20 16:00")) {
		t.Errorf("switch: %+v", p.Switch)
	}
}
