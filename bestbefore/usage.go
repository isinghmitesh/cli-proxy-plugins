package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	// Claude Code asks with cedar_ember=1 to get banked resets in the answer.
	claudeUsageURL = "https://api.anthropic.com/api/oauth/usage?cedar_ember=1&skip_spend=1"
	codexUsageURL  = "https://chatgpt.com/backend-api/wham/usage"
	codexResetsURL = "https://chatgpt.com/backend-api/wham/rate-limit-reset-credits"
)

const (
	clickSkips    = time.Minute     // a click on Refresh skips accounts with a reading this new
	clickLasts    = 2 * time.Minute // and its checks that haven't run by then are dropped
	maxRetryAfter = 24 * time.Hour
)

// usageState is about an account's last provider check.
type usageState struct {
	last     time.Time
	failures int
	err      string
	next     time.Time // no check before this, also not for a click: the retry time, or when the provider said to come back
	told     time.Time // only when the provider said to come back
}

func (a account) sameCredential(b account) bool {
	return a.id == b.id && a.provider == b.provider && a.authIndex == b.authIndex && a.accountID == b.accountID && a.apiKey == b.apiKey
}

func (a *account) merge(other account) {
	reset := false
	newer := func(current, incoming window) window {
		if incoming.known && (!current.known || incoming.observedAt.After(current.observedAt)) {
			current, incoming = incoming, current
		}
		// A reading with a reset but no use keeps the use from an older reading of the same window.
		if current.missingUse && incoming.known && !incoming.missingUse && incoming.resetAt.After(current.observedAt) {
			current.used, current.missingUse = incoming.used, false
			current.observedAt, current.source = incoming.observedAt, incoming.source
		}
		// A refusal seen before a reset refilled the window is over.
		if refilled(incoming, current) {
			reset = true
			return current
		}
		// Claude usage reports utilization, not whether requests were rejected.
		if a.provider == "claude" && current.source == "provider" && incoming.blocked && incoming.resetAt.After(current.observedAt) {
			current.blocked = true
			current.resetAt = incoming.resetAt
		}
		return current
	}
	a.short = newer(a.short, other.short)
	a.week = newer(a.week, other.week)
	if other.observedAt.After(a.observedAt) {
		a.observedAt = other.observedAt
		if reset {
			a.blocked, a.blockedUntil = false, time.Time{}
		}
		if a.provider != "claude" || (other.short.source != "provider" && other.week.source != "provider") {
			a.blocked, a.blockedUntil = other.blocked, other.blockedUntil
		}
	}
}

// mayCheck reports whether the worker checks this account at all.
func (a account) mayCheck() bool { return readsQuota(a.provider) && !a.apiKey && !a.disabled }

// usageDue reports whether the worker checks this account by itself now.
func (a account) usageDue(now time.Time, interval time.Duration) bool {
	if interval == 0 || !a.mayCheck() || now.Before(a.usage.next) || now.Sub(a.usage.last) < interval {
		return false
	}
	for _, w := range []window{a.short, a.week} {
		if !w.known || w.missingUse || now.Sub(w.observedAt) >= interval {
			return true
		}
	}
	// Headers keep the windows fresh but say nothing about resets.
	return now.Sub(a.resets.readAt) >= resetRefresh
}

// clickDue reports whether a click on Refresh still waits for this account's
// check. It is false once the account was checked after the click, whether that
// worked or not.
func (a account) clickDue(clicked time.Time) bool {
	if !a.mayCheck() || !a.usage.last.Before(clicked) {
		return false
	}
	newest := a.short.observedAt
	if a.week.observedAt.After(newest) {
		newest = a.week.observedAt
	}
	// Go compares times by a clock that stops while the computer sleeps. Round
	// takes the wall clock, so a reading from before the sleep isn't new.
	clicked = clicked.Round(0)
	return clicked.Sub(newest) > clickSkips && !clicked.Before(a.usage.next)
}

// nextUsage picks the account to check now, the one whose last check is the
// longest ago. Its id is empty when none is due. It also counts the accounts
// that wait for a check a click on Refresh asked for, or for their first check
// since the plugin started. The status page follows that count until it is 0,
// so it has to come from the same rules as the choice. The caller holds st.
func nextUsage(now time.Time) (next account, waiting int) {
	interval := st.cfg.usageRefresh
	if st.stopped || interval == 0 || st.snap == nil || now.Sub(st.snap.fetchedAt) > staleAfter(st.cfg) || st.lastErr != "" {
		return next, 0
	}
	for _, id := range st.snap.order {
		a := st.snap.accounts[id]
		click := now.Sub(st.clicked) < clickLasts && a.clickDue(st.clicked)
		due := a.usageDue(now, interval)
		if click || due && a.usage.last.IsZero() {
			waiting++
		}
		if (click || due) && (next.id == "" || a.usage.last.Before(next.usage.last)) {
			next = a
		}
	}
	return next, waiting
}

// One worker spaces out requests even when every credential starts cold.
func pollUsage(ctx context.Context, s settings) {
	for ctx.Err() == nil {
		st.Lock()
		expiring, reset, use := nextAutoUse(time.Now())
		a, _ := nextUsage(time.Now())
		st.Unlock()
		if use {
			useReset(ctx, s, expiring, reset)
		} else if a.id != "" {
			reading, err := fetchUsage(ctx, s, a)
			if ctx.Err() != nil {
				return
			}
			st.Lock()
			keepUsage(s, a, reading, err)
			st.Unlock()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// keepUsage applies a provider check to the account it was for, and returns
// the account. ok is false when it was removed, replaced or disabled since.
// The caller holds st.
func keepUsage(s settings, a, reading account, err error) (current account, ok bool) {
	current = st.snap.accounts[a.id]
	if !current.sameCredential(a) || current.disabled {
		return current, false
	}
	current.applyUsage(reading, err, time.Now(), s.usageRefresh)
	st.snap.accounts[a.id] = current
	return current, true
}

func (a *account) applyUsage(reading account, err error, now time.Time, interval time.Duration) {
	next := reading.usage.next
	if err != nil {
		a.usage.err = err.Error()
		a.usage.failures = min(a.usage.failures+1, 6)
		if retry := now.Add(min(interval<<a.usage.failures, max(time.Hour, interval))); retry.After(next) {
			next = retry
		}
	} else {
		a.usage = usageState{}
		// Without the details, the expiries read last time still hold as
		// long as the number of resets hasn't changed.
		if reading.resets.err != "" && len(reading.resets.list) == len(a.resets.list) {
			reading.resets.list = a.resets.list
		}
		// One fewer than before, so someone used one.
		reading.resets.usedAt = a.resets.usedAt
		if left := slices.DeleteFunc(slices.Clone(a.resets.list), func(r bankedReset) bool { return !r.expiresAt.IsZero() && !r.expiresAt.After(now) }); len(left) > len(reading.resets.list) {
			reading.resets.usedAt = now
		}
		a.resets = reading.resets
		a.merge(reading)
	}
	a.usage.last, a.usage.next, a.usage.told = now, next, reading.usage.next
}

// fetchUsage asks an account's provider for its quota. The answer's usage.next
// is set, with or without an error, when the provider said when to come back.
func fetchUsage(ctx context.Context, s settings, a account) (account, error) {
	if a.authIndex == "" {
		return account{}, errors.New("The core did not supply an auth_index")
	}
	url := claudeUsageURL
	switch a.provider {
	case "claude":
	case "codex":
		url = codexUsageURL
	default:
		return account{}, errors.New("Unsupported provider")
	}
	h := a.headers()
	body, next, err := apiCall(ctx, s, a.authIndex, url, h)
	if err != nil {
		return account{usage: usageState{next: next}}, err
	}
	reading, err := parseUsage(a.provider, body, time.Now())
	if err != nil || a.provider != "codex" || len(reading.resets.list) == 0 {
		return reading, err
	}
	// Codex's usage has only the number of resets. Losing their expiries
	// doesn't lose the quota reading.
	body, reading.usage.next, err = apiCall(ctx, s, a.authIndex, codexResetsURL, h)
	if err == nil {
		var list []bankedReset
		if list, err = parseCodexResets(body); err == nil {
			reading.resets.list = list
			reading.resets.sort()
		}
	}
	if err != nil {
		reading.resets.err = err.Error()
	}
	return reading, nil
}

// headers are what the account's provider expects on a request. The core puts
// the token in.
func (a account) headers() map[string]string {
	h := map[string]string{"Authorization": "Bearer $TOKEN$", "Content-Type": "application/json"}
	switch a.provider {
	case "claude":
		h["anthropic-beta"] = "oauth-2025-04-20"
		h["Accept"] = "application/json"
		h["User-Agent"] = "claude-cli/2.1.280 (external, cli)"
	case "codex":
		h["User-Agent"] = "codex-tui/0.149.1 (Mac OS 26.5.2; arm64) iTerm.app/3.6.11 (codex-tui; 0.149.1)"
		if a.accountID != "" {
			h["Chatgpt-Account-Id"] = a.accountID
		}
	}
	return h
}

// apiCall has the core send a GET to a provider with the account's token.
func apiCall(ctx context.Context, s settings, authIndex, url string, h map[string]string) (body []byte, next time.Time, err error) {
	return apiSend(ctx, httpClient, s, map[string]any{"auth_index": authIndex, "method": "GET", "url": url, "header": h})
}

// apiSend has the core send a request to a provider, and returns the
// provider's answer. next is when a provider that answered HTTP 429 allows
// another request, if it said so.
func apiSend(ctx context.Context, client *http.Client, s settings, call map[string]any) (body []byte, next time.Time, err error) {
	key, err := s.managementKey()
	if err != nil {
		return nil, next, err
	}
	payload, err := json.Marshal(call)
	if err != nil {
		return nil, next, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/v8/management/requests/api-call", bytes.NewReader(payload))
	if err != nil {
		return nil, next, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, next, errors.New("Could not reach the core's api-call route")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, next, fmt.Errorf("The core's api-call route returned HTTP %d", resp.StatusCode)
	}
	var reply struct {
		Status int         `json:"status_code"`
		Header http.Header `json:"header"`
		Body   string      `json:"body"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&reply); err != nil || reply.Status == 0 {
		return nil, next, errors.New("The core returned an invalid api-call response")
	}
	if reply.Status == http.StatusTooManyRequests {
		next = retryAfter(reply.Header.Get("Retry-After"), time.Now())
	}
	if reply.Status/100 != 2 {
		return nil, next, fmt.Errorf("The provider returned HTTP %d", reply.Status)
	}
	return []byte(reply.Body), next, nil
}

// retryAfter reads a Retry-After header, which holds seconds or an HTTP date.
// The answer is at most a day away, and zero when the header says nothing.
func retryAfter(v string, now time.Time) time.Time {
	at, err := http.ParseTime(v)
	if sec, ok := number(strings.TrimSpace(v)); ok {
		at = now.Add(time.Duration(min(sec, maxRetryAfter.Seconds()) * float64(time.Second)))
	} else if err != nil {
		return time.Time{}
	}
	if limit := now.Add(maxRetryAfter); at.After(limit) {
		return limit
	}
	return at
}

// Codex has returned both snake_case and camelCase keys, and numbers as strings.
type usageFields map[string]json.RawMessage

func (f usageFields) value(key, alt string) json.RawMessage {
	if v := f[key]; v != nil {
		return v
	}
	return f[alt]
}

func (f usageFields) object(key, alt string) usageFields {
	var v usageFields
	_ = json.Unmarshal(f.value(key, alt), &v)
	return v
}

func (f usageFields) numeric(key, alt string) string {
	var n json.Number
	_ = json.Unmarshal(f.value(key, alt), &n)
	return n.String()
}

// errNoQuota is what an account without a 5-hour or weekly limit gets.
var (
	errNoQuota    = errors.New("The provider returned no readable 5-hour or weekly quota")
	errUnreadable = errors.New("The provider returned no readable answer")
)

func parseUsage(provider string, body []byte, now time.Time) (account, error) {
	a := account{observedAt: now, resets: resetState{readAt: now}}
	switch provider {
	case "claude":
		type limit struct {
			Used  json.Number `json:"utilization"`
			Reset time.Time   `json:"resets_at"`
		}
		var data struct {
			Short limit `json:"five_hour"`
			Week  limit `json:"seven_day"`

			Resets json.RawMessage `json:"cedar_ember"`
		}
		if json.Unmarshal(body, &data) != nil {
			return account{}, errUnreadable
		}
		read := func(l limit, length time.Duration) window {
			u, ok := number(l.Used.String())
			return window{known: ok, used: u, resetAt: l.Reset, length: length}
		}
		a.short, a.week = read(data.Short, shortLength), read(data.Week, weekLength)
		a.resets.list = parseClaudeResets(data.Resets)
		a.resets.sort()
	case "codex":
		var root usageFields
		if json.Unmarshal(body, &root) != nil {
			return account{}, errUnreadable
		}
		limits := root.object("rate_limit", "rateLimit")
		a.blocked = string(limits["allowed"]) == "false" || string(limits.value("limit_reached", "limitReached")) == "true"
		for i, name := range []string{"primary", "secondary"} {
			fields := limits.object(name+"_window", name+"Window")
			used, ok := number(fields.numeric("used_percent", "usedPercent"))
			if !ok {
				continue
			}
			w := window{known: true, used: used}
			if t, ok := unixTime(fields.numeric("reset_at", "resetAt")); ok {
				w.resetAt = t
			} else if sec, ok := number(fields.numeric("reset_after_seconds", "resetAfterSeconds")); ok {
				w.resetAt = now.Add(time.Duration(sec * float64(time.Second)))
			}
			sec, ok := number(fields.numeric("limit_window_seconds", "limitWindowSeconds"))
			a.setCodexWindow(w, i, sec/60, ok)
		}
		// fetchUsage fills in the expiries.
		n, _ := number(root.object("rate_limit_reset_credits", "rateLimitResetCredits").numeric("available_count", "availableCount"))
		for range min(int(n), maxResets) {
			a.resets.list = append(a.resets.list, bankedReset{weekly: true})
		}
	}
	if !a.hasData() {
		return account{}, errNoQuota
	}
	for _, w := range []*window{&a.short, &a.week} {
		if w.known {
			w.observedAt, w.source = now, "provider"
		}
	}
	return a, nil
}
