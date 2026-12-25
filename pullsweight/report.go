package main

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"sort"
	"strings"
	"time"
)

// seriesGroups is how many groups get their own color in the chart. The rest
// add up to "other".
const seriesGroups = 6

// report is the answer. A field that a page older than 0.5.0 doesn't know is
// missing from the answer to its range.
type report struct {
	Version    string      `json:"version"`
	Now        time.Time   `json:"now"`
	Range      string      `json:"range,omitempty"`
	Window     *timeSpan   `json:"window,omitempty"` // from and to, as the page asked
	From       time.Time   `json:"from"`
	DataSince  time.Time   `json:"data_since,omitzero"`
	SavedSince int64       `json:"saved_since,omitempty"`       // the first hour that a teammate's computer reported on, in Unix seconds
	ExactSince int64       `json:"chats_exact_since,omitempty"` // Unix seconds. Chats are exact in a window that starts then or later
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
	SentSeries series      `json:"sent_series"`           // result bytes instead of calls, with each built-in tool as its own group
	DeadWeight *deadWeight `json:"dead_weight,omitempty"` // about now, so missing in a window from the past
	Before     *before     `json:"before,omitempty"`
}

// timeSpan is a time in Unix seconds.
type timeSpan struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
}

// savedView is what rtk and context-mode kept out of the model's context in
// the window, in tokens.
type savedView struct {
	RTK   int64      `json:"rtk_tokens"`
	Ctx   int64      `json:"ctx_tokens"`     // context-mode counts bytes: 4 of them make a token
	Bars  []savedBar `json:"bars,omitempty"` // for a range
	Hours [][3]int64 `json:"hours,omitzero"` // for from and to: hour start in Unix seconds, rtk's tokens, context-mode's
}

// savedBar is one hour of the 24h range or one of the viewer's days of the
// others. Bars without savings are there too.
type savedBar struct {
	Start int64 `json:"start"` // Unix seconds
	RTK   int64 `json:"rtk_tokens"`
	Ctx   int64 `json:"ctx_tokens"`
}

// before has the totals of the window of the same length just before. A part is
// missing if its records don't cover all of that time. The names of the two are
// exported for the same reason as Recent.
type before struct {
	*CallsBefore
	*SavedBefore
}

type CallsBefore struct {
	Calls  int64 `json:"calls"`
	Errors int64 `json:"errors"`
	Denied int64 `json:"denied"`
	Bytes  int64 `json:"bytes"`
}

type SavedBefore struct {
	RTK int64 `json:"rtk_tokens"`
	Ctx int64 `json:"ctx_tokens"`
}

// newFor is how long a tool is new. Until then nobody can say that it isn't
// needed.
const newFor = 7 * 24 * 3600

// deadWeight adds up the tools nobody called in the last 30 days, whatever
// the window. Each tool counts once, also when its whole server is unused.
type deadWeight struct {
	From  int64 `json:"from,omitempty"` // Unix seconds: 30 days ago, or when the plugin began to count
	Tools int64 `json:"tools"`
	// Request is what they add to an average request of the chats that sent
	// tool definitions. A page older than 0.5.0 gets the size of all of them,
	// although no request carries them all.
	Request int64 `json:"bytes_per_request"`
	First   int64 `json:"first_bytes"`
	Resent  int64 `json:"resent_bytes"`
	// List has these tools, the most bytes first. Tools offered for less than
	// newFor are neither in it nor in the numbers above.
	List []deadTool `json:"list,omitzero"`
	// Part has the definitions that some agents sent for nothing while others
	// called the tool by its other name. Their bytes are in the numbers above, and
	// Tools doesn't count them.
	Part []deadTool `json:"part,omitempty"`
	// Unseen adds up the tools without a call that aren't in the numbers above,
	// because the plugin can't be sure that nobody called them.
	Unseen *unseen `json:"unseen,omitempty"`
}

type unseen struct {
	Tools  int64 `json:"tools"`
	Part   int64 `json:"part,omitempty"` // as in deadWeight, and not among Tools
	First  int64 `json:"first_bytes"`
	Resent int64 `json:"resent_bytes"`
}

// deadTool is a tool that nobody called in the last 30 days.
type deadTool struct {
	Group    string `json:"group"`  // the row it is under, such as mcp:notion
	Server   string `json:"server"` // the name of that row
	Key      string `json:"key"`
	Name     string `json:"name"`
	Defs     int64  `json:"def_bytes"`
	First    int64  `json:"first_bytes"` // as in Recent
	Resent   int64  `json:"resent_bytes"`
	Chats    int64  `json:"chats"`               // chats of these 30 days that carried it
	LastUsed int64  `json:"last_used"`           // before them, in Unix seconds. 0 for never
	Offered  int64  `json:"first_offered"`       // Unix seconds
	UnusedIn string `json:"unused_in,omitempty"` // as in Recent
}

// add joins the entry of a tool's other name.
func (x *deadTool) add(o deadTool) {
	x.Defs, x.LastUsed, x.Offered = max(x.Defs, o.Defs), max(x.LastUsed, o.LastUsed), min(x.Offered, o.Offered)
	x.First, x.Resent, x.Chats = x.First+o.First, x.Resent+o.Resent, x.Chats+o.Chats
}

// Recent is what the last 30 days say about a tool, or about a plugin or
// server, whatever the window. Rows without a definition have none. The name is
// exported because encoding/json can't read into an embedded pointer to an
// unexported type.
type Recent struct {
	// LastUsed is in Unix seconds, and 0 for no call seen. For an idle or unseen
	// row it is from before the 30 days, or 0 for a range.
	LastUsed int64 `json:"last_used"`
	Idle     bool  `json:"idle"` // offered and never called
	// What an idle tool's definition cost: its bytes once per chat that was
	// offered it, and its bytes for every later request of those chats.
	First  *int64 `json:"idle_first_bytes,omitempty"`
	Resent *int64 `json:"idle_resent_bytes,omitempty"`
	// The rest isn't in the answer to a range. DefFirst and DefResent are the
	// same costs for every row, idle or used.
	DefFirst  int64 `json:"def_first_bytes,omitempty"`
	DefResent int64 `json:"def_resent_bytes,omitempty"`
	Offered   int64 `json:"first_offered,omitempty"` // when an agent first sent the definition, in Unix seconds
	New       bool  `json:"new,omitempty"`           // idle or unseen, but offered for less than newFor, so not counted
	// Unseen is true without a call that the plugin saw, when an agent whose calls
	// it can't follow for certain was offered the row. So it isn't idle.
	Unseen bool `json:"unseen,omitempty"`
	// UnusedIn has the agents that sent the definition and didn't call the tool,
	// while others called it by its other name. UnseenIn has them if the plugin
	// can't be sure, as with Unseen. A definition for less than newFor has neither.
	UnusedIn string `json:"unused_in,omitempty"`
	UnseenIn string `json:"unseen_in,omitempty"`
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
	ChatsMax  int64        `json:"chats_max,omitempty"`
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

// totals are exact, but for chats in a window from the past. Their number can be
// a range, here and in every row: chats is the least it can be, and chats_max
// the most. Without a chats_max, chats is exact.
type totals struct {
	Calls        int64 `json:"calls"`
	Errors       int64 `json:"errors"`
	Denied       int64 `json:"denied"` // calls the agent didn't run
	Bytes        int64 `json:"bytes"`
	Chats        int64 `json:"chats"` // chats with a request in the window
	ChatsMax     int64 `json:"chats_max,omitempty"`
	ToolChats    int64 `json:"tool_chats"` // of those, chats that called a tool
	ToolChatsMax int64 `json:"tool_chats_max,omitempty"`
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
	maxChats
	*Recent
}

// maxChats are the most that Chats and Offered of a row can be. Before
// chats_exact_since, Offered and Defs go by the largest tool set of a chat's
// life, because the database doesn't have the one it had at the time.
type maxChats struct {
	ChatsMax   int64 `json:"chats_max,omitempty"`
	OfferedMax int64 `json:"offered_max,omitempty"`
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
	// Agent says whose built-in tool this is if another one has the same name
	// but for upper and lower case, such as Read and read. In Names it says who
	// uses that name.
	Agent string `json:"agent,omitempty"`
	// Names has a row for each name of an MCP tool that agents write in two ways.
	Names []*toolRow `json:"names,omitempty"`
	maxChats
	*Recent
}

type detailRow struct {
	Name     string `json:"name"`
	Calls    int64  `json:"calls"`
	Errors   int64  `json:"errors"`
	Bytes    int64  `json:"bytes"`
	Chats    int64  `json:"chats"`
	ChatsMax int64  `json:"chats_max,omitempty"`
}

type personRow struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Known  bool   `json:"known"`            // named by a Fair Share person
	Former bool   `json:"former,omitempty"` // one who left
	Calls  int64  `json:"calls"`
	Chats  int64  `json:"chats"`
	// ChatsMax is the most Chats can be.
	ChatsMax int64 `json:"chats_max,omitempty"`
	// RTKReport is when this person's reporter last sent anything. It is about
	// now, so a window from the past has none. A range forgets it after 30 days.
	RTKReport time.Time `json:"rtk_report,omitzero"`
	RTKShare  float64   `json:"rtk_share"` // share of their shell commands rtk rewrote in the window
	// RTKCommands is how many commands that share is of.
	RTKCommands int64 `json:"rtk_commands,omitempty"`
	// SavedTokens is what rtk and context-mode saved them in the window. It is
	// missing, not 0, for someone whose computer hadn't reported by then.
	SavedTokens *int64 `json:"saved_tokens,omitempty"`
	// LastCall is the hour of their last call in the last 30 days, in Unix
	// seconds. If their last report is much older, the reporter has stopped.
	LastCall int64 `json:"last_call,omitempty"`
	lastCall int64 // the last hour with a call in the window
}

type countRow struct {
	Name     string `json:"name"`
	Chats    int64  `json:"chats"`
	ChatsMax int64  `json:"chats_max,omitempty"`
}

type health struct {
	Scanned     int64     `json:"scanned"`
	Dropped     int64     `json:"dropped"`
	Failed      int64     `json:"failed"`
	LastError   string    `json:"last_error,omitempty"`
	LastErrorAt time.Time `json:"last_error_at,omitzero"`
	SaveError   string    `json:"save_error,omitempty"`
	SaveErrorAt time.Time `json:"save_error_at,omitzero"` // since when saving fails
	StartedAt   time.Time `json:"started_at,omitzero"`    // since when Scanned counts
	DataFile    string    `json:"data_file"`
}

// callerScopeFor matches session.CallerScope in the core
// (sdk/cliproxy/session/identity.go). Fair Share's principal for a person is
// "fairshare:<name>".
func callerScopeFor(principal string) string {
	sum := sha256.Sum256([]byte("cli-proxy-api:caller-scope:v1\x00" + principal))
	return hex.EncodeToString(sum[:])
}

// sheet has the rows of a report's tables while they fill up.
type sheet struct {
	groups  map[string]*groupRow
	details map[string]map[string]*detailRow // by table: shell, skills, agents and commands
	chats   map[string][]chatCount           // what chatsOf found
	same    func(tool string) string         // a tool's other name, as sameTool gives it
	both    map[string]*maxCount             // chats that called a tool by either name, by its short one
}

// maxCount is a number of chats as a chatCount points to it.
type maxCount struct{ n, max int64 }

func newSheet(same func(string) string) *sheet {
	return &sheet{groups: map[string]*groupRow{}, details: map[string]map[string]*detailRow{"shell": {}, "skills": {}, "agents": {}, "commands": {}}, chats: map[string][]chatCount{},
		same: same, both: map[string]*maxCount{}}
}

// tool returns the rows of a tool and its group, which it adds if they are new.
func (s *sheet) tool(r row) (*groupRow, *toolRow) {
	g := s.groups[r.Group]
	if g == nil {
		k := groupKind(r.Group)
		g = &groupRow{ID: r.Group, Kind: k.kind, Name: k.name, rows: map[string]*toolRow{}}
		s.groups[r.Group] = g
	}
	t := g.rows[r.Key]
	if t == nil {
		t = &toolRow{Key: r.Key, Name: r.Name, Kind: r.Kind}
		g.rows[r.Key] = t
	}
	return g, t
}

// has says whether a tool has a row.
func (s *sheet) has(tool string) bool {
	r := place(tool, "")
	return s.groups[r.Group] != nil && s.groups[r.Group].rows[r.Key] != nil
}

// addCalls adds an hour of calls to one tool to its rows.
func (s *sheet) addCalls(k aggKey, r row, a *agg) {
	g, t := s.tool(r)
	g.Calls += a.Calls
	g.Errors += a.Errors
	g.Denied += a.Denied
	g.Bytes += a.Bytes
	t.Calls += a.Calls
	t.Errors += a.Errors
	t.Denied += a.Denied
	t.Bytes += a.Bytes
	if table, name := detailKey(k.Tool, k.Detail); table != "" {
		x := s.details[table][name]
		if x == nil {
			x = &detailRow{Name: name}
			s.details[table][name] = x
		}
		x.Calls += a.Calls
		x.Errors += a.Errors
		x.Bytes += a.Bytes
	}
}

// chatsOf lists the counts that a chat with calls to a tool belongs to: its
// rows, and total. A tool without calls in the window has no rows, and none of
// these. Call it only once every call is in the rows.
func (s *sheet) chatsOf(key string, total chatCount) []chatCount {
	if out, ok := s.chats[key]; ok {
		return out // many chats call the same tools
	}
	tool, detail, _ := strings.Cut(key, "\x00")
	r := place(tool, detail)
	var out []chatCount
	if g := s.groups[r.Group]; g != nil {
		out = append(out, total, chatCount{&g.Chats, &g.ChatsMax})
		if t := g.rows[r.Key]; t != nil {
			out = append(out, chatCount{&t.Chats, &t.ChatsMax})
			if g.rows[s.same(tool)] != nil {
				short := shortName(tool)
				if s.both[short] == nil {
					s.both[short] = &maxCount{}
				}
				out = append(out, chatCount{&s.both[short].n, &s.both[short].max})
			}
		}
		if table, name := detailKey(tool, detail); table != "" {
			if x := s.details[table][name]; x != nil {
				out = append(out, chatCount{&x.Chats, &x.ChatsMax})
			}
		}
	}
	s.chats[key] = out
	return out
}

// report puts a report together from the rows in d. The caller holds st if d is
// the plugin's own.
func (d *db) report(a *asked) report {
	w, person := a.w, a.person
	out := report{Version: pluginVersion, Now: a.now, Range: w.rng, From: time.Unix(w.from, 0), Person: person, Health: a.health,
		Shell: []detailRow{}, Skills: []detailRow{}, Agents: []detailRow{}, Commands: []detailRow{}, Denied: []deniedRow{}, Groups: []*groupRow{},
		RTK: rtkView{Programs: []rtkProgram{}}, Ctx: ctxView{Kinds: []ctxKind{}}, People: []personRow{}, Clients: []countRow{}}
	if w.rng == "" {
		out.Window, out.ExactSince = &timeSpan{w.from, w.to}, d.exact
	}
	if d.since != 0 {
		out.DataSince = time.Unix(d.since, 0)
	}
	people := map[string]*personRow{}
	personOf := func(id string) *personRow {
		p := people[id]
		if p == nil {
			p = &personRow{ID: id}
			if n, ok := a.names[id]; ok {
				p.Name, p.Known = n, true
			} else if n, ok := a.former[id]; ok {
				p.Name, p.Known, p.Former = n, true, true
			} else if id == "" {
				p.Name = "No key"
			} else {
				p.Name = "Key " + clip(id, 8)
			}
			people[id] = p
		}
		return p
	}

	// A page older than 0.5.0 gets a row for each name.
	same := func(string) string { return "" }
	if w.rng == "" {
		same = d.sameTool(a.history.apart)
	}
	rows, lastCall := newSheet(same), map[string]int64{}
	perHour, sentPerHour, sent := map[int64]map[string]int64{}, map[int64]map[string]int64{}, map[string]int64{}
	for k, a := range d.hours {
		if !w.has(k.Hour) {
			if w.rng == "" {
				lastCall[k.Person] = max(lastCall[k.Person], k.Hour)
			}
			continue
		}
		p := personOf(k.Person)
		p.Calls += a.Calls
		p.lastCall = max(p.lastCall, k.Hour)
		if person != "" && k.Person != person {
			continue
		}
		out.Totals.Calls += a.Calls
		out.Totals.Errors += a.Errors
		out.Totals.Denied += a.Denied
		out.Totals.Bytes += a.Bytes
		r := place(k.Tool, k.Detail)
		rows.addCalls(k, r, a)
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

	clients := map[string]*countRow{}
	d.countChats(a, &out, rows, personOf, clients)
	for _, g := range rows.groups {
		for _, t := range g.rows {
			g.Defs += t.Defs
		}
	}
	if w.live {
		out.DeadWeight = fillRecent(d, a, rows)
	}
	if w.rng == "" {
		nameAgents(d, a, rows)
		joinNames(rows)
	}
	for _, g := range rows.groups {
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
	out.Shell = sortedDetails(rows.details["shell"])
	out.Skills = sortedDetails(rows.details["skills"])
	out.Agents = sortedDetails(rows.details["agents"])
	out.Commands = sortedDetails(rows.details["commands"])
	commands := fillRTK(d, &out.RTK, w, person)
	fillCtx(d, &out.Ctx, w, person)
	saved := fillSaved(d, &out.Saved, w, person)
	reportsFrom := a.reportsFrom(d)
	if w.rng == "" {
		// Someone's computer can have reported without a request here, for
		// example before the plugin was there.
		for id := range saved {
			personOf(id)
		}
		for id := range commands {
			personOf(id)
		}
		for id, t := range reportsFrom {
			if (person == "" || id == person) && (out.SavedSince == 0 || t < out.SavedSince) {
				out.SavedSince = t
			}
		}
		out.Before = d.totalsBefore(a, out.SavedSince)
	}
	for id, p := range people {
		if n := commands[id]; n != nil && n[0]+n[1] > 0 {
			p.RTKShare = float64(n[0]) / float64(n[0]+n[1])
			if w.rng == "" {
				p.RTKCommands = n[0] + n[1]
			}
		}
		// Whether their computer had reported by the end of the window.
		at, reports := d.reported[id]
		if w.rng != "" {
			reports = reports && at >= d.from*3600
		} else if t, ok := reportsFrom[id]; !reports || !w.live {
			reports = ok && t < w.end*3600
		}
		if reports {
			n := saved[id]
			p.SavedTokens = &n
		}
		if reports && w.live && at != 0 {
			p.RTKReport = time.Unix(at, 0)
		}
		if w.rng == "" && w.live {
			p.LastCall = max(lastCall[id], p.lastCall) * 3600
		}
		out.People = append(out.People, *p)
	}
	sort.Slice(out.People, func(i, j int) bool {
		a, b := out.People[i], out.People[j]
		if a.Calls != b.Calls {
			return a.Calls > b.Calls
		}
		return a.Name < b.Name
	})
	for _, c := range clients {
		out.Clients = append(out.Clients, *c)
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
	out.Denied = deniedRows(d, w, person)
	return out
}

// reportsFrom is the first hour that each person's computer reported on, in
// Unix time.
func (a *asked) reportsFrom(d *db) map[string]int64 {
	out := map[string]int64{}
	for _, m := range []map[string]int64{a.history.reports, d.reports} {
		for id, t := range m {
			if old, ok := out[id]; !ok || t < old {
				out[id] = t
			}
		}
	}
	return out
}

// totalsBefore adds up the window just before, or the parts of it that the
// records cover. nil if they cover none.
func (d *db) totalsBefore(a *asked, savedSince int64) *before {
	if a.before != nil {
		d = a.before
	}
	w := a.w.before()
	if w.start < d.from {
		return nil
	}
	in := func(hour int64, person string) bool { return w.has(hour) && (a.person == "" || person == a.person) }
	var out before
	if d.since != 0 && w.from >= d.since {
		c := &CallsBefore{}
		for k, x := range d.hours {
			if in(k.Hour, k.Person) {
				c.Calls += x.Calls
				c.Errors += x.Errors
				c.Denied += x.Denied
				c.Bytes += x.Bytes
			}
		}
		out.CallsBefore = c
	}
	if savedSince != 0 && w.from >= savedSince {
		v := &SavedBefore{}
		for k, n := range d.saved {
			if in(k.Hour, k.Person) {
				v.RTK += n[0]
			}
		}
		for k, n := range d.ctx {
			if in(k.Hour, k.Person) {
				v.Ctx += n[1]
			}
		}
		v.Ctx /= 4
		out.SavedBefore = v
	}
	if out == (before{}) {
		return nil
	}
	return &out
}

// countChats fills in every count of chats but rtk's and context-mode's.
func (d *db) countChats(a *asked, out *report, rows *sheet, personOf func(string) *personRow, clients map[string]*countRow) {
	chats, spare := d.visits(a.w)
	var counts chatCounts
	if spare != nil {
		counts.rows = map[chatCount]*rowChats{}
	}
	picked := func(person string) bool { return a.person == "" || person == a.person }
	all, tools := chatCount{&out.Totals.Chats, &out.Totals.ChatsMax}, chatCount{&out.Totals.ToolChats, &out.Totals.ToolChatsMax}

	hits := map[chatCount]bool{}        // the rows one chat counts toward, and whether that is sure
	offeredBy := map[string]*[2]int64{} // sure and unsure chats per tool set
	for _, v := range chats {
		p := personOf(v.Person)
		counts.add(chatCount{&p.Chats, &p.ChatsMax}, v.Person, v.sure)
		if !picked(v.Person) {
			continue
		}
		counts.add(all, v.Person, v.sure)
		c := clients[v.Client]
		if c == nil {
			c = &countRow{Name: v.Client}
			clients[v.Client] = c
		}
		counts.add(chatCount{&c.Chats, &c.ChatsMax}, v.Person, v.sure)
		if v.set != "" {
			n := offeredBy[v.set]
			if n == nil {
				n = &[2]int64{}
				offeredBy[v.set] = n
			}
			if v.sure && v.setSure {
				n[0]++
			} else {
				n[1]++
			}
		}
		clear(hits)
		for key, sure := range v.each {
			for _, x := range rows.chatsOf(key, tools) {
				hits[x] = hits[x] || sure
			}
		}
		for x, sure := range hits {
			counts.add(x, v.Person, sure)
		}
	}
	for q, left := range spare {
		p := personOf(q.person)
		counts.prove(chatCount{&p.Chats, &p.ChatsMax}, q.person)
		if !picked(q.person) {
			continue
		}
		counts.prove(all, q.person)
		for _, x := range rows.chatsOf(q.key, tools) {
			counts.prove(x, q.person)
			counts.limit(x, q.person, left)
		}
	}
	counts.settle()

	// Many chats share a tool set, so each set is placed once.
	for h, n := range offeredBy {
		offeredGroups, offeredRows := map[string]bool{}, map[string]bool{}
		for _, t := range d.toolsets[h] {
			r := place(t.Name, "")
			g, tr := rows.tool(r)
			if !offeredRows[r.Group+"\x00"+r.Key] {
				offeredRows[r.Group+"\x00"+r.Key] = true
				tr.Offered += n[0]
				tr.OfferedMax += n[0] + n[1]
			}
			tr.Defs = max(tr.Defs, int64(t.Bytes))
			if !offeredGroups[r.Group] {
				offeredGroups[r.Group] = true
				g.Offered += n[0]
				g.OfferedMax += n[0] + n[1]
			}
		}
	}
	for _, g := range rows.groups {
		dropSame(&g.OfferedMax, g.Offered)
		for _, t := range g.rows {
			dropSame(&t.OfferedMax, t.Offered)
		}
	}
}

// dropSame clears the most a count can be if that is what it is.
func dropSame(most *int64, n int64) {
	if *most == n {
		*most = 0
	}
}

// deniedRows lists the calls agents didn't run, by tool, agent and reason.
// The caller holds st if d is the plugin's own.
func deniedRows(d *db, w window, person string) []deniedRow {
	type key struct{ group, tool, detail, agent string }
	rows := map[key]*deniedRow{}
	for k, n := range d.denials {
		if !w.has(k.Hour) || (person != "" && k.Person != person) {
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

// fillCtx adds up what context-mode kept out of context in the window. The
// caller holds st if d is the plugin's own.
func fillCtx(d *db, v *ctxView, w window, person string) {
	kinds := map[string]*ctxKind{}
	chats := map[string]bool{}
	for k, n := range d.ctx {
		if !w.has(k.Hour) || (person != "" && k.Person != person) {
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

// fillRTK fills in what rtk reporters sent for the window and returns each
// person's commands. The caller holds st if d is the plugin's own.
func fillRTK(d *db, v *rtkView, w window, person string) map[string]*rtkCount {
	progs := map[string]*rtkProgram{}
	per := map[string]*rtkCount{}
	for k, n := range d.rtk {
		if !w.has(k.Hour) {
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
		if w.has(k.Hour) && (person == "" || k.Person == person) {
			v.Saved += n[0]
		}
	}
	rtkChats(d, v, w, person)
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
	return per
}

// rtkChats counts the chats where rtk rewrote a command. Some commands may be
// from chats the proxy never saw, so they don't prove one. They only limit the
// number.
func rtkChats(d *db, v *rtkView, w window, person string) {
	from, open := w.firstSecond(), int64(math.MaxInt64)
	var counts chatCounts
	if !w.live {
		open = d.openUntil(w)
		counts.rows = map[chatCount]*rowChats{}
	}
	row := chatCount{&v.Chats, &v.ChatsMax}
	early := map[string]bool{} // the chats that chat_hours has, and whether before it has every chat
	for k := range d.chatHours {
		if k.Detail == rtkRewrote && k.Tool == "" && w.has(k.Hour) {
			early[k.Chat] = early[k.Chat] || k.Hour*3600 < open
		}
	}
	for id, c := range d.chats {
		if person != "" && c.Person != person {
			continue
		}
		before, listed := early[id]
		possible, sure := c.RTK.between(from, open)
		possible = possible && c.First < open
		if possible || listed {
			counts.add(row, c.Person, sure || listed)
		}
		if !w.live && (before || possible && sure) {
			counts.limit(row, c.Person, -1)
		}
	}
	if !w.live {
		for k, n := range d.rtk {
			if w.has(k.Hour) && k.Hour*3600 < open {
				counts.limit(row, k.Person, n[0])
			}
		}
	}
	counts.settle()
}

// savedBars are the bars of a range, still empty: 24 hours, or 7 or 30 of the
// viewer's days.
func savedBars(w window) []savedBar {
	n, step := 24, int64(3600)
	if w.rng != "24h" {
		n, step = int(ranges[w.rng]/(24*time.Hour)), 86400
	}
	out := make([]savedBar, n)
	for i := range out {
		out[i].Start = w.from + int64(i)*step
	}
	return out
}

// fillSaved adds up the tokens rtk and context-mode saved in the window and
// returns each person's. The caller holds st if d is the plugin's own.
func fillSaved(d *db, v *savedView, w window, person string) map[string]int64 {
	hours := map[int64]*[3]int64{} // as savedView.Hours, but with context-mode's bytes
	at := func(hour int64) *[3]int64 {
		h := hours[hour]
		if h == nil {
			h = &[3]int64{hour * 3600}
			hours[hour] = h
		}
		return h
	}
	per, kept := map[string]int64{}, map[string]int64{}
	for k, n := range d.saved {
		if !w.has(k.Hour) {
			continue
		}
		per[k.Person] += n[0]
		if person == "" || k.Person == person {
			v.RTK += n[0]
			at(k.Hour)[1] += n[0]
		}
	}
	for k, n := range d.ctx {
		if !w.has(k.Hour) {
			continue
		}
		kept[k.Person] += n[1]
		if person == "" || k.Person == person {
			at(k.Hour)[2] += n[1]
		}
	}
	for p, n := range kept {
		per[p] += n / 4
	}
	rows := make([][3]int64, 0, len(hours))
	for _, h := range hours {
		rows = append(rows, *h)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	// Dividing the running total of bytes, not each hour's, makes the hours add
	// up to the whole.
	bytes := int64(0)
	for i := range rows {
		bytes += rows[i][2]
		rows[i][2] = bytes/4 - v.Ctx
		v.Ctx = bytes / 4
	}
	if w.rng == "" {
		v.Hours = rows
		return per
	}
	// An hour counts in the bar it starts in. A teammate's clock can run
	// ahead, and the last bar takes those hours, so the bars add up.
	v.Bars = savedBars(w)
	for _, h := range rows {
		i := sort.Search(len(v.Bars), func(i int) bool { return v.Bars[i].Start > h[0] })
		b := &v.Bars[max(i-1, 0)]
		b.RTK += h[1]
		b.Ctx += h[2]
	}
	return per
}

// fillRecent says when each tool, plugin and server was last called in the last
// 30 days, and what their definitions cost. An idle tool gets a row even when
// nobody was offered it in the window. The caller holds st if d is the
// plugin's own.
func fillRecent(d *db, a *asked, rows *sheet) *deadWeight {
	from, forRange := a.recent, a.w.rng != ""
	type sender struct {
		toolset string
		follows bool
	}
	type sends struct{ chats, later, since int64 }
	senders := map[sender]*sends{}
	since := map[string]int64{} // when a tool was first offered
	offered := func(tool string, t int64) {
		if old, ok := since[tool]; !ok || t < old {
			since[tool] = t
		}
	}
	lastTool, lastGroup := map[string]int64{}, map[string]int64{}
	lastName := map[string]int64{} // as lastTool, but by the name as the agent writes it
	requests := int64(0)
	for _, c := range d.chats {
		if c.Last < from || (a.person != "" && c.Person != a.person) {
			continue
		}
		for k, u := range c.Used {
			if u[1] < from {
				continue
			}
			// A Skill call that loads a plugin's skill uses the plugin and the
			// Skill tool.
			tool, detail, _ := strings.Cut(k, "\x00")
			t, g := plainName(tool), plainName(place(tool, detail).Group)
			lastTool[t], lastGroup[g] = max(lastTool[t], u[1]), max(lastGroup[g], u[1])
			lastName[tool] = max(lastName[tool], u[1])
		}
		if c.Toolset != "" {
			k := sender{c.Toolset, callsByName(c.Client)}
			n := senders[k]
			if n == nil {
				n = &sends{since: math.MaxInt64}
				senders[k] = n
			}
			later := requestsSince(c, from) - 1
			n.chats++
			n.later += later
			requests += 1 + later
			if c.Added == nil {
				n.since = min(n.since, c.First)
				continue
			}
			for _, t := range d.toolsets[c.Toolset] {
				offered(t.Name, c.offeredSince(t.Name))
			}
		}
	}

	type def struct {
		bytes, chats, first, resent int64
		unsure                      bool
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
			x.chats += n.chats
			x.first += int64(t.Bytes) * n.chats
			x.resent += int64(t.Bytes) * n.later
			offered(t.Name, n.since)
			if !k.follows || hosted(t.Name) {
				x.unsure = true
				if g, _ := groupOf(t.Name); g != groupBuiltin {
					unsure[plainName(g)] = true
				}
			}
		}
	}

	dead := &deadWeight{}
	if !forRange {
		dead.From, dead.List, dead.Unseen = max(from, d.since), []deadTool{}, &unseen{}
	}
	added := map[*groupRow]bool{}
	addRow := func(name string) (*groupRow, *toolRow) {
		r := place(name, "")
		isNew := rows.groups[r.Group] == nil
		g, t := rows.tool(r)
		if isNew {
			added[g] = true
		}
		return g, t
	}
	for name := range defs {
		if t := a.history.offered.of(name, a.person, earlier); t != 0 {
			offered(name, t)
		}
		// A tool that was called by its other name needs the row of that name too,
		// so that its own can't look unused. Codex can have called it with _ for -,
		// and nobody has that name.
		other := rows.same(name)
		had, sent, used := rows.has(other), defs[other], lastTool[plainName(other)]
		if used == 0 || sent == nil && lastName[other] == 0 || lastTool[plainName(name)] != 0 && !rows.has(name) {
			continue
		}
		if _, t := addRow(other); sent == nil {
			t.Recent = &Recent{LastUsed: used}
		} else if !had {
			t.Defs = sent.bytes
		}
	}
	listed, unseenTools := map[string]int{}, map[string]bool{} // by shortName, because a tool counts once
	wasted := map[string]bool{}                                // definitions of tools that were called by their other name
	for name, x := range defs {
		r, other := place(name, ""), rows.same(name)
		elsewhere := lastTool[plainName(other)]
		recent := &Recent{LastUsed: lastTool[plainName(name)]}
		if !forRange {
			recent.DefFirst, recent.DefResent, recent.Offered = x.first, x.resent, since[name]
		}
		sure := !x.unsure && !unsure[plainName(r.Group)]
		if recent.LastUsed > 0 || !sure && forRange {
			if g := rows.groups[r.Group]; g != nil && g.rows[r.Key] != nil {
				g.rows[r.Key].Recent = recent
			}
			continue
		}
		if recent.Idle, recent.Unseen = sure, !sure; sure {
			recent.First, recent.Resent = &x.first, &x.resent
		}
		if !forRange {
			recent.LastUsed = a.history.tools.of(plainName(name), a.person, later)
			if other != "" && defs[other] == nil && elsewhere == 0 {
				// Nobody sends the other name anymore, so it has no row to say this.
				recent.LastUsed = max(recent.LastUsed, a.history.tools.of(plainName(other), a.person, later))
			}
			recent.New = since[name] > a.now.Unix()-newFor
		}
		g, t := addRow(name)
		if t.Defs == 0 {
			t.Defs = x.bytes
		}
		t.Recent = recent
		if elsewhere != 0 {
			wasted[name] = true
		}
		if recent.New {
			continue
		}
		id, key := name, name
		if other != "" {
			id = shortName(name)
		}
		if elsewhere == 0 && defs[other] != nil {
			key = "mcp__" + id // as the row of both
		}
		if !sure {
			dead.Unseen.First += x.first
			dead.Unseen.Resent += x.resent
			if elsewhere != 0 {
				dead.Unseen.Part++
			} else if !unseenTools[id] {
				unseenTools[id] = true
				dead.Unseen.Tools++
			}
			continue
		}
		dead.Request += x.bytes
		dead.First += x.first
		dead.Resent += x.resent
		if forRange {
			dead.Tools++
			continue
		}
		tool := deadTool{Group: g.ID, Server: g.Name, Key: key, Name: t.Name, Defs: x.bytes, First: x.first, Resent: x.resent,
			Chats: x.chats, LastUsed: recent.LastUsed, Offered: recent.Offered}
		if elsewhere != 0 {
			tool.LastUsed = elsewhere
			dead.Part = append(dead.Part, tool)
			continue
		}
		if i, ok := listed[id]; ok {
			dead.List[i].add(tool)
			continue
		}
		listed[id] = len(dead.List)
		dead.List = append(dead.List, tool)
	}
	if len(wasted) > 0 {
		unused, users := wasteful(d, a, wasted, rows.same)
		for name := range wasted {
			r, other := place(name, ""), rows.same(name)
			t := rows.groups[r.Group].rows[r.Key]
			switch {
			case t.New: // too early to say
			case t.Idle:
				t.UnusedIn = unused[name]
			default:
				t.UnseenIn = unused[name]
			}
			if rows.has(other) {
				rows.groups[r.Group].rows[other].Agent = users[other]
			} else { // the row stands alone, and the tool is used
				t.Idle, t.Unseen, t.New, t.First, t.Resent, t.LastUsed = false, false, false, nil, nil, lastTool[plainName(other)]
			}
		}
		for i := range dead.Part {
			dead.Part[i].UnusedIn = unused[dead.Part[i].Key]
		}
	}
	if !forRange {
		// No request carries the unused tools of everyone.
		dead.Request = (dead.First + dead.Resent + requests/2) / max(requests, 1)
		dead.Tools = int64(len(dead.List))
		for _, list := range [][]deadTool{dead.List, dead.Part} {
			sort.Slice(list, func(i, j int) bool {
				a, b := &list[i], &list[j]
				if a.First+a.Resent != b.First+b.Resent {
					return a.First+a.Resent > b.First+b.Resent
				}
				return a.Key < b.Key
			})
		}
	}

	for name, x := range defs {
		g := rows.groups[place(name, "").Group]
		if g == nil {
			continue
		}
		// A row the window already had keeps its size, which is what the
		// window's requests carried.
		if added[g] {
			g.Defs += x.bytes
		}
		if g.Kind != "plugin" && g.Kind != "mcp" {
			continue
		}
		if g.Recent == nil {
			g.Recent = &Recent{LastUsed: lastGroup[plainName(g.ID)]}
			if g.LastUsed == 0 && !unsure[plainName(g.ID)] {
				g.Idle, g.First, g.Resent = true, new(int64), new(int64)
				g.LastUsed = a.history.groups.of(plainName(g.ID), a.person, later)
			} else if g.LastUsed == 0 && !forRange {
				g.Unseen, g.LastUsed = true, a.history.groups.of(plainName(g.ID), a.person, later)
			}
		}
		if g.Idle {
			*g.First += x.first
			*g.Resent += x.resent
		}
		if !forRange {
			g.DefFirst += x.first
			g.DefResent += x.resent
			if g.Recent.Offered == 0 || since[name] < g.Recent.Offered {
				g.Recent.Offered = since[name]
			}
			g.New = (g.Idle || g.Unseen) && g.Recent.Offered > a.now.Unix()-newFor
		}
	}
	return dead
}

// nameAgents puts the agent beside built-in tools whose names differ only in
// case, such as Claude Code's Read and OpenCode's read, and beside both names of
// an MCP tool.
func nameAgents(d *db, a *asked, rows *sheet) {
	same, agents := map[string]string{}, map[string]map[string]bool{} // the agents of each row that has a double
	double := map[string]*toolRow{}
	add := func(t *toolRow) { double[t.Key], agents[t.Key] = t, map[string]bool{} }
	if g := rows.groups[groupBuiltin]; g != nil {
		for key, t := range g.rows {
			l := strings.ToLower(key)
			if other, ok := same[l]; ok {
				add(t)
				add(g.rows[other])
			}
			same[l] = key
		}
	}
	for _, p := range rows.pairs() {
		add(p.long)
		add(p.short)
	}
	if len(agents) == 0 {
		return
	}
	note := func(tool, client string) {
		if by := agents[tool]; by != nil {
			by[client] = true
		}
	}
	for k := range d.hours {
		if a.w.has(k.Hour) && (a.person == "" || k.Person == a.person) {
			note(k.Tool, k.Client)
		}
	}
	// Nobody called the other rows in the window. Their agents only offered them.
	sets := map[[2]string]bool{} // by agent
	for _, c := range d.chats {
		if a.person == "" || c.Person == a.person {
			sets[[2]string{c.Client, c.Toolset}] = true
		}
	}
	for k, set := range d.chatHours {
		if c := d.chats[k.Chat]; c != nil && (a.person == "" || c.Person == a.person) {
			sets[[2]string{c.Client, set}] = true
		}
	}
	for by := range sets {
		for _, t := range d.toolsets[by[1]] {
			if agents[t.Name] != nil && double[t.Name].Calls == 0 {
				note(t.Name, by[0])
			}
		}
	}
	for tool, by := range agents {
		if len(by) > 0 {
			double[tool].Agent = agentList(by)
		}
	}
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
