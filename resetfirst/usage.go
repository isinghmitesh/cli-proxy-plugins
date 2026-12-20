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
	claudeUsageURL = "https://api.anthropic.com/api/oauth/usage"
	codexUsageURL  = "https://chatgpt.com/backend-api/wham/usage"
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
	newer := func(current, incoming window) window {
		if incoming.known && (!current.known || incoming.observedAt.After(current.observedAt)) {
			current, incoming = incoming, current
		}
		// A reading with a reset but no use keeps the use from an older reading of the same window.
		if current.missingUse && incoming.known && !incoming.missingUse && incoming.resetAt.After(current.observedAt) {
			current.used, current.missingUse = incoming.used, false
			current.observedAt, current.source = incoming.observedAt, incoming.source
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
	return false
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
	key, err := s.managementKey()
	if err != nil {
		return account{}, err
	}
	payload, err := json.Marshal(map[string]any{"auth_index": a.authIndex, "method": "GET", "url": url, "header": h})
	if err != nil {
		return account{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/v0/management/api-call", bytes.NewReader(payload))
	if err != nil {
		return account{}, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return account{}, errors.New("Could not reach the core's api-call route")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return account{}, fmt.Errorf("The core's api-call route returned HTTP %d", resp.StatusCode)
	}
	var reply struct {
		Status int    `json:"status_code"`
		Body   string `json:"body"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&reply); err != nil || reply.Status == 0 {
		return account{}, errors.New("The core returned an invalid api-call response")
	}
	if reply.Status/100 != 2 {
		return account{}, fmt.Errorf("The provider returned HTTP %d", reply.Status)
	}
	return parseUsage(a.provider, []byte(reply.Body), time.Now())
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
	a := account{observedAt: now}
	switch provider {
	case "claude":
		type limit struct {
			Used  json.Number `json:"utilization"`
			Reset time.Time   `json:"resets_at"`
		}
		var data struct {
			Short limit `json:"five_hour"`
			Week  limit `json:"seven_day"`
		}
		if json.Unmarshal(body, &data) != nil {
			return account{}, invalid
		}
		read := func(l limit, length time.Duration) window {
			u, ok := number(l.Used.String())
			return window{known: ok, used: u, resetAt: l.Reset, length: length}
		}
		a.short, a.week = read(data.Short, shortLength), read(data.Week, weekLength)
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
