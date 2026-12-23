package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ranges = map[string]time.Duration{"24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "30d": 30 * 24 * time.Hour}

// seriesGroups is how many groups get their own color in the chart. The rest
// add up to "other".
const seriesGroups = 6

type report struct {
	Version    string      `json:"version"`
	Now        time.Time   `json:"now"`
	Range      string      `json:"range"`
	From       time.Time   `json:"from"`
	DataSince  time.Time   `json:"data_since,omitzero"`
	Person     string      `json:"person,omitempty"`
	Totals     totals      `json:"totals"`
	Series     series      `json:"series"`
	Groups     []*groupRow `json:"groups"`
	Shell      []detailRow `json:"shell"`
	Skills     []detailRow `json:"skills"`
	Agents     []detailRow `json:"agents"`
	Commands   []detailRow `json:"commands"`
	Denied     []deniedRow `json:"denied"`
	RTK        rtkView     `json:"rtk"`
	Ctx        ctxView     `json:"context_mode"`
	People     []personRow `json:"people"`
	Clients    []countRow  `json:"clients"`
	Health     health      `json:"health"`
	Saved      savedView   `json:"saved"`
	SentSeries series      `json:"sent_series"` // result bytes instead of calls, with each built-in tool as its own group
	DeadWeight deadWeight  `json:"dead_weight"`
}

// savedView is what rtk and context-mode kept out of the model's context in
// the range, in tokens.
type savedView struct {
	RTK  int64      `json:"rtk_tokens"`
	Ctx  int64      `json:"ctx_tokens"` // context-mode counts bytes: 4 of them make a token
	Bars []savedBar `json:"bars"`
}

// savedBar is one hour of the 24h range or one of the viewer's days of the
// others. Bars without savings are there too.
type savedBar struct {
	Start int64 `json:"start"` // Unix seconds
	RTK   int64 `json:"rtk_tokens"`
	Ctx   int64 `json:"ctx_tokens"`
}

// deadWeight adds up the tools nobody called in the last 30 days, whatever
// the range. Each tool counts once, also when its whole server is unused.
type deadWeight struct {
	Tools   int64 `json:"tools"`
	Request int64 `json:"bytes_per_request"` // size of their definitions
	First   int64 `json:"first_bytes"`
	Resent  int64 `json:"resent_bytes"`
}

// Recent is what the last 30 days say about a tool, or about a plugin or
// server, whatever the range. Rows without a definition have none. A row
// that is neither used nor idle had no call the plugin saw, and the plugin
// can't be sure there was none. The name is exported because encoding/json
// can't read into an embedded pointer to an unexported type.
type Recent struct {
	LastUsed int64 `json:"last_used"` // Unix seconds, 0 for no call seen
	Idle     bool  `json:"idle"`      // offered and never called
	// What an idle tool's definition cost: its bytes once per chat that was
	// offered it, and its bytes for every later request of those chats.
	First  *int64 `json:"idle_first_bytes,omitempty"`
	Resent *int64 `json:"idle_resent_bytes,omitempty"`
}

// deniedRow is one tool's calls that one agent didn't run, by reason.
type deniedRow struct {
	Group  string `json:"group"`
	Tool   string `json:"tool"`   // the name the page shows
	Detail string `json:"detail"` // the program, skill or subagent type, if any
	Agent  string `json:"agent"`
	Prompt int64  `json:"prompt"` // the user said no
	Auto   int64  `json:"auto"`   // auto mode denied it
	Rule   int64  `json:"rule"`   // a permission rule or approval setting denied it
	Hook   int64  `json:"hook"`   // a hook blocked it
	Total  int64  `json:"total"`
}

// rtkView is what teammates' rtk reporters sent for the range.
type rtkView struct {
	Rewritten int64        `json:"rewritten"`    // commands rtk rewrote
	Passed    int64        `json:"passed"`       // commands it let through unchanged
	Saved     int64        `json:"saved_tokens"` // tokens its filters saved, by rtk's own count
	Chats     int64        `json:"chats"`        // chats where it rewrote a command
	Programs  []rtkProgram `json:"programs"`
}

// ctxView is what context-mode kept out of the model's context, from
// teammates' local reports.
type ctxView struct {
	Kept     int64     `json:"bytes_kept_out"`
	Returned int64     `json:"bytes_returned"`
	Chats    int64     `json:"chats"` // chats where it kept something out
	Kinds    []ctxKind `json:"kinds"`
}

type ctxKind struct {
	Name     string `json:"name"` // context-mode 2's tool, such as Bash, or an earlier version's event type, such as read-redirected
	Events   int64  `json:"events"`
	Kept     int64  `json:"bytes_kept_out"`
	Returned int64  `json:"bytes_returned"`
}

type rtkProgram struct {
	Name      string `json:"name"`
	Rewritten int64  `json:"rewritten"`
	Passed    int64  `json:"passed"`
}

type totals struct {
	Calls     int64 `json:"calls"`
	Errors    int64 `json:"errors"`
	Denied    int64 `json:"denied"` // calls the agent didn't run
	Bytes     int64 `json:"bytes"`
	Chats     int64 `json:"chats"`      // chats with a request in the range
	ToolChats int64 `json:"tool_chats"` // of those, chats that called a tool
}

// series is calls or bytes per hour. Each row is [hour start in Unix seconds,
// the count for each of Groups..., the count for every other group].
type series struct {
	Groups []string  `json:"groups"`
	Hours  [][]int64 `json:"hours"`
}

type groupRow struct {
	ID      string     `json:"id"`
	Kind    string     `json:"kind"` // plugin, mcp, builtin or commands
	Name    string     `json:"name"`
	Calls   int64      `json:"calls"`
	Errors  int64      `json:"errors"`
	Denied  int64      `json:"denied"` // calls the agent didn't run
	Bytes   int64      `json:"bytes"`
	Chats   int64      `json:"chats"`     // chats that called it
	Offered int64      `json:"offered"`   // chats whose agent sent its tool definitions
	Defs    int64      `json:"def_bytes"` // size of its tool definitions, sent with every request
	Rows    []*toolRow `json:"rows"`
	rows    map[string]*toolRow
	*Recent
}

type toolRow struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Kind    string `json:"kind"` // tool, skill, agent or command
	Calls   int64  `json:"calls"`
	Errors  int64  `json:"errors"`
	Denied  int64  `json:"denied"`
	Bytes   int64  `json:"bytes"`
	Chats   int64  `json:"chats"`
	Offered int64  `json:"offered"`
	Defs    int64  `json:"def_bytes"`
	*Recent
}

type detailRow struct {
	Name   string `json:"name"`
	Calls  int64  `json:"calls"`
	Errors int64  `json:"errors"`
	Bytes  int64  `json:"bytes"`
	Chats  int64  `json:"chats"`
}

type personRow struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Known bool   `json:"known"` // named by a Fair Share person
	Calls int64  `json:"calls"`
	Chats int64  `json:"chats"`
	// RTKReport is when this person's rtk reporter last sent anything.
	RTKReport time.Time `json:"rtk_report,omitzero"`
	RTKShare  float64   `json:"rtk_share"` // share of their shell commands rtk rewrote in the range
	// SavedTokens is what rtk and context-mode saved them in the range. It is
	// missing, not 0, for someone whose computer sent no report.
	SavedTokens *int64 `json:"saved_tokens,omitempty"`
}

type countRow struct {
	Name  string `json:"name"`
	Chats int64  `json:"chats"`
}

type health struct {
	Scanned     int64     `json:"scanned"`
	Dropped     int64     `json:"dropped"`
	Failed      int64     `json:"failed"`
	LastError   string    `json:"last_error,omitempty"`
	LastErrorAt time.Time `json:"last_error_at,omitzero"`
	SaveError   string    `json:"save_error,omitempty"`
	DataFile    string    `json:"data_file"`
}

// callerScopeFor matches session.CallerScope in the core
// (sdk/cliproxy/session/identity.go). Fair Share's principal for a person is
// "fairshare:<name>".
func callerScopeFor(principal string) string {
	sum := sha256.Sum256([]byte("cli-proxy-api:caller-scope:v1\x00" + principal))
	return hex.EncodeToString(sum[:])
}

// buildReport answers GET /v0/management/pullsweight/report. Query: range is
// 24h, 7d or 30d; person is a caller scope from people[].id; each name is a
// Fair Share person, which the core knows only by a hash of their name.
func buildReport(q url.Values, now time.Time) report {
	rng := q.Get("range")
	if _, ok := ranges[rng]; !ok {
		rng = "24h"
	}
	person := q.Get("person")
	from := rangeStart(rng, now, q.Get("tz"))
	// An hour counts if it starts inside the range, the same rule the page's
	// chart uses, so the totals add up to the bars.
	fromHour := (from.Unix() + 3599) / 3600
	names := map[string]string{}
	for _, n := range q["name"] {
		if n = strings.TrimSpace(n); n != "" {
			names[callerScopeFor("fairshare:"+n)] = n
		}
	}

	out := report{Version: pluginVersion, Now: now, Range: rng, From: from, Person: person,
		Groups: []*groupRow{}, Shell: []detailRow{}, Skills: []detailRow{}, Agents: []detailRow{}, Commands: []detailRow{}, Denied: []deniedRow{},
		RTK: rtkView{Programs: []rtkProgram{}}, Ctx: ctxView{Kinds: []ctxKind{}}, People: []personRow{}, Clients: []countRow{},
		Saved: savedView{Bars: savedBars(rng, from)}, SentSeries: series{Groups: []string{}, Hours: [][]int64{}}}

	st.Lock()
	defer st.Unlock()
	out.Health = health{Scanned: st.scanned, Dropped: dropped.Load(), Failed: st.failed, LastError: st.lastErr, LastErrorAt: st.lastErrAt, SaveError: st.saveErr, DataFile: st.cfg.dataFile}
	d := st.db
	if d == nil {
		return out
	}
	if d.since != 0 {
		out.DataSince = time.Unix(d.since, 0)
	}

	groups := map[string]*groupRow{}
	group := func(id string) *groupRow {
		g := groups[id]
		if g == nil {
			g = &groupRow{ID: id, rows: map[string]*toolRow{}}
			switch {
			case strings.HasPrefix(id, "plugin:"):
				g.Kind, g.Name = "plugin", id[len("plugin:"):]
			case strings.HasPrefix(id, "mcp:"):
				g.Kind, g.Name = "mcp", id[len("mcp:"):]
			case id == groupCommands:
				g.Kind, g.Name = "commands", "Slash commands"
			default:
				g.Kind, g.Name = "builtin", "Built-in tools"
			}
			groups[id] = g
		}
		return g
	}
	toolRowOf := func(r row) (*groupRow, *toolRow) {
		g := group(r.Group)
		t := g.rows[r.Key]
		if t == nil {
			t = &toolRow{Key: r.Key, Name: r.Name, Kind: r.Kind}
			g.rows[r.Key] = t
		}
		return g, t
	}
	tables := map[string]map[string]*detailRow{"shell": {}, "skills": {}, "agents": {}, "commands": {}}
	detailOf := func(tool, detail string) *detailRow {
		table, name := detailKey(tool, detail)
		if table == "" {
			return nil
		}
		r := tables[table][name]
		if r == nil {
			r = &detailRow{Name: name}
			tables[table][name] = r
		}
		return r
	}
	people := map[string]*personRow{}
	personOf := func(id string) *personRow {
		p := people[id]
		if p == nil {
			p = &personRow{ID: id}
			if n, ok := names[id]; ok {
				p.Name, p.Known = n, true
			} else if id == "" {
				p.Name = "No key"
			} else {
				p.Name = "Key " + clip(id, 8)
			}
			people[id] = p
		}
		return p
	}

	perHour, sentPerHour, sent := map[int64]map[string]int64{}, map[int64]map[string]int64{}, map[string]int64{}
	for k, a := range d.hours {
		if k.Hour < fromHour {
			continue
		}
		personOf(k.Person).Calls += a.Calls
		if person != "" && k.Person != person {
			continue
		}
		out.Totals.Calls += a.Calls
		out.Totals.Errors += a.Errors
		out.Totals.Denied += a.Denied
		out.Totals.Bytes += a.Bytes
		r := place(k.Tool, k.Detail)
		g, t := toolRowOf(r)
		g.Calls += a.Calls
		g.Errors += a.Errors
		g.Denied += a.Denied
		g.Bytes += a.Bytes
		t.Calls += a.Calls
		t.Errors += a.Errors
		t.Denied += a.Denied
		t.Bytes += a.Bytes
		if dr := detailOf(k.Tool, k.Detail); dr != nil {
			dr.Calls += a.Calls
			dr.Errors += a.Errors
			dr.Bytes += a.Bytes
		}
		h := perHour[k.Hour]
		if h == nil {
			h = map[string]int64{}
			perHour[k.Hour], sentPerHour[k.Hour] = h, map[string]int64{}
		}
		h[r.Group] += a.Calls
		id := r.Group
		if id == groupBuiltin {
			id = r.Key
		}
		sentPerHour[k.Hour][id] += a.Bytes
		sent[id] += a.Bytes
	}

	// A chat counts toward a row if it called the row's tool inside the range.
	clients := map[string]int64{}
	offeredBy := map[string]int64{} // chats in the range per tool set
	fromUnix := from.Unix()
	for _, c := range d.chats {
		if c.Last < fromUnix {
			continue
		}
		personOf(c.Person).Chats++
		if person != "" && c.Person != person {
			continue
		}
		out.Totals.Chats++
		clients[c.Client]++
		if c.Toolset != "" {
			offeredBy[c.Toolset]++
		}
		usedGroups, usedRows, usedDetails := map[string]bool{}, map[string]bool{}, map[*detailRow]bool{}
		for k, u := range c.Used {
			if u[1] < fromUnix {
				continue
			}
			tool, detail, _ := strings.Cut(k, "\x00")
			r := place(tool, detail)
			if g := groups[r.Group]; g != nil {
				if !usedGroups[r.Group] {
					usedGroups[r.Group] = true
					g.Chats++
				}
				if t := g.rows[r.Key]; t != nil && !usedRows[r.Group+"\x00"+r.Key] {
					usedRows[r.Group+"\x00"+r.Key] = true
					t.Chats++
				}
			}
			if table, name := detailKey(tool, detail); table != "" {
				if dr := tables[table][name]; dr != nil && !usedDetails[dr] {
					usedDetails[dr] = true
					dr.Chats++
				}
			}
		}
		if len(usedGroups) > 0 {
			out.Totals.ToolChats++
		}
	}
	// Many chats share a tool set, so each set is placed once.
	for h, chats := range offeredBy {
		offeredGroups, offeredRows := map[string]bool{}, map[string]bool{}
		for _, t := range d.toolsets[h] {
			r := place(t.Name, "")
			g, tr := toolRowOf(r)
			if !offeredRows[r.Group+"\x00"+r.Key] {
				offeredRows[r.Group+"\x00"+r.Key] = true
				tr.Offered += chats
			}
			tr.Defs = max(tr.Defs, int64(t.Bytes))
			if !offeredGroups[r.Group] {
				offeredGroups[r.Group] = true
				g.Offered += chats
			}
		}
	}

	for _, g := range groups {
		for _, t := range g.rows {
			g.Defs += t.Defs
		}
	}
	// The 30 days are the ones the 30d range shows.
	out.DeadWeight = fillRecent(d, groups, toolRowOf, rangeStart("30d", now, q.Get("tz")).Unix(), person)
	for _, g := range groups {
		for _, t := range g.rows {
			g.Rows = append(g.Rows, t)
		}
		sort.Slice(g.Rows, func(i, j int) bool {
			return lessRow(g.Rows[i].Calls, g.Rows[j].Calls, g.Rows[i].Defs, g.Rows[j].Defs, g.Rows[i].Name, g.Rows[j].Name)
		})
		out.Groups = append(out.Groups, g)
	}
	sort.Slice(out.Groups, func(i, j int) bool {
		a, b := out.Groups[i], out.Groups[j]
		return lessRow(a.Calls, b.Calls, a.Defs, b.Defs, a.Name, b.Name)
	})
	out.Shell = sortedDetails(tables["shell"])
	out.Skills = sortedDetails(tables["skills"])
	out.Agents = sortedDetails(tables["agents"])
	out.Commands = sortedDetails(tables["commands"])
	for _, p := range people {
		out.People = append(out.People, *p)
	}
	sort.Slice(out.People, func(i, j int) bool {
		a, b := out.People[i], out.People[j]
		if a.Calls != b.Calls {
			return a.Calls > b.Calls
		}
		return a.Name < b.Name
	})
	for n, c := range clients {
		out.Clients = append(out.Clients, countRow{Name: n, Chats: c})
	}
	sort.Slice(out.Clients, func(i, j int) bool {
		if out.Clients[i].Chats != out.Clients[j].Chats {
			return out.Clients[i].Chats > out.Clients[j].Chats
		}
		return out.Clients[i].Name < out.Clients[j].Name
	})
	called := []string{}
	for _, g := range out.Groups {
		if g.Calls == 0 || len(called) == seriesGroups {
			break
		}
		called = append(called, g.ID)
	}
	out.Series = buildSeries(perHour, called)
	out.SentSeries = buildSeries(sentPerHour, largest(sent))
	out.Denied = deniedRows(d, fromHour, person)
	shares := fillRTK(d, &out.RTK, fromHour, fromUnix, person)
	fillCtx(d, &out.Ctx, fromHour, person)
	saved := fillSaved(d, &out.Saved, fromHour, person)
	for i := range out.People {
		p := &out.People[i]
		if t, ok := d.reported[p.ID]; ok {
			p.RTKReport = time.Unix(t, 0)
			n := saved[p.ID]
			p.SavedTokens = &n
		}
		p.RTKShare = shares[p.ID]
	}
	return out
}

// deniedRows lists the calls agents didn't run, by tool, agent and reason.
// The caller holds st.
func deniedRows(d *db, fromHour int64, person string) []deniedRow {
	type key struct{ group, tool, detail, agent string }
	rows := map[key]*deniedRow{}
	for k, n := range d.denials {
		if k.Hour < fromHour || (person != "" && k.Person != person) {
			continue
		}
		r := place(k.Tool, k.Detail)
		name := r.Name
		if g, _ := groupOf(k.Tool); g != groupBuiltin && r.Kind == "tool" {
			name = strings.TrimPrefix(strings.TrimPrefix(g, "plugin:"), "mcp:") + " " + r.Name
		}
		kk := key{r.Group, name, k.Detail, k.Client}
		x := rows[kk]
		if x == nil {
			x = &deniedRow{Group: r.Group, Tool: name, Detail: k.Detail, Agent: k.Client}
			rows[kk] = x
		}
		switch k.Reason {
		case "prompt":
			x.Prompt += n
		case "auto":
			x.Auto += n
		case "rule":
			x.Rule += n
		case "hook":
			x.Hook += n
		}
		x.Total += n
	}
	out := make([]deniedRow, 0, len(rows))
	for _, x := range rows {
		out = append(out, *x)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Tool+out[i].Detail+out[i].Agent < out[j].Tool+out[j].Detail+out[j].Agent
	})
	return out
}

// fillCtx adds up what context-mode kept out of context in the range. The
// caller holds st.
func fillCtx(d *db, v *ctxView, fromHour int64, person string) {
	kinds := map[string]*ctxKind{}
	chats := map[string]bool{}
	for k, n := range d.ctx {
		if k.Hour < fromHour || (person != "" && k.Person != person) {
			continue
		}
		x := kinds[k.Kind]
		if x == nil {
			x = &ctxKind{Name: k.Kind}
			kinds[k.Kind] = x
		}
		x.Events += n[0]
		x.Kept += n[1]
		x.Returned += n[2]
		v.Kept += n[1]
		v.Returned += n[2]
		if n[1] > 0 {
			chats[k.Person+"\x00"+k.Session] = true
		}
	}
	v.Chats = int64(len(chats))
	for _, x := range kinds {
		v.Kinds = append(v.Kinds, *x)
	}
	sort.Slice(v.Kinds, func(i, j int) bool {
		a, b := v.Kinds[i], v.Kinds[j]
		if a.Kept != b.Kept {
			return a.Kept > b.Kept
		}
		if a.Returned != b.Returned {
			return a.Returned > b.Returned
		}
		return a.Name < b.Name
	})
}

// fillRTK fills in what rtk reporters sent for the range and returns each
// person's share of shell commands rtk rewrote. The caller holds st.
func fillRTK(d *db, v *rtkView, fromHour, fromUnix int64, person string) map[string]float64 {
	progs := map[string]*rtkProgram{}
	per := map[string]*rtkCount{}
	for k, n := range d.rtk {
		if k.Hour < fromHour {
			continue
		}
		pc := per[k.Person]
		if pc == nil {
			pc = &rtkCount{}
			per[k.Person] = pc
		}
		pc[0] += n[0]
		pc[1] += n[1]
		if person != "" && k.Person != person {
			continue
		}
		v.Rewritten += n[0]
		v.Passed += n[1]
		p := progs[k.Program]
		if p == nil {
			p = &rtkProgram{Name: k.Program}
			progs[k.Program] = p
		}
		p.Rewritten += n[0]
		p.Passed += n[1]
	}
	for k, n := range d.saved {
		if k.Hour >= fromHour && (person == "" || k.Person == person) {
			v.Saved += n[0]
		}
	}
	for _, c := range d.chats {
		if c.RTK[0] > 0 && c.RTK[1] >= fromUnix && (person == "" || c.Person == person) {
			v.Chats++
		}
	}
	for _, p := range progs {
		v.Programs = append(v.Programs, *p)
	}
	sort.Slice(v.Programs, func(i, j int) bool {
		a, b := v.Programs[i], v.Programs[j]
		if a.Rewritten != b.Rewritten {
			return a.Rewritten > b.Rewritten
		}
		if a.Passed != b.Passed {
			return a.Passed > b.Passed
		}
		return a.Name < b.Name
	})
	shares := map[string]float64{}
	for id, n := range per {
		if n[0]+n[1] > 0 {
			shares[id] = float64(n[0]) / float64(n[0]+n[1])
		}
	}
	return shares
}

// savedBars are the bars of a range, still empty: 24 hours, or 7 or 30 of the
// viewer's days. from is the range's start.
func savedBars(rng string, from time.Time) []savedBar {
	n, step := 24, int64(3600)
	if rng != "24h" {
		n, step = int(ranges[rng]/(24*time.Hour)), 86400
	}
	out := make([]savedBar, n)
	for i := range out {
		out[i].Start = from.Unix() + int64(i)*step
	}
	return out
}

// fillSaved adds up the tokens rtk and context-mode saved in the range and
// returns each person's. The caller holds st.
func fillSaved(d *db, v *savedView, fromHour int64, person string) map[string]int64 {
	// An hour counts in the bar it starts in. A teammate's clock can run
	// ahead, and the last bar takes those hours, so the bars add up.
	bar := func(hour int64) *savedBar {
		i := sort.Search(len(v.Bars), func(i int) bool { return v.Bars[i].Start > hour*3600 })
		return &v.Bars[max(i-1, 0)]
	}
	per, kept := map[string]int64{}, map[string]int64{}
	for k, n := range d.saved {
		if k.Hour < fromHour {
			continue
		}
		per[k.Person] += n[0]
		if person == "" || k.Person == person {
			v.RTK += n[0]
			bar(k.Hour).RTK += n[0]
		}
	}
	for k, n := range d.ctx {
		if k.Hour < fromHour {
			continue
		}
		kept[k.Person] += n[1]
		if person == "" || k.Person == person {
			bar(k.Hour).Ctx += n[1]
		}
	}
	for p, n := range kept {
		per[p] += n / 4
	}
	// The bars hold context-mode's bytes until here. Dividing the running
	// total, not each bar, makes them add up to the whole.
	bytes := int64(0)
	for i := range v.Bars {
		b := &v.Bars[i]
		bytes += b.Ctx
		b.Ctx = bytes/4 - v.Ctx
		v.Ctx = bytes / 4
	}
	return per
}

// fillRecent says when each tool, plugin and server was last called since
// from, the start of the last 30 days, and what the idle ones cost. An idle
// tool gets a row even when nobody was offered it in the page's range. The
// caller holds st.
func fillRecent(d *db, groups map[string]*groupRow, toolRowOf func(row) (*groupRow, *toolRow), from int64, person string) deadWeight {
	// Codex writes the - in an MCP name as _ in its code snippets.
	plain := func(name string) string { return strings.ReplaceAll(name, "-", "_") }
	type sender struct {
		toolset string
		follows bool
	}
	type sends struct{ chats, later int64 }
	senders := map[sender]*sends{}
	lastTool, lastGroup := map[string]int64{}, map[string]int64{}
	for _, c := range d.chats {
		if c.Last < from || (person != "" && c.Person != person) {
			continue
		}
		for k, u := range c.Used {
			if u[1] < from {
				continue
			}
			// A Skill call that loads a plugin's skill uses the plugin and the
			// Skill tool.
			tool, detail, _ := strings.Cut(k, "\x00")
			t, g := plain(tool), plain(place(tool, detail).Group)
			lastTool[t], lastGroup[g] = max(lastTool[t], u[1]), max(lastGroup[g], u[1])
		}
		if c.Toolset != "" {
			k := sender{c.Toolset, callsByName(c.Client)}
			if senders[k] == nil {
				senders[k] = &sends{}
			}
			senders[k].chats++
			senders[k].later += requestsSince(c, from) - 1
		}
	}

	type def struct {
		bytes, first, resent int64
		unsure               bool
	}
	defs := map[string]*def{}
	unsure := map[string]bool{} // plugins and servers
	for k, n := range senders {
		for _, t := range d.toolsets[k.toolset] {
			x := defs[t.Name]
			if x == nil {
				x = &def{}
				defs[t.Name] = x
			}
			x.bytes = max(x.bytes, int64(t.Bytes))
			x.first += int64(t.Bytes) * n.chats
			x.resent += int64(t.Bytes) * n.later
			if !k.follows || hosted(t.Name) {
				x.unsure = true
				if g, _ := groupOf(t.Name); g != groupBuiltin {
					unsure[plain(g)] = true
				}
			}
		}
	}

	var dead deadWeight
	added := map[*groupRow]bool{}
	for name, x := range defs {
		r := place(name, "")
		last := lastTool[plain(name)]
		if last == 0 && !x.unsure && !unsure[plain(r.Group)] {
			dead.Tools++
			dead.Request += x.bytes
			dead.First += x.first
			dead.Resent += x.resent
			isNew := groups[r.Group] == nil
			g, t := toolRowOf(r)
			if isNew {
				added[g] = true
			}
			if t.Defs == 0 {
				t.Defs = x.bytes
			}
			t.Recent = &Recent{Idle: true, First: &x.first, Resent: &x.resent}
		} else if g := groups[r.Group]; g != nil && g.rows[r.Key] != nil {
			g.rows[r.Key].Recent = &Recent{LastUsed: last}
		}
	}
	for name, x := range defs {
		g := groups[place(name, "").Group]
		if g == nil {
			continue
		}
		// A row the range already had keeps its size, which is what the
		// range's requests carried.
		if added[g] {
			g.Defs += x.bytes
		}
		if g.Kind != "plugin" && g.Kind != "mcp" {
			continue
		}
		if last := lastGroup[plain(g.ID)]; last > 0 || unsure[plain(g.ID)] {
			g.Recent = &Recent{LastUsed: last}
		} else {
			if g.Recent == nil {
				g.Recent = &Recent{Idle: true, First: new(int64), Resent: new(int64)}
			}
			*g.Recent.First += x.first
			*g.Recent.Resent += x.resent
		}
	}
	return dead
}

// requestsSince is how many requests a chat sent since from. The plugin keeps
// one count per chat, so the requests of a chat that began earlier are spread
// evenly over its life. That matters most for agents that send no session ID,
// where all of a person's requests are one chat that never ends.
func requestsSince(c *chat, from int64) int64 {
	if c.First >= from {
		return c.Requests
	}
	return max(1, c.Requests*(c.Last-from)/(c.Last-c.First))
}

// rangeStart is where a range begins. 24h starts on the hour 23 hours before
// the current one. 7d and 30d start at the viewer's local midnight 6 or 29 days
// ago; tz is the viewer's offset east of UTC in minutes.
func rangeStart(rng string, now time.Time, tz string) time.Time {
	if rng == "24h" {
		return time.Unix((now.Unix()/3600-23)*3600, 0)
	}
	off, err := strconv.Atoi(tz)
	if err != nil || off < -14*60 || off > 14*60 {
		off = 0
	}
	days := int64(ranges[rng] / (24 * time.Hour))
	local := now.Unix() + int64(off)*60
	midnight := local - local%86400
	return time.Unix(midnight-(days-1)*86400-int64(off)*60, 0)
}

// detailKey names the detail table and row that count a call: the program
// for shell tools, the skill, the subagent type or the slash command.
func detailKey(tool, detail string) (table, name string) {
	switch {
	case strings.HasPrefix(tool, "/"):
		return "commands", tool
	case detail == "":
		return "", ""
	case isShell(tool):
		return "shell", detail
	case tool == "Skill":
		return "skills", detail
	case isAgent(tool):
		return "agents", detail
	}
	return "", ""
}

// lessRow puts the most called first, then the largest definitions, which is
// where unused tools cost the most.
func lessRow(callsA, callsB, defsA, defsB int64, nameA, nameB string) bool {
	if callsA != callsB {
		return callsA > callsB
	}
	if defsA != defsB {
		return defsA > defsB
	}
	return nameA < nameB
}

func sortedDetails(m map[string]*detailRow) []detailRow {
	out := make([]detailRow, 0, len(m))
	for _, r := range m {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Calls != out[j].Calls {
			return out[i].Calls > out[j].Calls
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// largest lists the groups with the highest counts, as many as get their own
// color.
func largest(counts map[string]int64) []string {
	ids := make([]string, 0, len(counts))
	for id, n := range counts {
		if n > 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		if counts[ids[i]] != counts[ids[j]] {
			return counts[ids[i]] > counts[ids[j]]
		}
		return ids[i] < ids[j]
	})
	return ids[:min(len(ids), seriesGroups)]
}

func buildSeries(perHour map[int64]map[string]int64, groups []string) series {
	s := series{Groups: groups, Hours: [][]int64{}}
	idx := map[string]int{}
	for i, id := range groups {
		idx[id] = i
	}
	hours := make([]int64, 0, len(perHour))
	for h := range perHour {
		hours = append(hours, h)
	}
	sort.Slice(hours, func(i, j int) bool { return hours[i] < hours[j] })
	for _, h := range hours {
		row := make([]int64, len(s.Groups)+2)
		row[0] = h * 3600
		for g, n := range perHour[h] {
			if i, ok := idx[g]; ok {
				row[1+i] += n
			} else {
				row[len(row)-1] += n
			}
		}
		s.Hours = append(s.Hours, row)
	}
	return s
}
