package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type window struct {
	source     string
	observedAt time.Time
	missingUse bool
	known      bool
	used       float64 // percent, 0 to 100
	resetAt    time.Time
	length     time.Duration // how long the window runs, ending at resetAt
	blocked    bool          // the provider refused requests in this window
}

const (
	shortLength = 5 * time.Hour
	weekLength  = 7 * 24 * time.Hour
)

// account is one credential with the quota the core last observed for it.
type account struct {
	id                   string
	authIndex, accountID string
	apiKey               bool
	usage                usageState
	resets               resetState // from provider checks; headers don't carry them
	provider             string
	label                string
	priority             int
	disabled             bool
	unavailable          bool
	observedAt           time.Time
	short                window // the 5-hour window
	week                 window
	blocked              bool      // the provider refused requests, window not named
	blockedUntil         time.Time // the first reset after the refusal was seen
}

func (a account) hasData() bool { return a.short.known || a.week.known }

// snapshot is one successful read of the management API.
type snapshot struct {
	url       string // of the core it came from
	fetchedAt time.Time
	accounts  map[string]account
	order     []string // ids in the order the core listed them
	routing   routingConfig
}

// authFile is the part of a /v0/management/auth-files entry the plugin reads.
type authFile struct {
	ID          string          `json:"id"`
	AuthIndex   string          `json:"auth_index"`
	AccountType string          `json:"account_type"`
	AccountID   string          `json:"chatgpt_account_id"`
	IDToken     json.RawMessage `json:"id_token"`
	Provider    string          `json:"provider"`
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Label       string          `json:"label"`
	Email       string          `json:"email"`
	Priority    int             `json:"priority"`
	Disabled    bool            `json:"disabled"`
	Unavailable bool            `json:"unavailable"`
	Quota       struct {
		ObservedAt time.Time         `json:"observed_at"`
		Signals    map[string]string `json:"signals"`
	} `json:"quota"`
}

func parseAuthFiles(body []byte, now time.Time) (*snapshot, error) {
	var resp struct {
		Files []authFile `json:"files"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("read auth-files response: %w", err)
	}
	snap := &snapshot{fetchedAt: now, accounts: map[string]account{}}
	for _, f := range resp.Files {
		id := strings.TrimSpace(f.ID)
		if id == "" {
			continue
		}
		a := accountFrom(f)
		snap.accounts[id] = a
		snap.order = append(snap.order, id)
	}
	return snap, nil
}

// readsQuota reports whether the plugin reads quota headers for a provider.
func readsQuota(provider string) bool { return provider == "claude" || provider == "codex" }

func accountFrom(f authFile) account {
	provider := strings.ToLower(strings.TrimSpace(f.Provider))
	if provider == "" {
		provider = strings.ToLower(strings.TrimSpace(f.Type))
	}
	label := firstNonEmpty(f.Label, f.Email, f.Name, f.ID)
	a := account{
		id:          strings.TrimSpace(f.ID),
		authIndex:   strings.TrimSpace(f.AuthIndex),
		apiKey:      strings.EqualFold(f.AccountType, "api_key"),
		provider:    provider,
		label:       label,
		priority:    f.Priority,
		disabled:    f.Disabled,
		unavailable: f.Unavailable,
		observedAt:  f.Quota.ObservedAt,
	}
	sig := make(map[string]string, len(f.Quota.Signals))
	for k, v := range f.Quota.Signals {
		sig[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	switch provider {
	case "claude":
		readClaude(&a, sig)
	case "codex":
		readCodex(&a, sig)
		var claims struct {
			AccountID string `json:"chatgpt_account_id"`
		}
		_ = json.Unmarshal(f.IDToken, &claims)
		a.accountID = firstNonEmpty(f.AccountID, claims.AccountID)
	}
	for _, w := range []*window{&a.short, &a.week} {
		if w.known {
			w.observedAt, w.source = a.observedAt, "headers"
		}
		if a.blocked && !w.resetAt.IsZero() && (a.blockedUntil.IsZero() || w.resetAt.Before(a.blockedUntil)) {
			a.blockedUntil = w.resetAt
		}
	}
	return a
}

// readClaude reads Anthropic's unified rate-limit headers:
// anthropic-ratelimit-unified-5h-utilization is a fraction (0.4 is 40%),
// -5h-reset is a Unix time in seconds, -5h-status is allowed,
// allowed_warning or rejected. The 7d headers are the weekly window.
func readClaude(a *account, sig map[string]string) {
	read := func(name string, length time.Duration) window {
		p := "anthropic-ratelimit-unified-" + name + "-"
		w := window{length: length}
		if u, ok := number(sig[p+"utilization"]); ok {
			w.known, w.used = true, u*100
		}
		w.missingUse = !w.known
		if t, ok := unixTime(sig[p+"reset"]); ok {
			w.known, w.resetAt = true, t
		}
		if strings.EqualFold(sig[p+"status"], "rejected") {
			w.known, w.blocked = true, true
		}
		return w
	}
	a.short = read("5h", shortLength)
	a.week = read("7d", weekLength)
	if strings.EqualFold(sig["anthropic-ratelimit-unified-status"], "rejected") {
		a.blocked = true
	}
}

// readCodex reads the Codex x-codex-primary-* and x-codex-secondary-*
// headers. used-percent is 0 to 100, reset-at a Unix time in seconds, and
// window-minutes says which window it is: 300 for 5 hours, 10080 for a week.
func readCodex(a *account, sig map[string]string) {
	for i, name := range []string{"primary", "secondary"} {
		p := "x-codex-" + name + "-"
		var w window
		if u, ok := number(sig[p+"used-percent"]); ok {
			w.known, w.used = true, u
		}
		w.missingUse = !w.known
		if t, ok := unixTime(sig[p+"reset-at"]); ok {
			w.known, w.resetAt = true, t
		} else if s, ok := number(sig[p+"reset-after-seconds"]); ok && !a.observedAt.IsZero() {
			w.known, w.resetAt = true, a.observedAt.Add(time.Duration(s*float64(time.Second)))
		}
		if !w.known {
			continue
		}
		minutes, _ := number(sig[p+"window-minutes"])
		a.setCodexWindow(w, i, minutes)
	}
	if strings.EqualFold(sig["x-codex-limit-reached"], "true") || strings.EqualFold(sig["x-codex-allowed"], "false") {
		a.blocked = true
	}
}

func (a *account) setCodexWindow(w window, i int, minutes float64) {
	w.length = time.Duration(minutes * float64(time.Minute))
	switch {
	case minutes > 0 && minutes <= 24*60:
		a.short = w
	case minutes >= 6*24*60 && minutes <= 8*24*60:
		a.week = w
	case minutes == 0 && i == 0:
		w.length = shortLength
		a.short = w
	case minutes == 0 && i == 1:
		w.length = weekLength
		a.week = w
	}
}

func number(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func unixTime(s string) (time.Time, bool) {
	sec, ok := number(s)
	if sec >= 1e12 {
		sec /= 1000
	}
	if !ok || sec < 1e9 || sec > 253402300799 {
		return time.Time{}, false
	}
	return time.Unix(int64(sec), 0), true
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// ---------- polling ----------

var httpClient = &http.Client{Timeout: 10 * time.Second}

// fetch reads every credential's quota from the core's management API, and
// the routing settings. A failed config read leaves the quota usable.
func fetch(ctx context.Context, s settings, now time.Time) (*snapshot, error) {
	key, err := s.managementKey()
	if err != nil {
		return nil, err
	}
	body, err := get(ctx, s.url+"/v0/management/auth-files", key)
	if err != nil {
		return nil, err
	}
	snap, err := parseAuthFiles(body, now)
	if err != nil {
		return nil, err
	}
	snap.url = s.url
	body, err = get(ctx, s.url+"/v0/management/config", key)
	if err == nil {
		snap.routing, err = parseRouting(body)
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		snap.routing = routingConfig{err: err.Error()}
	}
	return snap, nil
}

// get reads one management API path with the key.
func get(ctx context.Context, url, key string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return nil, fmt.Errorf("the management API refused the key (HTTP %d): %s", resp.StatusCode, msg)
		}
		return nil, fmt.Errorf("management API answered HTTP %d: %s", resp.StatusCode, msg)
	}
	return body, nil
}

var poller struct {
	sync.Mutex
	cfg  settings
	stop chan struct{} // nil when no loop runs
	done chan struct{} // closed when the last loop started has ended
}

// stopWait is how long a stop waits for the loop to end. That takes
// milliseconds unless the disk doesn't answer. The core holds new sessions
// back while it swaps versions, for up to 10 seconds.
var stopWait = 5 * time.Second

// While a status page is open, the loop rereads the account list this often, so
// the rates there come from new readings. The core answers from memory, and the
// provider checks keep their own times.
const (
	watchedRefresh = 10 * time.Second
	watchLasts     = 30 * time.Second // after the page's last read of the rates
)

// pollWait is the time from one read of the account list to the next.
func pollWait(refresh time.Duration, now time.Time) time.Duration {
	st.Lock()
	defer st.Unlock()
	if now.Sub(st.watched) < watchLasts {
		return min(refresh, watchedRefresh)
	}
	return refresh
}

// startPoller starts the poll loop, or restarts it when the address, key or
// interval changed. Ranking settings don't need a restart.
func startPoller(s settings) {
	poller.Lock()
	defer poller.Unlock()
	if poller.stop != nil {
		if poller.cfg.url == s.url && poller.cfg.key == s.key && poller.cfg.keyFile == s.keyFile && poller.cfg.refresh == s.refresh && poller.cfg.usageRefresh == s.usageRefresh {
			return
		}
		stopLocked()
	}
	poller.cfg = s
	poller.stop = make(chan struct{})
	poller.done = make(chan struct{})
	go pollLoop(s, poller.stop, poller.done)
}

// stopPoller reports whether the loop has ended. If it hasn't, a write to the
// history still hangs, so the caller has to leave the history alone.
func stopPoller() bool {
	poller.Lock()
	defer poller.Unlock()
	return stopLocked()
}

func stopLocked() bool {
	if poller.stop != nil {
		close(poller.stop)
		poller.stop = nil
	}
	if poller.done == nil {
		return true
	}
	select {
	case <-poller.done:
		return true
	case <-time.After(stopWait):
		return false
	}
}

func pollLoop(s settings, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-stop
		cancel()
	}()
	var workers sync.WaitGroup
	defer workers.Wait()
	first := true
	var saving atomic.Bool
	for {
		ok := pollOnce(ctx, s)
		// The disk work has its own goroutine. A slow disk in this loop would
		// make the quota stale, and the core would choose instead. While one
		// save still runs, new samples and decisions wait for a later one.
		if saving.CompareAndSwap(false, true) {
			workers.Go(func() {
				defer saving.Store(false)
				saveAll(time.Now())
			})
		}
		if first && ok {
			first = false
			if s.usageRefresh > 0 {
				workers.Go(func() { pollUsage(ctx, s) })
			}
		}
		wait := pollWait(s.refresh, time.Now())
		// The core starts its HTTP server after it registers plugins, so the
		// first polls retry quickly until one works.
		if !ok && !everFetched() {
			wait = min(wait, 3*time.Second)
		}
		select {
		case <-stop:
			return
		case <-time.After(wait):
		}
	}
}

// pollOnce reads the account list. Provider readings and retry times carry
// over from the last list, also when the loop was restarted since, unless that
// list came from another core.
func pollOnce(ctx context.Context, s settings) bool {
	snap, err := fetch(ctx, s, time.Now())
	if ctx.Err() != nil {
		return false
	}
	st.Lock()
	if err != nil {
		st.lastErr = err.Error()
		st.lastErrAt = time.Now()
		st.Unlock()
		return false
	}
	if s.usageRefresh > 0 && st.snap != nil && st.snap.url == snap.url {
		for id, a := range snap.accounts {
			if prev := st.snap.accounts[id]; a.sameCredential(prev) {
				a.usage, a.resets = prev.usage, prev.resets
				a.merge(prev)
				// Use fell, so a reset was used or the week ended. Reread the
				// resets soon instead of showing one that's gone.
				if prev.week.known && a.week.known && a.week.used <= prev.week.used-refillDrop {
					a.resets.readAt = time.Time{}
				}
				snap.accounts[id] = a
			}
		}
	}
	st.snap = snap
	st.lastErr = ""
	if recordHistory(snap) {
		st.historyChanged = true
	}
	st.Unlock()
	return true
}

func everFetched() bool {
	st.Lock()
	defer st.Unlock()
	return st.snap != nil
}
