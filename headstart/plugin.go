package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

// pluginVersion is set at release time with -ldflags "-X main.pluginVersion=...".
var pluginVersion = "0.0.0-dev"

const (
	pluginID  = "headstart"
	minSchema = 13 // the oldest core the other plugins here run on
	repoURL   = "https://github.com/isinghmitesh/cli-proxy-plugins"
	// EasyCLIProxyAPI only loads http and https logo URLs.
	logoURL = "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/headstart/logo.svg"
)

var statusPageHTML = []byte(strings.ReplaceAll(statusPage, "{{version}}", html.EscapeString(pluginVersion)))

func handleMethod(method string, body []byte) ([]byte, error) {
	switch method {
	case "plugin.register", "plugin.reconfigure":
		return configure(body)
	case "plugin.quiesce", "plugin.shutdown":
		// The core keeps a replaced version loaded. Its loop has to stop, or
		// two versions would send messages.
		stopLoop()
		return okEnvelope(struct{}{})
	case "request.intercept_before":
		return requestCame(body, wallNow())
	case "request.intercept_after":
		return requestGotAccount(body, wallNow())
	case "request.complete":
		return requestEnded(body, wallNow())
	case "management.register":
		return registerManagement()
	case "management.handle":
		return handleManagement(body, wallNow())
	default:
		return errorEnvelope("unknown_method", "unknown method: "+method), nil
	}
}

// ---------- registration and config ----------

func configure(body []byte) ([]byte, error) {
	var req struct {
		ConfigYAML    []byte `json:"config_yaml"`
		SchemaVersion uint32 `json:"schema_version"`
	}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			return nil, err
		}
	}
	if req.SchemaVersion < minSchema {
		return nil, fmt.Errorf("headstart needs plugin schema version %d or newer, and this core sent %d. Update CLIProxyAPI", minSchema, req.SchemaVersion)
	}
	cfg, err := parseConfig(req.ConfigYAML)
	if err != nil {
		return nil, err
	}
	st.Lock()
	st.cfg = cfg
	st.Unlock()
	// Outside the lock: a restart waits for the old loop, which takes it.
	startLoop(cfg)
	return okEnvelope(registration())
}

func registration() map[string]any {
	field := func(name, typ string, def any, desc string) map[string]any {
		return map[string]any{"Name": name, "Type": typ, "Default": def, "Description": desc}
	}
	return map[string]any{
		"schema_version": minSchema,
		"metadata": map[string]any{
			"Name":             "Head Start",
			"Version":          pluginVersion,
			"Author":           "isinghmitesh",
			"Logo":             logoURL,
			"GitHubRepository": repoURL,
			"ConfigFields": []any{
				field("management_key_file", "string", "", "File holding the management key, for example ~/.config/headstart/management-key. The plugin reads the accounts and sends its messages through the management API."),
				field("management_key", "string", "", "The management key itself, if you'd rather not use a file."),
				field("management_url", "string", defaultURL, "The core's own address. Plain http only on this machine."),
				field("wait_minutes", "number", defaultWait, "How long an account has to be unused after its 5-hour window ends before the plugin sends a message. Above 0 and at most 60."),
				field("claude_model", "string", defaultClaudeModel, "The model that gets the message on Claude accounts. Pick a cheap one."),
				field("codex_model", "string", defaultCodexModel, "The model that gets the message on Codex accounts. Pick a cheap one."),
				field("history_file", "string", defaultHistoryFile, "The SQLite database that keeps every 5-hour window and each account's last use."),
			},
		},
		"capabilities": map[string]any{
			"request_interceptor":                  true,
			"request_interceptor_omit_body_before": true,
			"request_interceptor_omit_body_after":  true,
			"request_lifecycle_plugin":             true,
			"management_api":                       true,
		},
	}
}

// ---------- requests ----------

// These three only take notes. The plugin never changes or stops a request,
// and never gets to see its body.

type requestEvent struct {
	RequestID string
	Outcome   string
	StartedAt time.Time
	Metadata  struct {
		Account string `json:"selected_auth_id"`
	}
}

func requestCame(body []byte, now time.Time) ([]byte, error) {
	var e requestEvent
	if json.Unmarshal(body, &e) == nil && e.RequestID != "" {
		st.Lock()
		st.requests[e.RequestID] = request{at: now}
		st.Unlock()
	}
	return okEnvelope(struct{}{})
}

// requestGotAccount runs again when the core retries with another account.
func requestGotAccount(body []byte, now time.Time) ([]byte, error) {
	var e requestEvent
	if json.Unmarshal(body, &e) == nil && e.RequestID != "" && e.Metadata.Account != "" {
		st.Lock()
		st.requests[e.RequestID] = request{account: e.Metadata.Account, at: now}
		st.Unlock()
	}
	return okEnvelope(struct{}{})
}

func requestEnded(body []byte, now time.Time) ([]byte, error) {
	var e requestEvent
	if json.Unmarshal(body, &e) != nil {
		return okEnvelope(struct{}{})
	}
	st.Lock()
	defer st.Unlock()
	r, ok := st.requests[e.RequestID]
	delete(st.requests, e.RequestID)
	// A failed request started no window, so it doesn't count as use.
	if t := st.accounts[r.account]; ok && t != nil && e.Outcome == "succeeded" {
		t.used(r.at)
		t.used(now)
	}
	return okEnvelope(struct{}{})
}

// ---------- management API ----------

func registerManagement() ([]byte, error) {
	return okEnvelope(map[string]any{
		"routes": []map[string]string{
			{"Method": "GET", "Path": "headstart/status", "Description": "Each account's 5-hour window, last use and next step, and the windows of the last 30 days. Asks no provider."},
		},
		"resources": []map[string]string{
			{"Path": "status", "Menu": "Head Start", "Description": "When each account was last used and which 5-hour windows the plugin started. Signs in with the management key."},
		},
	})
}

type windowView struct {
	Start    int64  `json:"start"` // Unix seconds, like the others
	End      int64  `json:"end"`
	By       string `json:"by"`
	SentAt   int64  `json:"sent_at,omitempty"`
	FirstUse int64  `json:"first_use,omitempty"`
}

type accountView struct {
	ID       string       `json:"id"`
	Label    string       `json:"label"`
	Provider string       `json:"provider"`
	Color    int          `json:"color,omitempty"` // from 1, see colors
	State    state        `json:"state"`
	At       int64        `json:"at,omitempty"`
	Error    string       `json:"error,omitempty"`
	Running  int          `json:"running,omitempty"` // requests
	Used     *float64     `json:"used,omitempty"`    // percent of the running window
	WeekUsed *float64     `json:"week_used,omitempty"`
	LastUse  int64        `json:"last_use,omitempty"`
	Windows  []windowView `json:"windows"`
}

type statusView struct {
	Version      string         `json:"version"`
	Now          int64          `json:"now"`
	Since        int64          `json:"since,omitempty"` // when the plugin first saw an account
	Stale        bool           `json:"stale"`           // the account list is old or was never read
	Error        string         `json:"error,omitempty"`
	HistoryError string         `json:"history_error,omitempty"`
	WaitSeconds  float64        `json:"wait_seconds"`
	Queued       int            `json:"queued"`  // requests that wait for an account
	Running      map[string]int `json:"running"` // requests by account ID, also on accounts not shown
	Accounts     []accountView  `json:"accounts"`
}

// colors numbers the accounts the way Best Before's page does, so an account
// has the same color on both: those with a weekly reading, by provider, then
// priority, then ID. The caller holds st.
func colors() map[string]int {
	var ids []string
	for _, id := range st.order {
		if st.accounts[id].week.known {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(x, y string) int {
		a, b := st.accounts[x], st.accounts[y]
		return cmp.Or(strings.Compare(a.provider, b.provider), cmp.Compare(b.priority, a.priority), strings.Compare(x, y))
	})
	out := map[string]int{}
	for i, id := range ids {
		out[id] = i + 1
	}
	return out
}

func report(now time.Time) statusView {
	st.Lock()
	defer st.Unlock()
	out := statusView{
		Version: pluginVersion, Now: now.Unix(), HistoryError: st.histErr,
		Stale:       now.Sub(st.fetchedAt) > 4*pollEvery+httpClient.Timeout,
		WaitSeconds: st.cfg.wait.Seconds(), Running: map[string]int{}, Accounts: []accountView{},
	}
	if st.lastErr != nil {
		out.Error = st.lastErr.Error()
	}
	for _, r := range st.requests {
		if r.account != "" {
			out.Running[r.account]++
		}
	}
	_, out.Queued = busy("", now)
	for _, t := range st.accounts {
		if s := toUnix(t.firstSeen); s > 0 && (out.Since == 0 || s < out.Since) {
			out.Since = s
		}
	}
	color := colors()
	for _, id := range st.order {
		t := st.accounts[id]
		p := planFor(t, now)
		v := accountView{ID: id, Label: t.label, Provider: t.provider, Color: color[id], State: p.State, At: toUnix(p.At), Error: t.err,
			Running: out.Running[id], LastUse: toUnix(t.lastUse), Windows: []windowView{}}
		if t.short.running(now) {
			v.Used = &t.short.used
		}
		if t.week.running(now) {
			v.WeekUsed = &t.week.used
		}
		for _, w := range t.windows {
			v.Windows = append(v.Windows, windowView{toUnix(w.start), toUnix(w.end), w.by, toUnix(w.sentAt), toUnix(w.firstUse)})
		}
		out.Accounts = append(out.Accounts, v)
	}
	sort.SliceStable(out.Accounts, func(i, j int) bool {
		a, b := out.Accounts[i], out.Accounts[j]
		if off := a.State == stateOff; off != (b.State == stateOff) {
			return !off
		}
		if a.Provider != b.Provider {
			return a.Provider < b.Provider
		}
		return a.Label < b.Label
	})
	return out
}

func handleManagement(body []byte, now time.Time) ([]byte, error) {
	var req struct{ Path string }
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	path := strings.TrimRight(req.Path, "/")
	switch {
	// The core checked the management key before calling the plugin.
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/"+pluginID+"/status"):
		raw, err := json.Marshal(report(now))
		if err != nil {
			return nil, err
		}
		return respond(http.StatusOK, "application/json", "", raw)
	case strings.HasSuffix(path, "/plugins/"+pluginID+"/status"):
		// Resource routes need no key, so the page is static. Its script
		// fetches the status with the management key.
		return respond(http.StatusOK, "text/html; charset=utf-8",
			"default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'", statusPageHTML)
	}
	return respond(http.StatusNotFound, "application/json", "", []byte(`{"error":"not found"}`))
}

func respond(code int, contentType, policy string, body []byte) ([]byte, error) {
	h := http.Header{}
	h.Set("Content-Type", contentType)
	h.Set("Cache-Control", "no-store")
	if policy != "" {
		h.Set("Content-Security-Policy", policy)
	}
	return okEnvelope(map[string]any{"StatusCode": code, "Headers": h, "Body": body})
}
