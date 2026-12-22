package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// Claude Code asks with cedar_ember=1 to get banked resets in the answer.
	claudeUsageURL = "https://api.anthropic.com/api/oauth/usage?cedar_ember=1&skip_spend=1"
	codexUsageURL  = "https://chatgpt.com/backend-api/wham/usage"
	codexResetsURL = "https://chatgpt.com/backend-api/wham/rate-limit-reset-credits"
)

type usageState struct {
	last     time.Time
	failures int
	err      string
	next     time.Time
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

func (a account) usageDue(now time.Time, interval time.Duration) bool {
	if interval == 0 || !readsQuota(a.provider) || a.apiKey || a.disabled || now.Before(a.usage.next) {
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

func nextUsage(now time.Time, s settings) (account, bool) {
	st.Lock()
	defer st.Unlock()
	var next account
	if st.snap == nil || now.Sub(st.snap.fetchedAt) > staleAfter(s) || st.lastErr != "" {
		return next, false
	}
	for _, id := range st.snap.order {
		a := st.snap.accounts[id]
		if a.usageDue(now, s.usageRefresh) && (next.id == "" || a.usage.last.Before(next.usage.last)) {
			next = a
		}
	}
	return next, next.id != ""
}

// One worker spaces out requests even when every credential starts cold.
func pollUsage(ctx context.Context, s settings) {
	for ctx.Err() == nil {
		if a, ok := nextUsage(time.Now(), s); ok {
			reading, err := fetchUsage(ctx, s, a)
			if ctx.Err() != nil {
				return
			}
			st.Lock()
			if current := st.snap.accounts[a.id]; current.sameCredential(a) && !current.disabled {
				current.applyUsage(reading, err, time.Now(), s.usageRefresh)
				st.snap.accounts[a.id] = current
			}
			st.Unlock()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (a *account) applyUsage(reading account, err error, now time.Time, interval time.Duration) {
	if err != nil {
		a.usage.err = err.Error()
		a.usage.failures = min(a.usage.failures+1, 6)
		interval = min(interval<<a.usage.failures, max(time.Hour, interval))
	} else {
		a.usage = usageState{}
		// Without the details, the expiries read last time still hold as
		// long as the number of resets hasn't changed.
		if reading.resets.err != "" && len(reading.resets.list) == len(a.resets.list) {
			reading.resets.list = a.resets.list
		}
		a.resets = reading.resets
		a.merge(reading)
	}
	a.usage.last, a.usage.next = now, now.Add(interval)
}

func fetchUsage(ctx context.Context, s settings, a account) (account, error) {
	if a.authIndex == "" {
		return account{}, errors.New("The core did not supply an auth_index")
	}
	url := claudeUsageURL
	h := map[string]string{"Authorization": "Bearer $TOKEN$", "Content-Type": "application/json"}
	switch a.provider {
	case "claude":
		h["anthropic-beta"] = "oauth-2025-04-20"
		h["Accept"] = "application/json"
		h["User-Agent"] = "claude-cli/2.1.280 (external, cli)"
	case "codex":
		url = codexUsageURL
		h["User-Agent"] = "codex-tui/0.149.1 (Mac OS 26.5.2; arm64) iTerm.app/3.6.11 (codex-tui; 0.149.1)"
		if a.accountID != "" {
			h["Chatgpt-Account-Id"] = a.accountID
		}
	default:
		return account{}, errors.New("Unsupported provider")
	}
	body, err := apiCall(ctx, s, a.authIndex, url, h)
	if err != nil {
		return account{}, err
	}
	reading, err := parseUsage(a.provider, body, time.Now())
	if err != nil || a.provider != "codex" || len(reading.resets.list) == 0 {
		return reading, err
	}
	// Codex's usage has only the number of resets. Losing their expiries
	// doesn't lose the quota reading.
	body, err = apiCall(ctx, s, a.authIndex, codexResetsURL, h)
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

// apiCall has the core send a GET to a provider with the account's token,
// and returns the provider's answer.
func apiCall(ctx context.Context, s settings, authIndex, url string, h map[string]string) ([]byte, error) {
	key, err := s.managementKey()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{"auth_index": authIndex, "method": "GET", "url": url, "header": h})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/v0/management/api-call", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, errors.New("Could not reach the core's api-call route")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("The core's api-call route returned HTTP %d", resp.StatusCode)
	}
	var reply struct {
		Status int    `json:"status_code"`
		Body   string `json:"body"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&reply); err != nil || reply.Status == 0 {
		return nil, errors.New("The core returned an invalid api-call response")
	}
	if reply.Status/100 != 2 {
		return nil, fmt.Errorf("The provider returned HTTP %d", reply.Status)
	}
	return []byte(reply.Body), nil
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

func parseUsage(provider string, body []byte, now time.Time) (account, error) {
	invalid := errors.New("The provider returned no readable 5-hour or weekly quota")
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
			return account{}, invalid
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
			return account{}, invalid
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
			sec, _ := number(fields.numeric("limit_window_seconds", "limitWindowSeconds"))
			a.setCodexWindow(w, i, sec/60)
		}
		// fetchUsage fills in the expiries.
		n, _ := number(root.object("rate_limit_reset_credits", "rateLimitResetCredits").numeric("available_count", "availableCount"))
		for range min(int(n), maxResets) {
			a.resets.list = append(a.resets.list, bankedReset{weekly: true})
		}
	}
	if !a.hasData() {
		return account{}, invalid
	}
	for _, w := range []*window{&a.short, &a.week} {
		if w.known {
			w.observedAt, w.source = now, "provider"
		}
	}
	return a, nil
}
