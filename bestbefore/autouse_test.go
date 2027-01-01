package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	lags     bool          // the weekly use stays as it was after a reset
	model    float64       // Claude's reset is for a model with this percent of its weekly limit used; 0 for a full one
	others   string        // more accounts, as the core lists them
	grants   string        // more of Claude's grants
	noWeek   bool          // the usage leaves out the weekly window
	unusable bool          // Claude says the reset can't be used right now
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
	switch r.URL.Path {
	case "/v8/management/credentials":
		fmt.Fprintf(w, `{"files":[{"id":"a","label":"alex","provider":%q,"auth_index":"i"}%s]}`, p.provider, p.others)
		return
	case "/v8/management/routing/cooldown/reset":
		p.cleared = append(p.cleared, req.Index)
		return
	case "/v8/management/requests/api-call":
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
			p.left--
			if !p.lags {
				p.used, p.model = 0, min(p.model, 1)
			}
		}
	case req.URL == claudeUsageURL:
		p.reads++
		clears := "seven_day"
		if p.model > 0 {
			clears += "_overage_included"
		}
		body = fmt.Sprintf(`{"five_hour":{"utilization":10},"seven_day":{"utilization":%v,"resets_at":%q},"cedar_ember":{"eligible":true,"grants":[{"id":"g1","label":"Full","resets_left":%d,"ends_at":%q,"clears":[%q],"percent_used":{%q:%v},"usable_now":%v}%s]}}`,
			p.used, resetAt.Format(time.RFC3339), p.left, p.expires.Format(time.RFC3339), clears, clears, p.model, !p.unusable, p.grants)
		if p.noWeek {
			body = strings.Replace(body, "seven_day", "unknown", 1)
		}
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
			credits = append(credits, fmt.Sprintf(`{"id":"c%d","reset_type":"codex_rate_limits","status":"available","expires_at":%q}`, p.left-1-i, p.expires.Format(time.RFC3339)))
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
	st.snap.fetchedAt = now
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
			p.used = 60
			s := p.read(t, true)
			if try(s, p.expires.Add(-autoUseLead-time.Second)) {
				t.Fatal("used a reset of a week that isn't used up more than 10 minutes before the expiry")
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
			if r := results(); len(r) != 1 || r[0].Outcome != autoUsed || r[0].Label != "alex" || r[0].Note != whyExpiring {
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

// A reset is used as soon as the limit it refills is used up, or kept when it
// adds more later.
func TestAutoUseWhenUsedUp(t *testing.T) {
	const day = 24 * time.Hour
	other := func(used int) string {
		return fmt.Sprintf(`,{"id":"b","provider":"codex","quota":{"observed_at":%q,"signals":{"x-codex-secondary-used-percent":"%d","x-codex-secondary-reset-at":"%d","x-codex-secondary-window-minutes":"10080"}}}`,
			time.Now().Format(time.RFC3339), used, time.Now().Add(3*day).Unix())
	}
	for _, c := range []struct {
		name, provider string
		used, model    float64
		week, expires  time.Duration
		others         string
		why            string // empty when it's kept
		actionIfKept   string
	}{
		{name: "codex, expires before the weekly reset", provider: "codex", used: 100, week: 5 * day, expires: 3 * day, why: whyWeek},
		{name: "claude, expires an hour before the weekly reset", provider: "claude", used: 98, week: 5 * day, expires: 5*day - time.Hour, why: whyWeek},
		{name: "the week isn't used up", provider: "claude", used: 97, week: 2 * day, expires: 2*day - time.Hour, actionIfKept: resetBurn},
		{name: "expires after the weekly reset, days left", provider: "codex", used: 100, week: 3 * day, expires: 9 * day, why: whyWeek},
		{name: "expires after the weekly reset, hours left", provider: "codex", used: 100, week: 10 * time.Hour, expires: 6 * day, actionIfKept: resetSave},
		{name: "good for weeks, another account has quota", provider: "codex", used: 100, week: 5 * day, expires: 35 * day, others: other(40), actionIfKept: resetSave},
		{name: "good for weeks, the others are used up", provider: "codex", used: 100, week: 5 * day, expires: 35 * day, others: other(99), why: whyWeek},
		{name: "a new week that still reports the old use", provider: "codex", used: 100, week: 7*day - time.Hour, expires: 3 * day, actionIfKept: resetBurn},
		{name: "good for weeks, another account isn't read yet", provider: "codex", used: 100, week: 5 * day, expires: 35 * day, others: `,{"id":"b","provider":"codex","auth_index":"j"}`, actionIfKept: resetSave},
		{name: "a model's limit is used up", provider: "claude", used: 60, model: 99, week: 5 * day, expires: 70 * day, why: whyModel},
		{name: "a model's limit isn't used up", provider: "claude", used: 100, model: 40, week: 5 * day, expires: 70 * day, actionIfKept: resetOther},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := startResetProvider(t, c.provider)
			p.used, p.model, p.week, p.expires, p.others = c.used, c.model, c.week, time.Now().Add(c.expires).Truncate(time.Second), c.others
			s := p.read(t, true)
			st.Lock()
			if b, ok := st.snap.accounts["b"]; ok && b.week.known {
				b.resets.readAt = time.Now()
				st.snap.accounts["b"] = b
			}
			st.Unlock()
			view := report(time.Now()).Providers[0].Places
			tried := try(s, time.Now())
			if c.why == "" {
				if tried || len(p.sent) != 0 || find(view, "a").Resets[0].Action != c.actionIfKept {
					t.Errorf("sent %v, page says %+v", p.sent, find(view, "a").Resets)
				}
				return
			}
			if r := results(); len(p.sent) != 1 || len(r) != 1 || r[0].Outcome != autoUsed || r[0].Note != c.why {
				t.Errorf("sent %v, results %+v", p.sent, r)
			}
			if find(view, "a").Resets[0].Action != resetUse {
				t.Errorf("page says %+v", find(view, "a").Resets)
			}
		})
	}
}

// By hand a reset is also due near its best moment, because its owner may not
// be there when the week runs out. The plugin is, so it waits for that.
func TestDueByHandAndAutomatically(t *testing.T) {
	for auto, want := range map[bool]string{false: resetUse, true: resetBurn} {
		p := startResetProvider(t, "claude")
		p.used, p.week, p.expires = 70, 49*time.Hour, time.Now().Add(48*time.Hour).Truncate(time.Second)
		s := p.read(t, auto)
		if v := report(time.Now()).Providers[0].Places[0].Resets[0]; v.Action != want || v.AutoEarly != auto || try(s, time.Now()) {
			t.Errorf("auto_use_resets %v: %+v", auto, v)
		}
	}
}

// After a reset the provider can go on reporting the old use. That must not
// cost the next one, whoever used the first.
func TestAutoUseWaitsForTheRefill(t *testing.T) {
	for _, provider := range []string{"claude", "codex"} {
		for _, byHand := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, by hand %v", provider, byHand), func(t *testing.T) {
				p := startResetProvider(t, provider)
				p.left, p.lags, p.expires = 2, true, time.Now().Add(72*time.Hour).Truncate(time.Second)
				s := p.read(t, true)
				want := 1
				if byHand {
					p.left, want = 1, 0
				} else if !try(s, time.Now()) {
					t.Fatal("didn't use the first")
				}
				st.Lock()
				a := st.snap.accounts["a"]
				st.Unlock()
				reading, err := fetchUsage(context.Background(), s, a)
				st.Lock()
				keepUsage(s, a, reading, err)
				st.Unlock()
				if try(s, time.Now()) || len(p.sent) != want {
					t.Errorf("sent %v", p.sent)
				}
				st.Lock()
				a = st.snap.accounts["a"]
				a.resets.usedAt = a.resets.usedAt.Add(-resetPause)
				st.snap.accounts["a"] = a
				st.Unlock()
				if !try(s, time.Now()) || len(p.sent) != want+1 {
					t.Errorf("never uses the second: %v", p.sent)
				}
			})
		}
	}
}

// The provider's own reading decides. The headers alone can't spend a reset
// before its last minutes.
func TestAutoUseEarlyReadsFirst(t *testing.T) {
	for _, provider := range []string{"claude", "codex"} {
		for name, change := range map[string]func(p *resetProvider){
			"used by hand":         func(p *resetProvider) { p.left, p.used = 0, 0 },
			"the week isn't out":   func(p *resetProvider) { p.used = 97 },
			"no weekly use":        func(p *resetProvider) { p.noWeek = true },
			"a new week has begun": func(p *resetProvider) { p.week = weekLength - time.Minute },
			"better kept by now":   func(p *resetProvider) { p.week = 5 * time.Hour },
			"it can't be used now": func(p *resetProvider) { p.unusable = provider == "claude"; p.noWeek = !p.unusable },
		} {
			t.Run(provider+", "+name, func(t *testing.T) {
				p := startResetProvider(t, provider)
				p.expires = time.Now().Add(72 * time.Hour).Truncate(time.Second)
				s := p.read(t, true)
				change(p)
				if !try(s, time.Now()) || len(p.sent) != 0 || len(results()) != 0 {
					t.Errorf("sent %v, results %+v", p.sent, results())
				}
				if try(s, time.Now().Add(autoUseRetry/2)) {
					t.Error("read the account again right away")
				}
			})
		}
	}
}

// Of two resets the first to expire goes first, also while it waits for its
// next try and when they refill different limits.
func TestAutoUseEarlyOneAtATime(t *testing.T) {
	for _, provider := range []string{"claude", "codex"} {
		p := startResetProvider(t, provider)
		p.left, p.expires, p.answers = 2, time.Now().Add(72*time.Hour).Truncate(time.Second), []string{""}
		p.grants = fmt.Sprintf(`,{"id":"model","resets_left":1,"ends_at":%q,"clears":["seven_day_overage_included"],"percent_used":{"seven_day_overage_included":100}}`, p.expires.Add(time.Hour).Format(time.RFC3339))
		s := p.read(t, true)
		try(s, time.Now())
		if try(s, time.Now().Add(2*time.Second)) || len(p.sent) != 1 {
			t.Fatalf("%s: went on to another: %v", provider, p.sent)
		}
		try(s, time.Now().Add(autoUseRetry+time.Second))
		if id := "request_id"; len(p.sent) != 2 || p.sent[0][id] != p.sent[1][id] || p.sent[0]["redeem_"+id] != p.sent[1]["redeem_"+id] {
			t.Errorf("%s: sent %v", provider, p.sent)
		}
	}
}

// Headers that come in during the check don't overrule the provider's answer.
func TestAutoUseEarlyIgnoresHeaders(t *testing.T) {
	p := startResetProvider(t, "codex")
	p.expires = time.Now().Add(72 * time.Hour).Truncate(time.Second)
	s := p.read(t, true)
	st.Lock()
	a := st.snap.accounts["a"]
	a.week.observedAt = time.Now().Add(time.Minute)
	st.snap.accounts["a"] = a
	st.Unlock()
	p.used = 97
	if !try(s, time.Now()) || len(p.sent) != 0 {
		t.Errorf("sent %v", p.sent)
	}
}

// With two accounts out, one refill is enough. A failed request for the first
// doesn't spend the other's reset, which is good for weeks.
func TestAutoUseOneAccountAtATime(t *testing.T) {
	p := startResetProvider(t, "codex")
	p.expires, p.answers = time.Now().Add(72*time.Hour).Truncate(time.Second), []string{""}
	p.others = `,{"id":"b","label":"b","provider":"codex","auth_index":"j"}`
	s := p.read(t, true)
	st.Lock()
	b := st.snap.accounts["a"]
	b.id, b.label, b.authIndex = "b", "b", "j"
	b.resets.list = []bankedReset{{id: "cb", weekly: true, expiresAt: time.Now().Add(35 * 24 * time.Hour)}}
	st.snap.accounts["b"] = b
	st.Unlock()
	for i, after := range []time.Duration{0, 2 * time.Second, autoUseRetry + time.Second, autoUseRetry + 3*time.Second} {
		if used := try(s, time.Now().Add(after)); used != (i%2 == 0) {
			t.Errorf("try %d: %v", i+1, used)
		}
	}
	if len(p.sent) != 2 || p.sent[0]["credit_id"] != "c0" || p.sent[1]["credit_id"] != "c0" || len(results()) != 1 {
		t.Errorf("sent %v, results %+v", p.sent, results())
	}
}

// While Claude says a due reset can't be used, the page says so.
func TestAutoUseUnusable(t *testing.T) {
	p := startResetProvider(t, "claude")
	p.unusable, p.expires = true, time.Now().Add(72*time.Hour).Truncate(time.Second)
	s := p.read(t, true)
	if try(s, time.Now()) || len(p.sent) != 0 {
		t.Errorf("sent %v", p.sent)
	}
	if v := report(time.Now()).Providers[0].Places[0].Resets[0]; v.AutoNote != heldUnusable || v.Action != resetUse {
		t.Errorf("page says %+v", v)
	}
}

// With days to go, a reset that can't be used is tried ever less often, and
// the last minutes keep their own pace.
func TestAutoUseSlowsDown(t *testing.T) {
	p := startResetProvider(t, "claude")
	p.expires = time.Now().Add(72 * time.Hour).Truncate(time.Second)
	p.answers = make([]string, 20)
	s := p.read(t, true)
	try(s, time.Now())
	for i, minutes := range []int{1, 2, 4, 8, 16, 32, 60, 60} {
		wait := time.Duration(minutes) * time.Minute
		if try(s, time.Now().Add(wait-time.Second)) || !try(s, time.Now().Add(wait+time.Second)) {
			t.Fatalf("wait %d isn't %v", i+1, wait)
		}
	}
	for i, r := range p.sent {
		if r["request_id"] != p.sent[0]["request_id"] {
			t.Errorf("request %d has another ID", i)
		}
	}
	st.Lock()
	next := st.autoUses[autoKey("a", st.snap.accounts["a"].resets.list[0].key())].next
	st.Unlock()
	if next.After(p.expires.Add(-autoUseLead)) {
		t.Error("waits into the last minutes")
	}
	// The next time it's due, days later, the waits start over.
	st.Lock()
	a := st.snap.accounts["a"]
	a.week.used = 10
	st.snap.accounts["a"] = a
	for _, u := range st.autoUses {
		u.sent = false
	}
	st.Unlock()
	try(s, time.Now().Add(3*time.Hour))
	if len(st.autoUses) != 0 {
		t.Error("remembers the waits of an earlier week")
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
