package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// pluginVersion is set at release time with -ldflags "-X main.pluginVersion=...".
var pluginVersion = "0.0.0-dev"

const (
	pluginID = "bestbefore"
	// Schema 14 added the session binding advisor this plugin is built on.
	pluginSchema = 14
	maxDecisions = 40
	repoURL      = "https://github.com/isinghmitesh/cli-proxy-plugins"
)

// logoURL is logo.svg. The store entry in store.json points at the same file.
// EasyCLIProxyAPI only loads http and https logo URLs.
const logoURL = "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/bestbefore/logo.svg"

var statusPageHTML = []byte(strings.NewReplacer("{{version}}", html.EscapeString(pluginVersion)).Replace(statusPage))

// decision is one answer to the core, kept for the status page.
type decision struct {
	At         time.Time `json:"at"`
	Providers  string    `json:"providers"`
	Candidates []string  `json:"candidates"`
	Chosen     string    `json:"chosen,omitempty"`
	Label      string    `json:"label,omitempty"`
	Group      string    `json:"group,omitempty"` // the chosen account's group; empty when the core chooses
	Tier       int       `json:"tier,omitempty"`  // the chosen account's Routing page tier
	Reason     string    `json:"reason"`
}

var st = struct {
	sync.Mutex
	configured bool
	stopped    bool // by stop, until the next register
	cfg        settings
	clicked    time.Time // when someone last clicked Refresh on the status page
	watched    time.Time // when an open status page last read the rates
	snap       *snapshot
	lastErr    string
	lastErrAt  time.Time
	decisions  []decision          // newest first
	history    map[string][]sample // by account ID, oldest first
	// history_file, its database, the samples the database doesn't have yet,
	// and the last error reading or writing it. historyDB is nil when it
	// couldn't be opened. Only the holder of historyFiles uses or changes it.
	historyOpen    bool
	historyPath    string
	historyDB      *sqliteDB
	historyNew     []storedSample
	historyErr     string
	historySince   int64               // the database's first sample, in unix seconds; 0 when it has none
	historyChanged bool                // saveHistory has something to do
	historyMissing []string            // accounts that came without history in memory; see readMissing
	decisionsNew   []storedDecision    // decisions the database doesn't have yet, oldest first
	expired        *expiredView        // the ended weeks as last read, without labels; replaced, never changed
	expiredDue     time.Time           // when the next stored week ends, so expired has to be read again
	autoUses       map[string]*autoUse // resets the plugin tried to use, by autoKey, see nextAutoUse
	autoResults    []autoResult        // newest first
}{}

func handleMethod(method string, body []byte) ([]byte, error) {
	switch method {
	case "plugin.register", "plugin.reconfigure":
		return configure(body)
	case "plugin.quiesce", "plugin.shutdown":
		stop()
		return okEnvelope(struct{}{})
	case "scheduler.pick":
		return advise(body, time.Now())
	case "scheduler.pick.cancel", "session_binding.outcome":
		return okEnvelope(struct{}{})
	case "management.register":
		return registerManagement()
	case "management.handle":
		return handleManagement(body, time.Now())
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
	if req.SchemaVersion < pluginSchema {
		return nil, fmt.Errorf("bestbefore needs plugin schema version %d or newer for the session binding advisor, and this core sent %d. Update CLIProxyAPI", pluginSchema, req.SchemaVersion)
	}
	cfg, err := parseConfig(req.ConfigYAML)
	if err != nil {
		return nil, err
	}
	st.Lock()
	st.cfg = cfg
	st.configured, st.stopped = true, false
	st.Unlock()
	openHistory(cfg.historyFile, time.Now())
	// Outside the lock: a restart waits for the old loop, which takes it.
	startPoller(cfg)
	return okEnvelope(registration())
}

// stop ends the background work and saves what isn't saved yet. When the core
// installs another version without a restart, it calls plugin.quiesce on this
// one and keeps it loaded until the plugin is turned off or the core exits. A
// loop that went on would check every account a second time. If the other
// version doesn't load, the core registers this one again, and configure
// starts everything. Until then calls get answers from the last read.
func stop() {
	st.Lock()
	st.stopped = true
	st.Unlock()
	if stopPoller() {
		closeHistory()
	}
}

func registration() map[string]any {
	field := func(name, typ string, def any, desc string) map[string]any {
		return map[string]any{"Name": name, "Type": typ, "Default": def, "Description": desc}
	}
	return map[string]any{
		"schema_version": pluginSchema,
		"metadata": map[string]any{
			"Name":             "Best Before",
			"Version":          pluginVersion,
			"Author":           "isinghmitesh",
			"Logo":             logoURL,
			"GitHubRepository": repoURL,
			"ConfigFields": []any{
				field("management_key_file", "string", "", "File holding the management key, for example ~/.config/bestbefore/management-key. The plugin reads each account's quota from the management API with it."),
				field("management_key", "string", "", "The management key itself, if you'd rather not use a file."),
				field("management_url", "string", defaultURL, "The core's own address. Plain http only on this machine."),
				field("refresh_seconds", "integer", defaultRefresh, "How often the plugin rereads quota, 5 to 3600 seconds."),
				field("usage_refresh_seconds", "integer", defaultUsageRefresh, "Check an account with its provider after this many seconds without fresh quota headers. Set 60 to 86400, or 0 for headers only. The default is 10 minutes. Refresh on the status page checks sooner."),
				field("gate_5h", "number", defaultGate5h, "Percent of the 5-hour window at which an account takes no new sessions."),
				field("gate_7d", "number", defaultGate7d, "Percent of the weekly window at which an account takes no new sessions."),
				field("tie_hours", "number", defaultTieHours, "Weekly resets this close together count as a tie, and the soonest 5-hour reset wins it."),
				field("history_file", "string", defaultHistoryFile, "The SQLite database that keeps each account's quota use and each routing decision. Nothing is deleted from it, and the status page can go back to any day in it."),
				field("auto_use_resets", "boolean", false, "Use banked resets by itself. A reset is used when the week it refills is used up, or kept for the next week if it adds more there. In its last 10 minutes it is used anyway, except a Codex reset that would lose more quota than it adds. A used reset can't be undone."),
			},
		},
		"capabilities": map[string]any{
			"session_binding_advisor": true,
			"management_api":          true,
		},
	}
}

func staleAfter(s settings) time.Duration {
	return max(3*s.refresh, 2*time.Minute)
}

// ---------- session binding advice ----------

// pickRequest is the core's scheduler.pick payload for a session binding
// advisor: only candidate IDs, providers and priorities, across all priority
// tiers. Field names are the Go names; encoding/json also matches them
// case-insensitively.
type pickRequest struct {
	Candidates []struct {
		ID       string
		Provider string
		Priority int
	}
}

// advise answers the core when a session needs an account: its first request,
// or its bound account is gone. An existing binding never reaches the plugin.
func advise(body []byte, now time.Time) ([]byte, error) {
	var req pickRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	cands := make([]candidate, 0, len(req.Candidates))
	ids := make([]string, 0, len(req.Candidates))
	provs := map[string]bool{}
	for _, c := range req.Candidates {
		if id := strings.TrimSpace(c.ID); id != "" {
			p := strings.ToLower(strings.TrimSpace(c.Provider))
			cands = append(cands, candidate{ID: id, Provider: p, Priority: c.Priority})
			ids = append(ids, id)
			provs[p] = true
		}
	}
	d := decision{At: now, Providers: joinKeys(provs), Candidates: ids}

	st.Lock()
	defer st.Unlock()
	decline := func(reason string) ([]byte, error) {
		d.Reason = reason
		record(d)
		keepDecision(now, cands, "")
		return okEnvelope(map[string]any{"Handled": false})
	}
	switch {
	case !st.configured:
		return decline("The plugin has no config yet")
	case st.snap == nil:
		why := "No quota read yet"
		if st.lastErr != "" {
			why += " (" + st.lastErr + ")"
		}
		return decline(why)
	case now.Sub(st.snap.fetchedAt) > staleAfter(st.cfg):
		return decline(fmt.Sprintf("The last quota read is %s old", span(now.Sub(st.snap.fetchedAt))))
	}
	p, ok := choose(rank(cands, st.snap.accounts, now, st.cfg.rules))
	if !ok {
		return decline("No offered account has quota data")
	}
	d.Chosen, d.Label, d.Group, d.Reason = p.ID, p.Label, p.Group, p.Reason
	d.Tier = tierOf(tierList(st.snap), p.Priority)
	record(d)
	keepDecision(now, cands, p.ID)
	return okEnvelope(map[string]any{"AuthID": p.ID, "Handled": true})
}

// span writes a duration the way the status page does, such as "3m" or "2h 5m".
func span(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	switch {
	case m >= 24*60:
		return fmt.Sprintf("%dd %dh", m/(24*60), m%(24*60)/60)
	case m >= 60:
		return fmt.Sprintf("%dh %dm", m/60, m%60)
	case m > 0:
		return fmt.Sprintf("%dm", m)
	}
	return "under 1m"
}

// record keeps a decision for the status page. The caller holds st.
func record(d decision) {
	st.decisions = append([]decision{d}, st.decisions...)
	if len(st.decisions) > maxDecisions {
		st.decisions = st.decisions[:maxDecisions]
	}
}

func joinKeys(m map[string]bool) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}

// ---------- management API ----------

func registerManagement() ([]byte, error) {
	return okEnvelope(map[string]any{
		"routes": []map[string]string{
			{"Method": "GET", "Path": "bestbefore/ranking", "Description": "Each provider's accounts in the order new sessions get them, with the reasons."},
			{"Method": "GET", "Path": "bestbefore/rates", "Description": "Each account's windows and pace from the ranking, worked out again from the readings in memory. The open status page reads it every 10 seconds. It asks no provider for anything."},
			{"Method": "POST", "Path": "bestbefore/refresh", "Description": "The same answer. Also has the plugin check quota with the providers now, for each account without a reading from the last minute."},
			{"Method": "GET", "Path": "bestbefore/history", "Description": "What each account used and where new sessions went between from and to, in Unix seconds and at most 32 days apart. Read from the history database."},
		},
		"resources": []map[string]string{
			{"Path": "status", "Menu": "Best Before", "Description": "Account order page. Signs in with the management key."},
		},
	})
}

type mgmtRequest struct {
	Method string
	Path   string
	Query  url.Values
}

type notOffered struct {
	ID         string      `json:"id"`
	Label      string      `json:"label"`
	Priority   int         `json:"priority"`
	Tier       int         `json:"tier,omitempty"`
	Why        string      `json:"why"`
	Week       *windowView `json:"week,omitempty"`
	FiveHour   *windowView `json:"five_hour,omitempty"`
	Resets     []resetView `json:"resets,omitempty"`
	ResetError string      `json:"reset_error,omitempty"`
	UsageError string      `json:"usage_error,omitempty"`
	RetryAt    time.Time   `json:"retry_at,omitzero"`
	History    [][]any     `json:"history,omitempty"` // as in place
}

// routingView is the core's routing as the status page shows it.
type routingView struct {
	Read            bool   `json:"read"`
	Error           string `json:"error,omitempty"`
	SessionAffinity bool   `json:"session_affinity"` // the core asks the plugin only while this is on
	Strategy        string `json:"strategy,omitempty"`
	Tiers           []int  `json:"tiers"` // credential priorities, highest first; tier 1 is the first
}

type providerRanking struct {
	Provider       string       `json:"provider"`
	QuotaSupported bool         `json:"quota_supported"` // the provider sends quota headers the plugin reads
	Next           string       `json:"next,omitempty"`  // the account a new session gets; empty when the core chooses
	Switch         *switchView  `json:"projected_switch,omitempty"`
	Places         []place      `json:"places"`
	NotOffered     []notOffered `json:"not_offered,omitempty"`
}

type status struct {
	Version       string            `json:"version"`
	Now           time.Time         `json:"now"`
	FetchedAt     time.Time         `json:"fetched_at,omitzero"`
	Stale         bool              `json:"stale"`
	Error         string            `json:"error,omitempty"`
	ErrorAt       time.Time         `json:"error_at,omitzero"`
	Checking      int               `json:"checking,omitempty"`      // accounts that still wait for a check, see nextUsage
	HistoryError  string            `json:"history_error,omitempty"` // history_file couldn't be read or written
	HistorySince  int64             `json:"history_since,omitempty"` // the first reading ever, in unix seconds
	ManagementURL string            `json:"management_url"`
	KeySource     string            `json:"key_source"`
	Rules         map[string]any    `json:"rules"`
	Routing       routingView       `json:"routing"`
	Providers     []providerRanking `json:"providers"`
	Decisions     []decision        `json:"decisions"`
	AutoResults   []autoResult      `json:"auto_results,omitempty"` // the resets the plugin used, or couldn't, since it started
	Expired       *expiredView      `json:"expired,omitempty"`      // left out without a database
}

// report ranks every provider's accounts the way a new session would see
// them, assuming the core offers each account that is neither disabled nor
// cooling down.
func report(now time.Time) status {
	st.Lock()
	out := status{
		Version:       pluginVersion,
		Now:           now,
		Error:         st.lastErr,
		ManagementURL: st.cfg.url,
		KeySource:     st.cfg.keySource(),
		Rules: map[string]any{
			"gate_5h":               st.cfg.rules.gate5h,
			"gate_7d":               st.cfg.rules.gate7d,
			"tie_hours":             st.cfg.rules.tie.Hours(),
			"refresh_seconds":       st.cfg.refresh.Seconds(),
			"usage_refresh_seconds": st.cfg.usageRefresh.Seconds(),
			"auto_use_resets":       st.cfg.autoUse,
		},
		Routing:     routingView{Tiers: []int{}},
		Providers:   []providerRanking{},
		Decisions:   append([]decision{}, st.decisions...),
		AutoResults: slices.Clone(st.autoResults),
	}
	if st.lastErr != "" {
		out.ErrorAt = st.lastErrAt
	}
	_, out.Checking = nextUsage(now)
	out.HistoryError, out.HistorySince = st.historyErr, st.historySince
	if st.historyOpen && st.historyPath == "" {
		out.HistoryError = "The core has no home folder, so history lasts only until it restarts. Set history_file to keep it."
	}
	if st.snap == nil {
		st.Unlock()
		return out
	}
	for i, d := range out.Decisions {
		if a, ok := st.snap.accounts[d.Chosen]; ok && d.Label == "" {
			out.Decisions[i].Label = a.label // from the database, which has only the ID
		}
	}
	r := st.cfg.rules
	accounts := make(map[string]account, len(st.snap.accounts))
	history := make(map[string][][]any)
	samples := make(map[string][]sample) // copies, because thin reuses the originals
	refills := make(map[string]time.Time)
	out.FetchedAt = st.snap.fetchedAt
	out.Stale = now.Sub(st.snap.fetchedAt) > staleAfter(st.cfg)
	rc := st.snap.routing
	tiers := tierList(st.snap)
	out.Expired = viewExpired(now)
	var spreads []spread
	if st.expired != nil {
		spreads = st.expired.spreads
	}
	out.Routing = routingView{Read: rc.read, Error: rc.err, SessionAffinity: rc.sessionAffinity, Strategy: rc.strategy, Tiers: tiers}
	byProvider := map[string]*providerRanking{}
	cands := map[string][]candidate{}
	var names []string
	autos := autoViews(now)
	for _, id := range st.snap.order {
		a := st.snap.accounts[id]
		accounts[id] = a
		samples[id] = slices.Clone(st.history[id])
		pr := byProvider[a.provider]
		if pr == nil {
			pr = &providerRanking{Provider: a.provider, QuotaSupported: readsQuota(a.provider), Places: []place{}}
			byProvider[a.provider] = pr
			names = append(names, a.provider)
		}
		if a.disabled || a.unavailable {
			week, running := effective(a.week, now)
			x := notOffered{ID: id, Label: a.label, Priority: a.priority, Tier: tierOf(tiers, a.priority), Why: "Cooling down", Week: view(week, running), FiveHour: view(effective(a.short, now)), ResetError: a.resets.err, History: historyOf(id)}
			x.Resets = viewResets(a, planResets(a.provider, week, running, a.resets.list, now), now, r.gate7d, othersOut(st.snap.accounts, id, now, r.gate7d))
			x.Resets = viewAutoUse(x.Resets, autos, id)
			if x.Week != nil {
				x.Week.RefilledAt = lastRefill(st.history[id], a.week, now)
			}
			if a.disabled {
				x.Why = "Disabled"
			} else if a.usage.err != "" {
				x.UsageError, x.RetryAt = a.usage.err, a.usage.next
			}
			pr.NotOffered = append(pr.NotOffered, x)
		} else {
			history[id] = historyOf(id)
			refills[id] = lastRefill(st.history[id], a.week, now)
			cands[a.provider] = append(cands[a.provider], candidate{ID: id, Provider: a.provider, Priority: a.priority})
		}
	}
	st.Unlock()
	sort.SliceStable(names, func(i, j int) bool { return providerOrder(names[i]) < providerOrder(names[j]) })
	for _, name := range names {
		pr := byProvider[name]
		pr.Places = append(pr.Places, rank(cands[name], accounts, now, r)...)
		markTiers(pr.Places, tiers)
		for i := range pr.Places {
			pr.Places[i].History = history[pr.Places[i].ID]
			pr.Places[i].Resets = viewAutoUse(pr.Places[i].Resets, autos, pr.Places[i].ID)
			if w := pr.Places[i].Week; w != nil {
				w.RefilledAt = refills[pr.Places[i].ID]
			}
		}
		if p, ok := choose(pr.Places); ok && !out.Stale {
			pr.Next = p.ID
		}
		// With a stale list Next is empty, so this estimates use but no switch.
		if pr.QuotaSupported {
			pr.forecast(cands[name], accounts, samples, now, r)
			pr.addSpreads(spreads, now)
		}
		out.Providers = append(out.Providers, *pr)
	}
	return out
}

// ratesView has the ranking's numbers that change from one moment to the next.
type ratesView struct {
	Now      time.Time              `json:"now"`
	Accounts map[string]accountRate `json:"accounts"` // by ID, those with a window
}

type accountRate struct {
	Week     *windowView `json:"week,omitempty"`
	FiveHour *windowView `json:"five_hour,omitempty"`
}

func rates(s status) ratesView {
	out := ratesView{Now: s.Now, Accounts: map[string]accountRate{}}
	add := func(id string, week, short *windowView) {
		if week != nil || short != nil {
			out.Accounts[id] = accountRate{week, short}
		}
	}
	for _, p := range s.Providers {
		for _, x := range p.Places {
			add(x.ID, x.Week, x.FiveHour)
		}
		for _, x := range p.NotOffered {
			add(x.ID, x.Week, x.FiveHour)
		}
	}
	return out
}

// providerOrder lists the providers with quota data first.
func providerOrder(p string) string {
	switch p {
	case "claude":
		return "0"
	case "codex":
		return "1"
	}
	return "2" + p
}

func handleManagement(body []byte, now time.Time) ([]byte, error) {
	var req mgmtRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	path := strings.TrimRight(req.Path, "/")
	switch {
	// The core checked the management key before calling the plugin.
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/"+pluginID+"/ranking"):
		return jsonResponse(http.StatusOK, report(now))
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/"+pluginID+"/rates"):
		st.Lock()
		st.watched = now
		st.Unlock()
		return jsonResponse(http.StatusOK, rates(report(now)))
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/"+pluginID+"/refresh"):
		st.Lock()
		st.clicked = now
		st.Unlock()
		return jsonResponse(http.StatusOK, report(now))
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/"+pluginID+"/history"):
		return handlePast(req.Query, now)
	case strings.HasSuffix(path, "/plugins/"+pluginID+"/status"):
		// Resource routes need no key, so the page is static. Its script
		// fetches the ranking with the management key.
		h := http.Header{}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
		h.Set("Cache-Control", "no-store")
		return okEnvelope(map[string]any{"StatusCode": http.StatusOK, "Headers": h, "Body": statusPageHTML})
	}
	return jsonResponse(http.StatusNotFound, map[string]string{"error": "not found"})
}

func jsonResponse(code int, v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	return okEnvelope(map[string]any{"StatusCode": code, "Headers": h, "Body": raw})
}
