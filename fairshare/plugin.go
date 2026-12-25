package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// pluginVersion is set at release time with -ldflags "-X main.pluginVersion=...".
var pluginVersion = "0.0.0-dev"

// usagePageHTML is the usage page with the mark and this build's version in its
// header, and the address of this version's setup scripts, which team
// installers read from the page.
var usagePageHTML = []byte(strings.NewReplacer(
	"{{mark}}", markPath,
	"{{version}}", html.EscapeString(pluginVersion),
	"{{scripts}}", scriptsURL(pluginVersion),
).Replace(usagePage))

// scriptsURL is where teammates download setup.sh and setup.ps1: this
// repository at the release tag the plugin was built from, so the script that
// runs is the one published with this version. Development builds use main.
func scriptsURL(version string) string {
	ref := "main"
	if releaseVersionRe.MatchString(version) {
		ref = "fairshare-v" + version
	}
	return "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/" + ref + "/fairshare/"
}

var releaseVersionRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// logoURL is logo.svg, the mark in the usage page's light and dark accent
// colors. The store entry in registry.json points at the same file.
// EasyCLIProxyAPI only loads http and https logo URLs. It drops a data: URI,
// so the logo has to be a link, not the SVG itself.
const logoURL = "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/fairshare/logo.svg"

const (
	pluginID       = "fairshare"
	maxSchema      = 13
	activeTTL      = 3 * time.Hour
	usageDedupeTTL = time.Hour
)

type activeRequest struct {
	user  string
	start time.Time
}

var st = struct {
	sync.Mutex
	cfg        *parsedConfig
	byScope    map[string]*user
	byPrincipl map[string]*user
	led        *ledger
	ledErr     error
	active     map[string]activeRequest
	recent     map[string][]time.Time // admitted request times for rpm
	seenUsage  map[string]time.Time
	schema     uint32
}{
	active:    map[string]activeRequest{},
	recent:    map[string][]time.Time{},
	seenUsage: map[string]time.Time{},
}

func handleMethod(method string, body []byte) ([]byte, error) {
	switch method {
	case "plugin.register", "plugin.reconfigure":
		return configure(body)
	case "plugin.quiesce":
		// The core loads a new version next and never unloads this one, so the
		// price loop has to stop here. The ledger stays open. This version checks
		// keys and limits until the new one has registered, and goes on after
		// another plugin.register if the new one fails. Each request is written as
		// it arrives. Refused ones wait up to a minute, and the new version reads
		// them when it registers.
		stopPriceSync()
		currentLedger().saveRefusals()
		return okEnvelope(struct{}{})
	case "plugin.shutdown":
		stopPriceSync()
		currentLedger().saveRefusals()
		st.Lock()
		st.led.close()
		st.Unlock()
		return okEnvelope(struct{}{})
	case "frontend_auth.identifier":
		return okEnvelope(map[string]string{"identifier": pluginID})
	case "frontend_auth.authenticate":
		return authenticate(body)
	case "request.intercept_before":
		return interceptBefore(body)
	case "request.intercept_after":
		return okEnvelope(struct{}{})
	case "response.intercept_after":
		return interceptResponse(body)
	case "request.complete":
		return complete(body)
	case "usage.handle":
		return handleUsage(body)
	case "management.register":
		return registerManagement()
	case "management.handle":
		return handleManagement(body)
	default:
		return errorEnvelope("unknown_method", "unknown method: "+method), nil
	}
}

// ---------- registration and config ----------

type lifecycleRequest struct {
	ConfigYAML    []byte `json:"config_yaml"`
	SchemaVersion uint32 `json:"schema_version"`
}

func configure(body []byte) ([]byte, error) {
	var req lifecycleRequest
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			return nil, err
		}
	}
	if req.SchemaVersion < 2 {
		return nil, fmt.Errorf("fairshare needs plugin schema version 2 or newer, host sent %d", req.SchemaVersion)
	}
	cfg, err := parseConfig(req.ConfigYAML)
	if err != nil {
		return nil, err
	}
	schema := min(req.SchemaVersion, maxSchema)
	old := currentLedger()
	if err := use(cfg, schema); err != nil {
		return nil, err
	}
	// Without the lock: after a failed update this version still checks keys,
	// going through the whole database takes a while, and reading the app's
	// prices takes 2 seconds while its database is locked.
	led := currentLedger()
	if old != led {
		old.saveRefusals()
	}
	led.saveRefusals() // which reads the last days the first time
	learnNames()
	startPriceSync(cfg.pricing)
	return okEnvelope(registration(schema))
}

func currentLedger() *ledger {
	st.Lock()
	defer st.Unlock()
	return st.led
}

// use switches the plugin to a config and opens its ledger.
func use(cfg *parsedConfig, schema uint32) error {
	st.Lock()
	defer st.Unlock()
	if st.led == nil || st.led.closed || st.led.path != cfg.dataFile {
		led, err := loadLedger(cfg.dataFile, time.Now())
		if err != nil {
			return err
		}
		st.led.close()
		st.led = led
	}
	st.led.setPeople(cfg.users, time.Now())
	st.led.settle(cfg, time.Now())
	// A request still runs for the person who had the name when it started.
	for id, a := range st.active {
		if a.start.UnixMilli() <= st.led.added[a.user] {
			st.active[id] = activeRequest{earlier(a.user), a.start}
		}
	}
	st.cfg = cfg
	st.byScope = map[string]*user{}
	st.byPrincipl = map[string]*user{}
	for _, u := range cfg.users {
		st.byScope[u.callerScope] = u
		st.byPrincipl[u.principal] = u
	}
	st.schema = schema
	return nil
}

func registration(schema uint32) map[string]any {
	field := func(name, typ string, def any, desc string) map[string]any {
		return map[string]any{"Name": name, "Type": typ, "Default": def, "Description": desc}
	}
	return map[string]any{
		"schema_version": schema,
		"metadata": map[string]any{
			"Name":    "Fair Share",
			"Version": pluginVersion,
			"Author":  "isinghmitesh",
			"Logo":    logoURL,
			// The core only displays this. Store installs and updates come
			// from the registry entry, not from here.
			"GitHubRepository": "https://github.com/isinghmitesh/cli-proxy-plugins",
			"ConfigFields": []any{
				field("limit_5h", "number", 0, "Dollars (API list prices) each person may use in any 5 hours. 0 means no limit."),
				field("limit_7d", "number", 0, "Dollars each person may use in any 7 days. 0 means no limit."),
				field("max_concurrent", "integer", 0, "Requests one person may have running at once. 0 means no limit."),
				field("rpm", "integer", 0, "Requests one person may start per minute. 0 means no limit."),
				field("subscriptions_per_month", "number", 0, "Dollars a month for all your subscriptions together. It limits nothing and only admins can read it. 0 means not set."),
				field("users", "array", []any{}, "People: name and key, plus optional limit_5h, limit_7d, max_concurrent, rpm, models (glob list) and disabled."),
				field("prices", "array", []any{}, "Your own prices per million tokens: match, input, output, cache_read, cache_write. They win over every other price source."),
				field("price_sync", "boolean", true, "Download model prices from models.dev when the plugin starts, which happens after every EasyCLIProxyAPI update, and once a day. The download sends no usage data."),
				field("app_prices_db", "string", "", "EasyCLIProxyAPI's usage.db, read (never written) for prices set or synced in the app. Empty means the app's usual folder. off skips it."),
				field("data_file", "string", "~/.config/fairshare/usage.db", "The SQLite database that keeps every request. Nothing is deleted from it."),
				field("public_url", "string", "", "Address teammates use to reach the proxy, for example https://proxy.example.com. Team installers read it with a person's key."),
				field("agy_model", "string", "", "Default model label setup.sh gives the Antigravity CLI (agy), for example \"Gemini 4 Hydrogen (High)\". Empty, or a model the proxy doesn't list, picks the first of Gemini 4 Hydrogen, Neon, Carbon or 3.8 Flash (High) that it lists."),
				field("agy_models", "array", []any{}, "Pool model IDs setup.sh adds to agy as extra models, for example claude-opus-5-5 or gpt-6.1-sol."),
			},
		},
		"capabilities": map[string]any{
			"frontend_auth_provider":                   true,
			"frontend_auth_provider_omit_body":         true,
			"request_interceptor":                      true,
			"request_interceptor_omit_body_before":     true,
			"request_interceptor_omit_body_after":      true,
			"response_interceptor":                     true,
			"response_interceptor_omit_request_bodies": true,
			"request_lifecycle_plugin":                 true,
			"usage_plugin":                             true,
			"management_api":                           true,
		},
	}
}

// ---------- key check ----------

type authRequest struct {
	Method  string
	Path    string
	Headers http.Header
	Query   url.Values
}

func presentedKey(h http.Header, q url.Values) string {
	get := func(k string) string {
		for hk, vs := range h {
			if strings.EqualFold(hk, k) && len(vs) > 0 {
				return strings.TrimSpace(vs[0])
			}
		}
		return ""
	}
	if a := get("Authorization"); a != "" {
		if len(a) > 7 && strings.EqualFold(a[:7], "bearer ") {
			return strings.TrimSpace(a[7:])
		}
		return a
	}
	if k := get("X-Api-Key"); k != "" {
		return k
	}
	if k := get("X-Goog-Api-Key"); k != "" {
		return k
	}
	return strings.TrimSpace(q.Get("key"))
}

func authenticate(body []byte) ([]byte, error) {
	var req authRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	key := presentedKey(req.Headers, req.Query)
	st.Lock()
	var u *user
	if st.cfg != nil && key != "" {
		u = st.cfg.byKey[keyHash(key)]
	}
	// The core asks nothing more about a request with a disabled key. A list of
	// models isn't use, and the usage page signs in with one.
	if u != nil && u.Disabled && st.led != nil && !countsTokens(req.Path) && !(req.Method == http.MethodGet && strings.Contains(req.Path, "/models")) {
		st.led.refuse(u.Name, whyDisabled, time.Now(), time.Time{})
	}
	st.Unlock()
	if u == nil {
		// Not ours: the core tries its other providers, then answers 401.
		return okEnvelope(map[string]any{"Authenticated": false})
	}
	if u.Disabled {
		return okEnvelope(map[string]any{
			"Authenticated":  false,
			"DenyStatusCode": http.StatusForbidden,
			"DenyMessage":    "fairshare: the key for " + u.Name + " is disabled",
		})
	}
	return okEnvelope(map[string]any{
		"Authenticated": true,
		"Principal":     u.principal,
		"Metadata":      map[string]string{"fairshare_user": u.Name},
	})
}

// ---------- admission ----------

// countsTokens tells token counting, which is free and never blocked: Claude
// uses /count_tokens, Gemini uses :countTokens.
func countsTokens(path string) bool {
	return strings.HasSuffix(path, "/count_tokens") || strings.HasSuffix(path, ":countTokens")
}

// budget is one of a person's dollar limits. A nil match counts every model.
type budget struct {
	limit  float64
	window time.Duration
	label  string
	match  func(string) bool
	code   string
	why    string
}

// budgetsOf lists the limits that count for a request, the general ones first.
func budgetsOf(u *user, fable bool) []budget {
	budgets := []budget{
		{u.Limit5h, window5h, "5 hours", nil, "fairshare_budget_exceeded", whyLimit5h},
		{u.Limit7d, window7d, "7 days", nil, "fairshare_budget_exceeded", whyLimit7d},
	}
	if fable {
		budgets = append(budgets,
			budget{u.FableLimit5h, window5h, "5 hours", isFable, "fairshare_fable_budget_exceeded", whyFableLimit5h},
			budget{u.FableLimit7d, window7d, "7 days", isFable, "fairshare_fable_budget_exceeded", whyFableLimit7d})
	}
	return budgets
}

// fullBudget is a dollar limit that has no room, and when it does again.
type fullBudget struct {
	budget
	used float64
	at   time.Time
}

// fullBudgets needs st locked.
func fullBudgets(u *user, fable bool, now time.Time) (full []fullBudget) {
	for _, b := range budgetsOf(u, fable) {
		if b.limit > 0 {
			if used, _ := st.led.spendOn(u.Name, b.window, now, b.match); used >= b.limit {
				full = append(full, fullBudget{b, used, st.led.freesUpAt(u.Name, b.window, b.limit, now, b.match)})
				continue
			}
		}
		st.led.freed(u.Name, b.why, now)
	}
	return full
}

// longest is the limit that keeps the person out the longest. One for every
// model comes before one for Fable.
func longest(full []fullBudget) fullBudget {
	out := full[0]
	for _, f := range full[1:] {
		if (f.match == nil) == (out.match == nil) && f.at.After(out.at) {
			out = f
		}
	}
	return out
}

type interceptRequest struct {
	RequestID      string
	SourceFormat   string
	Model          string
	RequestedModel string
	CallerScope    string
	Metadata       map[string]any
}

func interceptBefore(body []byte) ([]byte, error) {
	var req interceptRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	pass := func() ([]byte, error) { return okEnvelope(struct{}{}) }
	scope := req.CallerScope
	if scope == "" {
		scope, _ = req.Metadata["caller_scope"].(string)
	}
	path, _ := req.Metadata["request_path"].(string)
	if scope == "" || req.RequestID == "" || countsTokens(path) {
		return pass()
	}

	now := time.Now()
	st.Lock()
	defer st.Unlock()
	u := st.byScope[scope]
	if u == nil || st.cfg == nil {
		return pass()
	}
	if _, again := st.active[req.RequestID]; again {
		return pass()
	}
	for id, a := range st.active {
		if now.Sub(a.start) > activeTTL {
			delete(st.active, id)
		}
	}

	refused := func(why string, until time.Time) {
		if st.led != nil {
			st.led.refuse(u.Name, why, now, until)
		}
	}
	if u.Disabled {
		refused(whyDisabled, time.Time{})
		return reject(req.SourceFormat, http.StatusForbidden, "permission_error", "fairshare_key_disabled", "fairshare: the key for "+u.Name+" is disabled", 0, false)
	}
	if !u.modelAllowed(req.RequestedModel, req.Model) {
		m := req.RequestedModel
		if m == "" {
			m = req.Model
		}
		refused(whyModel, time.Time{})
		return reject(req.SourceFormat, http.StatusForbidden, "permission_error", "fairshare_model_not_allowed",
			fmt.Sprintf("fairshare: %s may not use model %s. Allowed: %s", u.Name, m, strings.Join(u.Models, ", ")), 0, false)
	}
	fable := isFable(req.RequestedModel) || isFable(req.Model)
	if fable && !u.Fable {
		refused(whyFable, time.Time{})
		return reject(req.SourceFormat, http.StatusForbidden, "permission_error", "fairshare_fable_off",
			fmt.Sprintf("fairshare: Fable is turned off for %s. Use another model, or ask an admin to turn Fable on.", u.Name), 0, false)
	}
	if st.led != nil {
		if full := fullBudgets(u, fable, now); len(full) > 0 {
			worst := longest(full)
			refused(worst.why, worst.at)
			w := full[0]
			wait := int(math.Ceil(w.at.Sub(now).Seconds()))
			what, other := "", ""
			if w.match != nil {
				what, other = " Fable", " Other models still work."
			}
			return reject(req.SourceFormat, http.StatusTooManyRequests, "rate_limit_error", w.code,
				fmt.Sprintf("fairshare: %s has used $%.2f of the $%s%s limit for the last %s. Usage frees up in %s.%s",
					u.Name, w.used, money(w.limit), what, w.label, waitUntil(w.at.Local(), now), other), max(wait, 1), false)
		}
	}
	if u.RPM > 0 {
		cut := now.Add(-time.Minute)
		recent := st.recent[u.Name][:0]
		for _, t := range st.recent[u.Name] {
			if t.After(cut) {
				recent = append(recent, t)
			}
		}
		st.recent[u.Name] = recent
		if len(recent) >= u.RPM {
			refused(whyRPM, time.Time{})
			wait := int(math.Ceil(recent[0].Add(time.Minute).Sub(now).Seconds()))
			return reject(req.SourceFormat, http.StatusTooManyRequests, "rate_limit_error", "fairshare_rpm_exceeded",
				fmt.Sprintf("fairshare: %s may start %d requests per minute", u.Name, u.RPM), max(wait, 1), true)
		}
	}
	if u.MaxConcurrent > 0 {
		running := 0
		for _, a := range st.active {
			if a.user == u.Name {
				running++
			}
		}
		if running >= u.MaxConcurrent {
			refused(whyRunning, time.Time{})
			return reject(req.SourceFormat, http.StatusTooManyRequests, "rate_limit_error", "fairshare_too_many_running",
				fmt.Sprintf("fairshare: %s already has %d requests running, the limit is %d", u.Name, running, u.MaxConcurrent), 2, true)
		}
	}
	st.active[req.RequestID] = activeRequest{user: u.Name, start: now}
	if u.RPM > 0 {
		st.recent[u.Name] = append(st.recent[u.Name], now)
	}
	return pass()
}

// usageHeader asks for the caller's own usage on GET /v1/models. The core
// checks the person's key before it builds that response, so a teammate's usage
// is served on a key-checked API route. Plugin resource routes are public, and
// management routes need the management key, which teammates don't have.
//
// from=<unix s>&to=<unix s> asks for that window, any other value for the
// usage now. The core passes on no query string.
const usageHeader = "X-Fairshare-Usage"

// modelListPrefix starts every model-list response the core hands to
// interceptors: Kind is the frame's first field. Execution responses carry a
// whole model reply, so they are passed over without decoding them.
var modelListPrefix = []byte(`{"Kind":"model_list"`)

// teammateReport is a teammate's own usage, plus the settings a team
// installer passes to the setup scripts.
type teammateReport struct {
	report
	Setup setupSettings `json:"setup"`
}

type setupSettings struct {
	PublicURL string   `json:"public_url,omitempty"`
	AgyModel  string   `json:"agy_model,omitempty"`
	AgyModels []string `json:"agy_models,omitempty"`
}

func interceptResponse(body []byte) ([]byte, error) {
	pass := func() ([]byte, error) { return okEnvelope(struct{}{}) }
	if !bytes.HasPrefix(body, modelListPrefix) {
		return pass()
	}
	var req struct {
		RequestHeaders http.Header
		Metadata       map[string]any
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	asked := req.RequestHeaders.Get(usageHeader)
	if asked == "" {
		return pass()
	}
	scope, _ := req.Metadata["caller_scope"].(string)
	var answer any
	if q, _ := url.ParseQuery(asked); q.Has("from") || q.Has("to") {
		h, failed := ownHistory(scope, q)
		switch {
		case failed != nil: // an interceptor can't set the status
			answer = map[string]string{"error": failed.text}
		case h != nil:
			answer = h
		}
	} else if r := ownUsage(scope); r != nil {
		answer = r
	}
	if answer == nil {
		return pass()
	}
	raw, err := json.Marshal(answer)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Cache-Control", "no-store")
	h.Set(usageHeader, "1")
	return okEnvelope(map[string]any{"Headers": h, "Body": raw})
}

// ownUsage is a teammate's usage now, nil for a key that isn't a teammate's.
func ownUsage(scope string) *teammateReport {
	st.Lock()
	defer st.Unlock()
	u := st.byScope[scope]
	if u == nil || st.cfg == nil {
		return nil
	}
	c := st.cfg.cfg
	return &teammateReport{reportFor(u, time.Now()), setupSettings{strings.TrimRight(strings.TrimSpace(c.PublicURL), "/"), c.AgyModel, c.AgyModels}}
}

func money(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// waitUntil says how long it is until at, and its date: "4h 10m, Fri 25 Dec
// 02:42 IST". People read it in other time zones than this computer's, where
// only the first half is right. Both are rounded up, so nobody tries too early.
func waitUntil(at, now time.Time) string {
	m := max(int(math.Ceil(at.Sub(now).Minutes())), 1)
	wait := fmt.Sprintf("%dm", m)
	if h := m / 60; h >= 24 {
		h = (m + 59) / 60
		wait = strings.TrimSuffix(fmt.Sprintf("%dd %dh", h/24, h%24), " 0h")
	} else if h > 0 {
		wait = strings.TrimSuffix(fmt.Sprintf("%dh %dm", h, m%60), " 0m")
	}
	return wait + ", " + at.Add(time.Minute-1).Truncate(time.Minute).Format("Mon 2 Jan 15:04 MST")
}

// reject ends the request with an error in the client's own API format.
func reject(format string, status int, typ, code, msg string, retryAfter int, shouldRetry bool) ([]byte, error) {
	var body any
	switch format {
	case "claude":
		body = map[string]any{"type": "error", "error": map[string]any{"type": typ, "message": msg}}
	case "gemini", "gemini-cli", "antigravity":
		s := map[int]string{403: "PERMISSION_DENIED", 429: "RESOURCE_EXHAUSTED"}[status]
		body = map[string]any{"error": map[string]any{"code": status, "message": msg, "status": s}}
	default:
		body = map[string]any{"error": map[string]any{"message": msg, "type": typ, "code": code}}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("X-Should-Retry", strconv.FormatBool(shouldRetry))
	if retryAfter > 0 {
		h.Set("Retry-After", strconv.Itoa(retryAfter))
	}
	return okEnvelope(map[string]any{
		"Terminate":       true,
		"StatusCode":      status,
		"ResponseHeaders": h,
		"ResponseBody":    raw,
	})
}

func complete(body []byte) ([]byte, error) {
	var c struct{ RequestID string }
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, err
	}
	st.Lock()
	delete(st.active, c.RequestID)
	st.Unlock()
	return okEnvelope(struct{}{})
}

// ---------- usage ----------

type usageRecord struct {
	RequestID     string
	Provider      string
	Model         string
	Alias         string
	ResponseModel string
	APIKey        string
	AuthID        string
	RequestedAt   time.Time
	Detail        tokenCounts
}

// tokenCounts are what the core read from the provider's answer.
type tokenCounts struct {
	InputTokens         int64
	OutputTokens        int64
	ReasoningTokens     int64
	CachedTokens        int64
	CacheReadTokens     int64
	CacheCreationTokens int64
	TotalTokens         int64

	// CacheCreation1hTokens is the part of CacheCreationTokens that lasts an
	// hour. The core sends null when the provider didn't say.
	CacheCreation1hTokens int64
}

func handleUsage(body []byte) ([]byte, error) {
	var r usageRecord
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	now := time.Now()
	st.Lock()
	defer st.Unlock()
	if st.led == nil || st.cfg == nil {
		return okEnvelope(struct{}{})
	}
	// A key that isn't on the people list is recorded without a person. The
	// event must never hold the key or anything made from it. A request that
	// started before its name was last added isn't by the person who has it now.
	person := ""
	if u := st.byPrincipl[r.APIKey]; u != nil && (r.RequestedAt.IsZero() || r.RequestedAt.UnixMilli() >= st.led.added[u.Name]) {
		person = u.Name
	}
	if r.RequestID != "" {
		for id, t := range st.seenUsage {
			if now.Sub(t) > usageDedupeTTL {
				delete(st.seenUsage, id)
			}
		}
		if _, dup := st.seenUsage[r.RequestID]; dup {
			return okEnvelope(struct{}{})
		}
		st.seenUsage[r.RequestID] = now
	}
	model := firstNonEmpty(r.Model, r.ResponseModel, r.Alias)
	in, out, cr, cw := splitTokens(r.Provider, r.Detail)
	if in+out+cr+cw == 0 {
		return okEnvelope(struct{}{})
	}
	hour := min(max(r.Detail.CacheCreation1hTokens, 0), cw)
	p, _ := priceFor(st.cfg, model)
	cost := (float64(in)*p.Input + float64(out)*p.Output + float64(cr)*p.CacheRead +
		float64(cw-hour)*p.CacheWrite + float64(hour)*p.hourWrite(model)) / 1e6
	e := event{T: now.UnixMilli(), User: person, Model: model, Cost: cost, In: in, Out: out, CR: cr, CW: cw, CW1h: hour,
		Provider: r.Provider, Account: r.AuthID}
	if err := st.led.add(e, now); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return okEnvelope(struct{}{})
}

// splitTokens returns uncached input, output with thinking, cache reads and
// cache writes. The core passes on what each provider counts
// (parseClaudeUsageNode, parseOpenAIStyleUsageNode and
// parseGeminiFamilyUsageDetail in its usage_helpers.go):
//   - Anthropic's input leaves out cache tokens, and its total adds them.
//   - OpenAI-style APIs count cached tokens inside input.
//   - Gemini does too, and leaves thinking out of output. Its total adds it.
func splitTokens(provider string, d tokenCounts) (input, output, cacheRead, cacheWrite int64) {
	input, output, cacheRead, cacheWrite = d.InputTokens, d.OutputTokens, d.CacheReadTokens, d.CacheCreationTokens
	if cacheRead == 0 && cacheWrite == 0 && d.CachedTokens > 0 {
		cacheRead = d.CachedTokens
	}
	cache := cacheRead + cacheWrite
	if thinkingApart(provider, d, cache) {
		output += d.ReasoningTokens
	}
	separate := false
	switch {
	case cache == 0:
		separate = true
	case d.TotalTokens > 0:
		separate = d.TotalTokens >= input+output+cache
	default:
		p := strings.ToLower(provider)
		separate = strings.Contains(p, "claude") || strings.Contains(p, "anthropic")
	}
	if !separate {
		input = max(input-cache, 0)
	}
	return input, output, cacheRead, cacheWrite
}

// geminiCounts are in the names of the providers whose answers the core reads
// the way it reads Gemini's.
var geminiCounts = []string{"gemini", "vertex", "aistudio", "antigravity", "interactions", "google", "devin"}

// thinkingApart says whether the output leaves thinking out. The total tells.
// If it fits both ways, as when Anthropic's cache tokens are as many as its
// thinking, or neither way, the provider's name does.
func thinkingApart(provider string, d tokenCounts, cache int64) bool {
	sum := d.InputTokens + d.OutputTokens
	apart := d.TotalTokens == sum+d.ReasoningTokens
	inside := d.TotalTokens == sum || d.TotalTokens == sum+cache
	if apart != inside {
		return apart
	}
	p := strings.ToLower(provider)
	return slices.ContainsFunc(geminiCounts, func(name string) bool { return strings.Contains(p, name) })
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return "unknown"
}

// ---------- usage reports ----------

type report struct {
	AsOfMS        int64     `json:"as_of_ms"`
	Costs15m      []float64 `json:"costs_15m"`
	Requests15m   []int     `json:"requests_15m"`
	Costs1h       []float64 `json:"costs_1h"`
	Rolling5h     []float64 `json:"rolling_5h"`
	SeriesEnd     int64     `json:"series_end_ms"`
	BucketSeconds int       `json:"bucket_seconds"`
	Series        []bucket  `json:"series"`
	Name          string    `json:"name"`
	Disabled      bool      `json:"disabled,omitempty"`
	Spend5h       float64   `json:"spend_5h"`
	Limit5h       float64   `json:"limit_5h"`
	Spend7d       float64   `json:"spend_7d"`
	Limit7d       float64   `json:"limit_7d"`
	Requests5h    int       `json:"requests_5h"`
	Requests7d    int       `json:"requests_7d"`
	Running       int       `json:"running"`
	MaxConcurrent int       `json:"max_concurrent"`
	RPM           int       `json:"rpm"`
	Models        []string  `json:"models,omitempty"`
	Blocked       string    `json:"blocked_until,omitempty"`

	// Fable is whether the person may use Fable models. Fable spend is
	// part of spend_5h and spend_7d too.
	Fable           bool    `json:"fable"`
	FableSpend5h    float64 `json:"fable_spend_5h"`
	FableLimit5h    float64 `json:"fable_limit_5h"`
	FableSpend7d    float64 `json:"fable_spend_7d"`
	FableLimit7d    float64 `json:"fable_limit_7d"`
	FableRequests5h int     `json:"fable_requests_5h"`
	FableRequests7d int     `json:"fable_requests_7d"`
	FableBlocked    string  `json:"fable_blocked_until,omitempty"`

	DollarsPerHour float64 `json:"dollars_per_hour"`
	Projected5hMS  int64   `json:"projected_5h_ms,omitempty"`

	CachingSaved7d float64     `json:"caching_saved_7d"`
	ByModel        []modelCost `json:"by_model"`

	// SinceMS is when their first request ever finished, 0 without any. A
	// teammate's own report leaves out what someone else did under the name.
	SinceMS *int64 `json:"since_ms,omitempty"`

	// RefusedSince is when refused requests started to be recorded, in unix
	// seconds. It is absent while the plugin doesn't know.
	RefusedSince int64          `json:"refused_since,omitempty"`
	Refused      []refusedBlock `json:"refused,omitempty"` // in the last 7 days
}

// modelCost is one model's cost and requests over the last 7 days.
type modelCost struct {
	Model      string  `json:"model"`
	Cost7d     float64 `json:"cost_7d"`
	Requests7d int     `json:"requests_7d"`
}

// costsByModel lists the highest cost first.
func costsByModel(used map[string]modelUse) []modelCost {
	out := make([]modelCost, 0, len(used))
	for m, u := range used {
		out = append(out, modelCost{m, u.cost, u.requests})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		return a.Cost7d > b.Cost7d || a.Cost7d == b.Cost7d && a.Model < b.Model
	})
	return out
}

// memberReport is one person in the management response. Order is their place in
// the config, which decides their color on the page. The page can't take it from
// the config itself when it draws an answer it kept.
type memberReport struct {
	report
	Order int `json:"order"`
}

// reportFor needs st locked.
func reportFor(u *user, now time.Time) report {
	r := report{Name: u.Name, Disabled: u.Disabled, Limit5h: u.Limit5h, Limit7d: u.Limit7d,
		MaxConcurrent: u.MaxConcurrent, RPM: u.RPM, Models: u.Models,
		Fable: u.Fable, FableLimit5h: u.FableLimit5h, FableLimit7d: u.FableLimit7d, ByModel: []modelCost{}}
	if st.led != nil {
		used := st.led.perModel(window7d, now, func(person string) bool { return person == u.Name })
		r.ByModel, r.CachingSaved7d = costsByModel(used), cachingSaved(st.cfg, used)
		r.SinceMS = st.led.firstRequest(u.Name)
		r.Refused, r.RefusedSince = st.led.refusedLately(u.Name, now)
		r.AsOfMS = now.UnixMilli()
		r.Costs15m, r.Requests15m = st.led.quarters(u.Name, now)
		r.Costs1h, _ = st.led.split(u.Name, window7d, time.Hour, now)
		r.Rolling5h = st.led.rolling5h(u.Name, now)
		r.SeriesEnd = seriesEnd(now)
		r.BucketSeconds = int(bucketWidth / time.Second)
		r.Series = st.led.series(u.Name, now)
		r.Spend5h, r.Requests5h = st.led.spend(u.Name, window5h, now)
		r.Spend7d, r.Requests7d = st.led.spend(u.Name, window7d, now)
		r.FableSpend5h, r.FableRequests5h = st.led.spendOn(u.Name, window5h, now, isFable)
		r.FableSpend7d, r.FableRequests7d = st.led.spendOn(u.Name, window7d, now, isFable)
		until := blockedUntil(u.Name, now, nil, u.Limit5h, r.Spend5h, u.Limit7d, r.Spend7d)
		if u.Fable {
			if t := blockedUntil(u.Name, now, isFable, u.FableLimit5h, r.FableSpend5h, u.FableLimit7d, r.FableSpend7d); !t.IsZero() {
				r.FableBlocked = t.Format(time.RFC3339)
			}
		}
		if !until.IsZero() {
			r.Blocked = until.Format(time.RFC3339)
		} else if !u.Disabled {
			r.DollarsPerHour = st.led.hourlyRate(u.Name, now)
			r.Projected5hMS = st.led.projected5h(u.Name, now, r.Spend5h, u.Limit5h, r.DollarsPerHour)
		}
	}
	r.Spend5h = math.Round(r.Spend5h*100) / 100
	r.Spend7d = math.Round(r.Spend7d*100) / 100
	r.FableSpend5h = math.Round(r.FableSpend5h*100) / 100
	r.FableSpend7d = math.Round(r.FableSpend7d*100) / 100
	for _, a := range st.active {
		if a.user == u.Name {
			r.Running++
		}
	}
	return r
}

// teamReport adds up every key's requests, with or without a person. Only the
// management response may have it, never a teammate's.
type teamReport struct {
	Rates    *tokenRates `json:"rates,omitempty"`
	ByModel  []modelCost `json:"by_model"`
	Unlisted struct {
		Cost5h         float64 `json:"cost_5h"`
		Cost7d         float64 `json:"cost_7d"`
		Requests7d     int     `json:"requests_7d"`
		CachingSaved7d float64 `json:"caching_saved_7d"`
	} `json:"unlisted"`
	CachingSaved7d        float64  `json:"caching_saved_7d"`
	Cost30d               *float64 `json:"cost_30d,omitempty"`
	Cost30dFromMS         int64    `json:"cost_30d_from_ms,omitempty"`
	SubscriptionsPerMonth float64  `json:"subscriptions_per_month"`
	Accounts              struct {
		// CompleteSinceMS is when requests by every key started to be recorded.
		CompleteSinceMS int64          `json:"complete_since_ms"`
		HoursFromMS     int64          `json:"hours_from_ms"`
		List            []accountCosts `json:"list"`
	} `json:"accounts"`
	SinceMS *int64   `json:"since_ms,omitempty"` // the first request ever, 0 without any
	Former  []string `json:"former"`             // names with requests that aren't on the list any more
}

// usageReport is the management response.
type usageReport struct {
	Users  []memberReport `json:"users"`
	Prices priceStatus    `json:"prices"`
	teamReport
}

// teamUsage is everyone's usage now. It starts with the 30-day sum, because
// that reads the database and must not hold st.
func teamUsage(now time.Time) usageReport {
	st.Lock()
	led := st.led
	st.Unlock()
	cost30d, from := led.last30d(now)
	st.Lock()
	defer st.Unlock()
	out := usageReport{Users: []memberReport{}, teamReport: teamReportFor(now)}
	if from > 0 {
		out.Cost30d, out.Cost30dFromMS = &cost30d, from
	}
	if st.cfg != nil {
		for i, u := range st.cfg.users {
			m := memberReport{reportFor(u, now), i}
			if st.led != nil {
				m.SinceMS = st.led.firstRequest(u.Name, earlier(u.Name))
			}
			out.Users = append(out.Users, m)
		}
	}
	out.Prices = priceReport(now)
	sort.Slice(out.Users, func(i, j int) bool { return out.Users[i].Spend7d > out.Users[j].Spend7d })
	return out
}

// teamReportFor needs st locked.
func teamReportFor(now time.Time) teamReport {
	r := teamReport{ByModel: []modelCost{}, Former: []string{}}
	r.Accounts.List = []accountCosts{}
	if st.cfg == nil || st.led == nil {
		return r
	}
	used := st.led.perModel(window7d, now, nil)
	r.Rates, r.ByModel, r.CachingSaved7d = ratesOf(st.cfg, used), costsByModel(used), cachingSaved(st.cfg, used)

	// Someone removed from the list keeps their name in the ledger. Their
	// requests count here, so users and unlisted add up to the team's total.
	listed := map[string]bool{}
	for _, u := range st.cfg.users {
		listed[u.Name] = true
	}
	unlisted := func(person string) bool { return !listed[person] }
	for _, u := range st.led.perModel(window5h, now, unlisted) {
		r.Unlisted.Cost5h += u.cost
	}
	used = st.led.perModel(window7d, now, unlisted)
	for _, u := range used {
		r.Unlisted.Cost7d += u.cost
		r.Unlisted.Requests7d += u.requests
	}
	r.Unlisted.CachingSaved7d = cachingSaved(st.cfg, used)

	names := st.led.names()
	r.SinceMS = st.led.firstRequest(names...)
	for _, name := range names {
		if name = currentName(name); name != "" && !listed[name] && !slices.Contains(r.Former, name) {
			r.Former = append(r.Former, name)
		}
	}
	slices.Sort(r.Former)
	r.SubscriptionsPerMonth = st.cfg.cfg.SubscriptionsPerMonth
	r.Accounts.CompleteSinceMS = st.led.since
	r.Accounts.HoursFromMS, r.Accounts.List = st.led.perAccount(now)
	return r
}

// blockedUntil is when the person can spend on the models match accepts again,
// or zero if neither limit blocks them. It needs st locked.
func blockedUntil(name string, now time.Time, match func(string) bool, limit5h, spend5h, limit7d, spend7d float64) time.Time {
	var until time.Time
	if limit5h > 0 && spend5h >= limit5h {
		until = st.led.freesUpAt(name, window5h, limit5h, now, match)
	}
	if limit7d > 0 && spend7d >= limit7d {
		if t := st.led.freesUpAt(name, window7d, limit7d, now, match); t.After(until) {
			until = t
		}
	}
	return until
}

func registerManagement() ([]byte, error) {
	return okEnvelope(map[string]any{
		"routes": []map[string]string{
			{"Method": "GET", "Path": "fairshare/usage", "Description": "Every team member's usage and limits."},
			{"Method": "GET", "Path": "fairshare/history", "Description": "Every team member's usage from one unix time to another, 32 days at most."},
		},
		// Resource routes are public, so the only one is the page itself, the
		// same bytes for every request. The data it shows comes from key-checked
		// routes: /v0/management/fairshare/usage and history, and GET /v1/models.
		"resources": []map[string]string{
			{"Path": "usage", "Menu": "Fair Share", "Description": "Usage page. Teammates sign in with their key, admins with the management key."},
		},
	})
}

type mgmtRequest struct {
	Method  string
	Path    string
	Headers http.Header
	Query   url.Values
}

func handleManagement(body []byte) ([]byte, error) {
	var req mgmtRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	path := strings.TrimRight(req.Path, "/")
	switch {
	// The core checked the management key before calling us.
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/fairshare/usage"):
		return jsonResponse(http.StatusOK, teamUsage(time.Now()))
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/fairshare/history"):
		out, failed := teamHistory(req.Query)
		if failed != nil {
			return jsonResponse(failed.status, map[string]string{"error": failed.text})
		}
		return jsonResponse(http.StatusOK, out)
	case strings.HasSuffix(path, "/plugins/"+pluginID+"/usage"):
		h := http.Header{}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
		h.Set("Cache-Control", "no-store")
		return okEnvelope(map[string]any{"StatusCode": http.StatusOK, "Headers": h, "Body": usagePageHTML})
	}
	return jsonResponse(http.StatusNotFound, map[string]string{"error": "not found"})
}

func jsonResponse(status int, v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	return okEnvelope(map[string]any{"StatusCode": status, "Headers": h, "Body": raw})
}
