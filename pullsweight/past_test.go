package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// event is one request of a story: who sent it, in which chat, with which tool
// definitions, and the finished tool calls it carried.
type event struct {
	at                      int64
	person, client, session string
	tools                   []string
	calls                   []call
}

// story is everything a made-up team did. The plugin only keeps sums of it, so
// a test can check them against the truth.
type story struct {
	events []event
	played int64 // up to when it has happened
	exact  int64 // from when the database has the chats of every hour
	rtk    []rtkEvent
	saved  map[savedKey]rtkCount
	ctx    map[ctxKey]ctxCount
}

// rtkEvent is a shell command that rtk's hook saw on someone's computer.
type rtkEvent struct {
	at               int64
	person, session  string
	program          string
	rewritten, known bool // known: the proxy had seen the chat when the report came
}

var storyStart = time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)

// tell makes up a team's days. Many chats go on for days, some people come back
// to an old one, and one agent sends no session ID, so all of a person's
// requests from it are one chat.
func tell(seed int64, days int) *story {
	r := rand.New(rand.NewSource(seed))
	s := &story{saved: map[savedKey]rtkCount{}, ctx: map[ctxKey]ctxCount{}}
	names := []string{"Bash", "Read", "Skill", "Agent", "mcp__github__get_issue", "mcp__plugin_docs_docs__find", "/review", "/docs:write"}
	details := map[string][]string{"Bash": {"git", "go", "ls"}, "Skill": {"pdf", "docs:write"}, "Agent": {"Explore", "docs:checker"}}
	id := 0
	for _, person := range []string{"p1", "p2", "p3"} {
		for c := range 3 + r.Intn(3*days) {
			client, session := "Claude Code", fmt.Sprint(person, "-", c)
			switch r.Intn(6) {
			case 0:
				client, names[0] = "OpenCode", "bash"
				details["bash"] = details["Bash"]
			case 1:
				client, session = "my-agent", ""
			default:
				names[0] = "Bash"
			}
			at := storyStart.Unix() + r.Int63n(int64(days)*86400)
			for range 1 + r.Intn(12) {
				e := event{at: at, person: person, client: client, session: session}
				for range r.Intn(3) {
					id++
					x := call{ID: fmt.Sprint("t", id), Name: names[r.Intn(len(names))], Bytes: r.Intn(5000)}
					if ds := details[x.Name]; ds != nil {
						x.Detail = ds[r.Intn(len(ds))]
					}
					switch r.Intn(12) {
					case 0:
						x.Error = true
					case 1:
						x.Denied = []string{"prompt", "auto", "rule", "hook"}[r.Intn(4)]
					}
					e.calls = append(e.calls, x)
				}
				s.events = append(s.events, e)
				if person != "p3" && session != "" && r.Intn(2) == 0 {
					s.rtk = append(s.rtk, rtkEvent{at: at + r.Int63n(60), person: person, session: session, program: []string{"git", "go"}[r.Intn(2)], rewritten: r.Intn(3) > 0})
				}
				// Usually the next minute, often hours later, sometimes days.
				at += []int64{40, 40, 3000, 3000, 20000, 200000}[r.Intn(6)] + r.Int63n(400)
			}
		}
	}
	sort.SliceStable(s.events, func(i, j int) bool { return s.events[i].at < s.events[j].at })
	sort.SliceStable(s.rtk, func(i, j int) bool { return s.rtk[i].at < s.rtk[j].at })
	// A chat gets more tools as people add servers, and its subagents get fewer.
	sets := map[string][]string{}
	for i := range s.events {
		e := &s.events[i]
		id := e.person + e.client + e.session
		if sets[id] == nil {
			sets[id] = slices.Clone(names[1 : 3+r.Intn(4)])
		}
		if r.Intn(5) == 0 {
			sets[id] = append(slices.Clip(sets[id]), []string{"NotebookEdit", "mcp__notion__search", "mcp__figma__get", "mcp__linear__find"}[r.Intn(4)])
			slices.Sort(sets[id])
			sets[id] = slices.Compact(sets[id])
		}
		if e.tools = sets[id]; r.Intn(6) == 0 {
			e.tools = e.tools[:1]
		}
		// The other agents write an MCP name in either way, also in one chat.
		if e.client != "Claude Code" && r.Intn(2) == 0 {
			e.tools = slices.Clone(e.tools)
			for j, name := range e.tools {
				if strings.HasPrefix(name, "mcp__github__") {
					e.tools[j] = shortName(name)
				}
			}
			for j, x := range e.calls {
				if strings.HasPrefix(x.Name, "mcp__github__") {
					e.calls[j].Name = shortName(x.Name)
				}
			}
		}
	}
	for range 40 * days {
		hour, person := storyStart.Unix()/3600+r.Int63n(int64(days)*24), []string{"p1", "p2"}[r.Intn(2)]
		s.saved[savedKey{hour, person}] = rtkCount{r.Int63n(9000), 3}
		s.ctx[ctxKey{hour, person, fmt.Sprint("s", r.Intn(4)), []string{"Bash", "Read"}[r.Intn(2)]}] = ctxCount{1 + r.Int63n(5), r.Int63n(3) * 4001, r.Int63n(900)}
	}
	return s
}

// definitions gives every tool a definition of its own size.
func definitions(names []string) []offered {
	var out []offered
	for _, n := range names {
		out = append(out, offered{Name: n, Bytes: 100 + 10*len(n)})
	}
	return out
}

// play records the part of the story between two moments, as the worker does.
// It saves now and then, and the reporter sends its rows some minutes late.
func (s *story) play(t *testing.T, d *db, from, to int64) {
	t.Helper()
	s.played = to
	n, seen := 0, map[string]bool{}
	for _, e := range s.events {
		seen[e.person+e.session] = seen[e.person+e.session] || e.at < to
		if e.at < from || e.at >= to {
			continue
		}
		d.record(time.Unix(e.at, 0), e.person, e.client, scanned{Session: e.session, Tools: definitions(e.tools), Calls: e.calls})
		if n++; n%25 == 0 {
			persist(t, d, time.Unix(e.at, 0))
		}
	}
	for i := range s.rtk {
		x := &s.rtk[i]
		if x.at < from || x.at >= to {
			continue
		}
		x.known = seen[x.person+x.session]
		row := []any{x.at, x.session, 0, x.program + " status", fmt.Sprint("rtk", i)}
		if x.rewritten {
			row[2] = 1
		}
		if err := d.recordReport(time.Unix(to, 0), x.person, localReport{V: 1, D: []json.RawMessage{mustJSON(t, row)}}); err != nil {
			t.Fatal(err)
		}
	}
	for k, n := range s.saved {
		if k.Hour*3600 >= from && k.Hour*3600 < to {
			_ = d.recordReport(time.Unix(to, 0), k.Person, localReport{V: 1, S: []json.RawMessage{mustJSON(t, []any{k.Hour * 3600, n[0], n[1]})}})
		}
	}
	for k, n := range s.ctx {
		if k.Hour*3600 >= from && k.Hour*3600 < to {
			_ = d.recordReport(time.Unix(to, 0), k.Person, localReport{V: 1, C: []json.RawMessage{mustJSON(t, []any{k.Hour * 3600, k.Session, k.Kind, n[0], n[1], n[2]})}})
		}
	}
}

// truth has every number of a report, by name. Counts of chats are apart,
// because a report may answer them with a range.
type truth struct {
	exact, chats  map[string]int64
	offered, defs map[string]int64 // by the tools each chat had at the end of the window
	// The database doesn't have those for the time before chat_hours. For a
	// chat last seen there a report goes by the largest set of its life.
	offeredKnown, defsKnown map[string]int64
}

// truthOf works the numbers out from the story itself.
func (s *story) truthOf(from, to int64, person string) truth {
	for from%3600 != 0 { // an hour counts if it starts inside
		from++
	}
	for to%3600 != 0 {
		to++
	}
	out := truth{map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}}
	counted := map[string]bool{}
	chat := func(what, id string) {
		if !counted[what+"\x00"+id] {
			counted[what+"\x00"+id] = true
			out.chats[what]++
		}
	}
	kept := map[string]int64{} // context-mode's bytes by person
	clients, sets, ever, last := map[string]string{}, map[string][]string{}, map[string][]string{}, map[string]int64{}
	for _, e := range s.events {
		session := e.session
		if session == "" {
			session = "none:" + e.client
		}
		id := e.person + "\x00" + session
		if clients[id] == "" {
			clients[id] = e.client
		}
		if e.at < to && len(e.tools) >= len(sets[id]) {
			sets[id] = e.tools
		}
		if e.at < s.played && len(e.tools) >= len(ever[id]) {
			ever[id] = e.tools
		}
		if e.at < from || e.at >= to {
			continue
		}
		chat("person "+e.person, id)
		out.exact["calls of "+e.person] += int64(len(e.calls))
		if person != "" && e.person != person {
			continue
		}
		last[id] = e.at
		chat("all", id)
		chat("agent "+clients[id], id)
		for _, x := range e.calls {
			r := place(x.Name, x.Detail)
			rows := []string{"total", "group " + r.Group, "tool " + r.Group + " " + shortName(r.Key)}
			if table, name := detailKey(x.Name, x.Detail); table != "" {
				rows = append(rows, table+" "+name)
			}
			chat("called a tool", id)
			for _, row := range rows {
				out.exact[row+" calls"]++
				out.exact[row+" bytes"] += int64(x.Bytes)
				if x.Error {
					out.exact[row+" errors"]++
				}
				if row != "total" {
					chat(row, id)
				}
			}
			if x.Denied != "" {
				for _, row := range rows[:3] {
					out.exact[row+" denied"]++
				}
				out.exact["denied "+e.client+" "+r.Group+" "+r.Name+" "+x.Detail+" "+x.Denied]++
			}
			out.exact[fmt.Sprint("hour ", e.at/3600*3600)]++
			out.exact[fmt.Sprint("sent in ", e.at/3600*3600)] += int64(x.Bytes)
		}
	}
	offer := func(tools []string, offered, defs map[string]int64) {
		groups := map[string]bool{}
		for _, x := range definitions(tools) {
			r := place(x.Name, "")
			row := "tool " + r.Group + " " + shortName(r.Key) // both names of a tool have one row
			offered[row]++
			defs[row] = max(defs[row], int64(x.Bytes))
			if !groups[r.Group] {
				groups[r.Group] = true
				offered["group "+r.Group]++
			}
		}
	}
	for id, at := range last {
		offer(sets[id], out.offered, out.defs)
		if at < s.exact {
			sets[id] = ever[id]
		}
		offer(sets[id], out.offeredKnown, out.defsKnown)
	}
	for _, x := range s.rtk {
		if x.at < from || x.at >= to {
			continue
		}
		done := map[bool]string{true: "rewritten", false: "passed"}[x.rewritten]
		out.exact["rtk of "+x.person+" "+done]++
		if person != "" && x.person != person {
			continue
		}
		out.exact["program "+x.program+" "+done]++
		if x.rewritten {
			out.exact["rtk rewritten"]++
			if x.known {
				chat("rtk", x.person+"\x00"+x.session)
			}
		} else {
			out.exact["rtk passed"]++
		}
	}
	for k, n := range s.saved {
		if k.Hour*3600 >= from && k.Hour*3600 < to {
			out.exact["saved by "+k.Person] += n[0]
			if person == "" || person == k.Person {
				out.exact["rtk saved"] += n[0]
				out.exact[fmt.Sprint("saved at ", k.Hour*3600)] += n[0]
			}
		}
	}
	for k, n := range s.ctx {
		if k.Hour*3600 >= from && k.Hour*3600 < to {
			kept[k.Person] += n[1]
			if person == "" || person == k.Person {
				for i, what := range []string{"events", "kept", "returned"} {
					out.exact["ctx "+k.Kind+" "+what] += n[i]
				}
				out.exact["ctx kept"] += n[1]
				out.exact["ctx returned"] += n[2]
				if n[1] > 0 {
					chat("ctx", k.Person+"\x00"+k.Session)
				}
			}
		}
	}
	for id, bytes := range kept {
		out.exact["saved by "+id] += bytes / 4
	}
	return out
}

// numbers takes a report apart the same way. Each chat count is its two ends.
func numbers(r report) (exact map[string]int64, chats, offered map[string][2]int64, defs map[string]int64) {
	exact, chats, offered, defs = map[string]int64{}, map[string][2]int64{}, map[string][2]int64{}, map[string]int64{}
	ends := func(n, most int64) [2]int64 { return [2]int64{n, max(n, most)} }
	put := func(row string, calls, errors, bytes int64) {
		exact[row+" calls"], exact[row+" errors"], exact[row+" bytes"] = calls, errors, bytes
	}
	put("total", r.Totals.Calls, r.Totals.Errors, r.Totals.Bytes)
	exact["total denied"] = r.Totals.Denied
	chats["all"], chats["called a tool"] = ends(r.Totals.Chats, r.Totals.ChatsMax), ends(r.Totals.ToolChats, r.Totals.ToolChatsMax)
	for _, g := range r.Groups {
		put("group "+g.ID, g.Calls, g.Errors, g.Bytes)
		exact["group "+g.ID+" denied"] = g.Denied
		chats["group "+g.ID], offered["group "+g.ID] = ends(g.Chats, g.ChatsMax), ends(g.Offered, g.OfferedMax)
		for _, x := range g.Rows {
			row := "tool " + g.ID + " " + shortName(x.Key)
			put(row, x.Calls, x.Errors, x.Bytes)
			exact[row+" denied"] = x.Denied
			chats[row], offered[row], defs[row] = ends(x.Chats, x.ChatsMax), ends(x.Offered, x.OfferedMax), x.Defs
		}
	}
	for table, rows := range map[string][]detailRow{"shell": r.Shell, "skills": r.Skills, "agents": r.Agents, "commands": r.Commands} {
		for _, x := range rows {
			put(table+" "+x.Name, x.Calls, x.Errors, x.Bytes)
			chats[table+" "+x.Name] = ends(x.Chats, x.ChatsMax)
		}
	}
	for _, p := range r.People {
		exact["calls of "+p.ID] = p.Calls
		chats["person "+p.ID] = ends(p.Chats, p.ChatsMax)
		if p.SavedTokens != nil {
			exact["saved by "+p.ID] = *p.SavedTokens
		}
		rewritten := int64(math.Round(p.RTKShare * float64(p.RTKCommands)))
		exact["rtk of "+p.ID+" rewritten"], exact["rtk of "+p.ID+" passed"] = rewritten, p.RTKCommands-rewritten
	}
	for _, c := range r.Clients {
		chats["agent "+c.Name] = ends(c.Chats, c.ChatsMax)
	}
	for _, x := range r.Denied {
		name := x.Tool[strings.LastIndex(x.Tool, " ")+1:] // a server's tool shows as "github get_issue"
		for reason, n := range map[string]int64{"prompt": x.Prompt, "auto": x.Auto, "rule": x.Rule, "hook": x.Hook} {
			exact["denied "+x.Agent+" "+x.Group+" "+name+" "+x.Detail+" "+reason] = n
		}
	}
	for _, h := range r.Series.Hours {
		for _, n := range h[1:] {
			exact[fmt.Sprint("hour ", h[0])] += n
		}
	}
	for _, h := range r.SentSeries.Hours {
		for _, n := range h[1:] {
			exact[fmt.Sprint("sent in ", h[0])] += n
		}
	}
	exact["rtk rewritten"], exact["rtk passed"], exact["rtk saved"] = r.RTK.Rewritten, r.RTK.Passed, r.RTK.Saved
	for _, x := range r.RTK.Programs {
		exact["program "+x.Name+" rewritten"], exact["program "+x.Name+" passed"] = x.Rewritten, x.Passed
	}
	exact["ctx kept"], exact["ctx returned"] = r.Ctx.Kept, r.Ctx.Returned
	for _, x := range r.Ctx.Kinds {
		exact["ctx "+x.Name+" events"], exact["ctx "+x.Name+" kept"], exact["ctx "+x.Name+" returned"] = x.Events, x.Kept, x.Returned
	}
	chats["rtk"], chats["ctx"] = ends(r.RTK.Chats, r.RTK.ChatsMax), ends(r.Ctx.Chats, 0)
	for _, h := range r.Saved.Hours {
		exact[fmt.Sprint("saved at ", h[0])] = h[1]
	}
	return
}

// check compares a report with the truth. It returns how many chat counts are
// a range, and fails if one that has to be exact is.
func (w truth) check(t *testing.T, what string, r report, exactly bool) (open int) {
	t.Helper()
	exact, chats, offered, defs := numbers(r)
	for k := range w.exact {
		exact[k] += 0
	}
	for k, n := range exact {
		if n != w.exact[k] {
			t.Errorf("%s: %s is %d, and the truth is %d", what, k, n, w.exact[k])
		}
	}
	inside := func(kind string, got map[string][2]int64, want map[string]int64, exactly bool) {
		t.Helper()
		for k := range want {
			got[k] = [2]int64{got[k][0], got[k][1]}
		}
		for k, n := range got {
			if want[k] < n[0] || want[k] > n[1] || (exactly && n[0] != n[1]) {
				t.Errorf("%s: %s %s is %d to %d, and the truth is %d", what, kind, k, n[0], n[1], want[k])
			}
			if n[0] != n[1] {
				open++
			}
		}
	}
	inside("chats", chats, w.chats, exactly)
	sets, sizes := w.offered, w.defs
	if !exactly {
		sets, sizes = w.offeredKnown, w.defsKnown
		for k, n := range offered {
			if n[0] > w.offered[k] {
				t.Errorf("%s: at least %d chats were offered %s, and the truth is %d", what, n[0], k, w.offered[k])
			}
		}
	}
	inside("offered", offered, sets, exactly)
	for k, n := range sizes {
		// A chat that may have been there can have the longer name's definition.
		if longer := !exactly && strings.HasSuffix(k, " github__get_issue") && defs[k] == n+50; defs[k] != n && !longer {
			t.Errorf("%s: the definition of %s has %d bytes, and the truth is %d", what, k, defs[k], n)
		}
	}
	var saved, kept int64
	for _, h := range r.Saved.Hours {
		saved += h[1]
		kept += h[2]
	}
	if saved != r.Saved.RTK || kept != r.Saved.Ctx || r.Saved.Ctx != r.Ctx.Kept/4 {
		t.Errorf("%s: the hours add up to %d and %d tokens, the totals are %d and %d", what, saved, kept, r.Saved.RTK, r.Saved.Ctx)
	}
	return open
}

// around checks what a report says beyond its window: the totals just before it,
// since when there are savings, and whose computer had reported by its end.
func (s *story) around(t *testing.T, what string, r report, from, to int64, person string) {
	t.Helper()
	first := map[string]int64{} // the first hour each person's computer reported on
	note := func(id string, hour int64) {
		if first[id] == 0 || hour*3600 < first[id] {
			first[id] = hour * 3600
		}
	}
	for _, x := range s.rtk {
		note(x.person, x.at/3600)
	}
	for k := range s.saved {
		note(k.Person, k.Hour)
	}
	for k := range s.ctx {
		note(k.Person, k.Hour)
	}
	since := first[person]
	if person == "" {
		since = min(first["p1"], first["p2"])
	}
	if r.SavedSince != since {
		t.Errorf("%s: savings since %d, and the truth is %d", what, r.SavedSince, since)
	}
	for _, p := range r.People {
		if by := first[p.ID] != 0 && first[p.ID] < to; by != (p.SavedTokens != nil) {
			t.Errorf("%s: %s had reported by then: %v, but saved tokens are %v", what, p.ID, by, p.SavedTokens)
		}
	}

	begin := 2*from - to
	want := s.truthOf(begin, from, person).exact
	got := r.Before
	if got == nil {
		got = &before{}
	}
	if covered := begin >= s.events[0].at; covered != (got.CallsBefore != nil) {
		t.Errorf("%s: calls are known for all of the time before: %v, but the report has %+v", what, covered, got.CallsBefore)
	} else if covered && *got.CallsBefore != (CallsBefore{want["total calls"], want["total errors"], want["total denied"], want["total bytes"]}) {
		t.Errorf("%s: before it %+v, and the truth is %v", what, *got.CallsBefore, want)
	}
	if covered := since != 0 && begin >= since; covered != (got.SavedBefore != nil) {
		t.Errorf("%s: savings are known for all of the time before: %v, but the report has %+v", what, covered, got.SavedBefore)
	} else if covered && *got.SavedBefore != (SavedBefore{want["rtk saved"], want["ctx kept"] / 4}) {
		t.Errorf("%s: before it %+v, and the truth is %d and %d", what, *got.SavedBefore, want["rtk saved"], want["ctx kept"]/4)
	}
}

// use makes d the plugin's database for one test.
func (d *db) use(t *testing.T) *db {
	t.Helper()
	st.Lock()
	st.db = d
	st.Unlock()
	t.Cleanup(func() {
		st.Lock()
		st.db = nil
		st.Unlock()
	})
	return d
}

// between is the query for an exact time.
func between(from, to int64, more ...string) url.Values {
	q := url.Values{"from": {fmt.Sprint(from)}, "to": {fmt.Sprint(to)}}
	for i := 0; i+1 < len(more); i += 2 {
		q.Add(more[i], more[i+1])
	}
	return q
}

// somewhere picks a window: a day, a week or a few hours, in a time zone where
// midnight can be at half past. It also returns what to call it in a failure.
func somewhere(r *rand.Rand, start, end int64) (from, to int64, person, name string) {
	const hour, day = 3600, 86400
	length := []int64{day, day, 7 * day, hour, 3 * hour, day / 2}[r.Intn(6)]
	from = start - day + r.Int63n(end-start+day)
	if r.Intn(2) == 0 {
		from -= from%day - 30*60*r.Int63n(3)
	}
	to = min(from+length, end)
	person = []string{"", "", "p1", "p2", "p3"}[r.Intn(5)]
	at := func(t int64) string { return time.Unix(t, 0).UTC().Format("Jan 2 15:04") }
	return from, to, person, fmt.Sprintf("%s to %s, person %q", at(from), at(to), person)
}

// olderVersion does what the plugin before 0.5.0 left in the database while
// play runs: every table but chat_hours. A database it made has no such table.
func olderVersion(t *testing.T, d *db, made bool, play func()) {
	t.Helper()
	run := func(q string) {
		t.Helper()
		if err := d.store.exec(q); err != nil {
			t.Fatal(err)
		}
	}
	run("CREATE TABLE before AS SELECT * FROM chat_hours")
	play()
	run("DELETE FROM chat_hours; INSERT INTO chat_hours SELECT * FROM before; DROP TABLE before")
	run(fmt.Sprintf("INSERT OR REPLACE INTO meta VALUES ('since', '%d')", d.since)) // as every save does
	if made {
		run("DROP TABLE chat_hours; DROP TRIGGER chat_hours_gap; DELETE FROM meta WHERE key = 'chat_hours_since'")
	}
	d.store.close()
}

// Every number of a past window is right, or it is a range and the truth is in
// it. Chats are exact from the hour in which this version began to count them.
// All of it holds at each moment of a save too, and without a database.
func TestPastAgainstTheTruth(t *testing.T) {
	start := storyStart.Unix()
	end := start + 12*86400
	now := time.Unix(end+1800, 0)
	for seed := range int64(9) {
		s := tell(seed, 12)
		path := filepath.Join(t.TempDir(), "usage.db")
		d := reopen(t, path, time.Unix(start, 0))
		var exactFrom int64
		from := start
		hand := func(to int64) { // the next part, by this version
			d = reopen(t, path, time.Unix(from, 0))
			s.play(t, d, from, to)
			from = to
		}
		handOld := func(to int64, made bool) {
			olderVersion(t, d, made, func() {
				s.play(t, d, from, to)
				persist(t, d, time.Unix(to, 0))
			})
			from = to
			exactFrom = to/3600*3600 + 3600
		}
		switch seed % 3 {
		case 0: // this version from the start
			exactFrom = start
		case 1: // an update after six days and a bit
			handOld(start+6*86400+5000, true)
		case 2: // back to the old version for a day and a half
			s.play(t, d, start, start+4*86400)
			persist(t, d, time.Unix(start+4*86400, 0))
			from = start + 4*86400
			d = reopen(t, path, time.Unix(from, 0))
			handOld(start+5*86400+40000, false)
		}
		hand(end)
		d.use(t)
		if d.exact != exactFrom {
			t.Fatalf("story %d: chats are exact since %d, want %d", seed, d.exact, exactFrom)
		}

		s.exact = exactFrom
		r := rand.New(rand.NewSource(seed))
		open, all, exact := 0, 0, 0
		read := func(moment string, database bool) {
			t.Helper()
			for range 15 {
				from, to, person, name := somewhere(r, start, end)
				got := buildReport(between(from, to, "person", person), now)
				exactly := database && from >= exactFrom
				want := s.truthOf(from, to, person)
				name = fmt.Sprintf("story %d, %s, %s", seed, moment, name)
				n := want.check(t, name, got, exactly)
				if database {
					s.around(t, name, got, from, to, person)
				}
				if got.DeadWeight != nil || got.Window.From != from || got.Window.To != to {
					t.Errorf("window %+v, dead weight %+v", got.Window, got.DeadWeight)
				}
				if exactly {
					exact++
				} else {
					open += n
					all += len(want.chats) + len(want.offered)
				}
				if t.Failed() {
					t.FailNow()
				}
			}
		}
		read("before the last save", true)
		b := d.takeBatch(now)
		read("when a save has begun", true)
		if err := writeBatch(d.store, b); err != nil {
			t.Fatal(err)
		}
		read("when the rows are written", true)
		d.finish(b, nil, now)
		read("after the save", true)
		d = reopen(t, path, now).use(t)
		read("after a restart", true)
		// At now nothing comes later, so everything is exact, whoever recorded it.
		for range 10 {
			from, _, person, name := somewhere(r, start, end)
			to := end + 3600
			got := buildReport(between(from, to, "person", person), now)
			name = fmt.Sprintf("story %d, now, %s", seed, name)
			s.truthOf(from, end, person).check(t, name, got, true) // the story goes on after now
			s.around(t, name, got, from, to, person)
			if got.DeadWeight == nil || t.Failed() {
				t.Fatalf("%s: dead weight %+v", name, got.DeadWeight)
			}
		}
		store := d.store
		d.store, s.exact = nil, end // no table at all
		read("in memory only", false)
		d.store = store
		t.Logf("story %d: %d windows are exact, and in the others %d of %d chat counts are ranges", seed, exact, open, all)
	}
}

// How narrow the ranges are. Ann has a chat for each case, and the window is
// the day of the 10th.
func TestPastChatRanges(t *testing.T) {
	day := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC).Unix()
	now := time.Unix(day+5*86400, 0)
	type at struct {
		hour float64
		chat string
		tool string // the call it carried, if any, with the program for Bash
	}
	for _, c := range []struct {
		name                           string
		events                         []at
		chats, chatsMax, bash, bashMax int64
	}{
		{"inside", []at{{2, "a", ""}, {3, "a", "Bash"}, {5, "a", ""}}, 1, 0, 1, 0},
		{"began before, ended inside", []at{{-5, "a", ""}, {-4, "a", "Read"}, {2, "a", "Bash"}, {3, "a", ""}}, 1, 0, 1, 0},
		{"went on and called Bash both days", []at{{20, "a", ""}, {21, "a", "Bash"}, {29, "a", "Bash"}}, 1, 0, 1, 0},
		{"called Bash only after the day", []at{{22, "a", ""}, {39, "a", "Bash"}}, 1, 0, 0, 0},
		{"called Bash twice, both after the day", []at{{22, "a", ""}, {38, "a", "Bash"}, {39, "a", "Bash"}}, 1, 0, 0, 0},
		// Someone called Bash that day, and only this chat can have.
		{"spans the day, busy in it", []at{{-10, "a", ""}, {12, "a", "Bash"}, {49, "a", "Bash"}}, 1, 0, 1, 0},
		{"spans the day, silent in it", []at{{-10, "a", "Bash"}, {49, "a", "Bash"}}, 0, 1, 0, 0},
		{"ended before, and began after", []at{{-10, "a", "Bash"}, {30, "b", "Bash"}}, 0, 0, 0, 0},
		// One call, and either chat can have made it.
		{"two span the day, one call", []at{{-10, "a", "Bash"}, {-10, "b", "Bash"}, {12, "a", "Bash"}, {49, "a", "Bash"}, {49, "b", "Bash"}}, 1, 2, 1, 0},
		{"two span the day, two calls", []at{{-10, "a", "Bash"}, {-10, "b", "Bash"}, {12, "a", "Bash"}, {13, "a", "Bash"}, {49, "a", "Bash"}, {49, "b", "Bash"}}, 1, 2, 1, 2},
		// Chat c made the only call, so a and b made none.
		// All three calls that day were go, which chat a never ran.
		{"another program was called", []at{{-10, "a", "Bash git"}, {-10, "b", "Bash go"}, {-10, "c", "Bash go"}, {12, "b", "Bash go"}, {13, "b", "Bash go"}, {14, "b", "Bash go"},
			{49, "a", "Bash git"}, {49, "b", "Bash go"}, {49, "c", "Bash go"}}, 1, 3, 1, 2},
		{"a sure caller leaves nothing for the others", []at{{-10, "a", "Bash"}, {-10, "b", "Bash"}, {12, "c", "Bash"}, {49, "a", "Bash"}, {49, "b", "Bash"}}, 1, 3, 1, 0},
	} {
		d := reopen(t, filepath.Join(t.TempDir(), "usage.db"), now).use(t)
		for i, e := range c.events {
			tool, program, _ := strings.Cut(e.tool, " ")
			recordAt(t, time.Unix(day+int64(e.hour*3600), 0), "ann", "Claude Code", e.chat, claudeTurn(fmt.Sprint("t", i), tool, `{"command": "`+program+`"}`, 10, "Bash", "Read"))
		}
		persist(t, d, now)
		r := buildReport(between(day, day+86400), now)
		_, bash := findRow(r, "builtin", "Bash")
		if bash == nil {
			bash = &toolRow{}
		}
		if got, want := []int64{r.Totals.Chats, r.Totals.ChatsMax, bash.Chats, bash.ChatsMax}, []int64{c.chats, c.chatsMax, c.bash, c.bashMax}; !slices.Equal(got, want) {
			t.Errorf("%s: chats and chats that called Bash are %v, want %v", c.name, got, want)
		}
	}
}

// Old chats that changed since the last save. An older version recorded their
// first day.
func TestPastChatsThatCameBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	day := time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	now := day.Add(60*24*time.Hour + 30*time.Minute)
	d := reopen(t, path, day)
	turn := func(at time.Time, chat, name string, tools ...string) {
		t.Helper()
		d.record(at, "ann", "Claude Code", scanned{Session: chat, Tools: definitions(tools), Calls: []call{{ID: at.String(), Name: name, Bytes: 5}}})
	}
	olderVersion(t, d, true, func() {
		turn(day.Add(10*time.Hour), "back", "Bash", "Bash")
		turn(day.Add(11*time.Hour-time.Minute), "gone", "Bash", "Bash")
		// rtk rewrote a last command, and the agent never sent its result.
		row := json.RawMessage(fmt.Sprintf(`[%d, "gone", 1, "git status", "r1"]`, day.Add(11*time.Hour+time.Minute).Unix()))
		if err := d.recordReport(day, "ann", localReport{V: 1, D: []json.RawMessage{row}}); err != nil {
			t.Fatal(err)
		}
		persist(t, d, day.Add(12*time.Hour))
	})
	d = reopen(t, path, now).use(t)
	d.exact = now.Unix() - 30*60 - 2*3600
	turn(now.Add(-2*time.Hour), "back", "Read", "Bash", "Read")
	turn(now.Add(-time.Hour), "back", "Read", "Bash", "Read", "Grep")

	// Both were there that day. One came back after 60 days, and its parts from
	// then and now add up.
	r := buildReport(between(day.Unix(), day.Unix()+86400), now)
	if _, bash := findRow(r, "builtin", "Bash"); r.Totals.Chats != 2 || r.Totals.ChatsMax != 0 || bash.Chats != 2 || bash.ChatsMax != 0 {
		t.Errorf("the first day: %+v, %+v", r.Totals, bash)
	}
	r = buildReport(between(day.Unix()+11*3600, day.Unix()+12*3600), now)
	if r.RTK.Rewritten != 1 || r.RTK.Chats != 1 || r.Totals.Chats != 0 {
		t.Errorf("the hour of the last command: %+v, %+v", r.RTK, r.Totals)
	}
	// In its hour the chat had the tools of then.
	r = buildReport(between(now.Unix()-2*3600-1800, now.Unix()-3600-1800), now)
	_, read := findRow(r, "builtin", "Read")
	_, grep := findRow(r, "builtin", "Grep")
	if r.Totals.Chats != 1 || read == nil || read.Offered != 1 || read.Defs != 140 || grep != nil {
		t.Errorf("two hours ago: %+v, Read %+v, Grep %+v", r.Totals, read, grep)
	}
}

// A month at now is in memory and the month before it isn't. A window a bit
// longer than memory comes from the database, and still says all about now.
func TestMonthsAtNow(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	const day = 24 * time.Hour
	for _, exact := range []bool{true, false} { // whether chat_hours covers all of it
		path := filepath.Join(t.TempDir(), "usage.db")
		d := reopen(t, path, now.Add(-70*day))
		for back := 70; back >= 0; back-- {
			if back == 1 { // what comes now isn't saved
				persist(t, d, now.Add(-day))
				d = reopen(t, path, now.Add(-day))
			}
			at := now.Add(-time.Duration(back) * day)
			person := []string{"ann", "ben"}[back%2]
			d.record(at, person, "Claude Code", mustScan(t, claudeTurn(at.String(), "Bash", `{"command": "ls"}`, 7, "Bash", "Edit"), http.Header{"X-Claude-Code-Session-Id": {at.String()}}))
			if err := d.recordReport(at, person, localReport{V: 1, S: []json.RawMessage{json.RawMessage(fmt.Sprintf("[%d, 100, 1]", at.Unix()))}}); err != nil {
				t.Fatal(err)
			}
		}
		if !exact {
			d.exact = now.Unix() + 1800
		}
		testMonthsAtNow(t, d.use(t), now)
	}
}

func testMonthsAtNow(t *testing.T, d *db, now time.Time) {
	t.Helper()
	midnight := now.Unix() / 86400 * 86400
	month := between(midnight-29*86400, midnight+86400)
	r := buildReport(month, now)
	if r.Totals.Calls != 30 || r.Before == nil || r.Before.CallsBefore == nil || r.Before.SavedBefore == nil || *r.Before.CallsBefore != (CallsBefore{Calls: 30, Bytes: 210}) || *r.Before.SavedBefore != (SavedBefore{RTK: 3000}) {
		t.Errorf("a month at now: %+v, before it %+v", r.Totals, r.Before)
	}
	if ann := buildReport(between(midnight-29*86400, midnight+86400, "person", "ann"), now); ann.Totals.Calls != 15 || ann.Before.Calls != 15 || ann.Before.RTK != 1500 {
		t.Errorf("ann's month: %+v, before it %+v", ann.Totals, ann.Before)
	}
	// A late report about a day 40 days ago counts before it is saved.
	hour := now.Add(-40*24*time.Hour).Unix() / 3600 * 3600
	if err := d.recordReport(now, "ann", localReport{V: 1, S: []json.RawMessage{json.RawMessage(fmt.Sprintf("[%d, 5100, 1]", hour))}}); err != nil {
		t.Fatal(err)
	}
	if late := buildReport(month, now); late.Before.RTK != 8000 && late.Before.RTK != 8100 {
		t.Errorf("before a month at now, with a late report: %+v", late.Before.SavedBefore)
	}
	reads, read := 0, readPast
	readPast = func(d *db, w window) error { reads++; return read(d, w) }
	defer func() { readPast = read }()
	long := buildReport(between(now.Unix()-31*86400-4*3600, now.Unix()+3600), now)
	if reads != 1 {
		t.Errorf("31 days should come from the database, and %d reports did", reads)
	}
	if long.Totals.Calls != 32 || long.Totals.Chats != 32 || long.Totals.ChatsMax != 0 || long.Before == nil || long.Before.Calls != 31 {
		t.Errorf("31 days: %+v, before them %+v", long.Totals, long.Before)
	}
	if a, b := string(mustJSON(t, r.DeadWeight)), string(mustJSON(t, long.DeadWeight)); a != b {
		t.Errorf("dead weight is about now, whatever the window:\n%s\n%s", a, b)
	}
	if a, b := r.People[0], long.People[0]; a.LastCall == 0 || a.LastCall != b.LastCall || !a.RTKReport.Equal(b.RTKReport) {
		t.Errorf("the last call and report are about now, whatever the window: %+v, %+v", a, b)
	}

	if a, b := string(mustJSON(t, r.Groups[0].Rows[0].Recent)), string(mustJSON(t, long.Groups[0].Rows[0].Recent)); a != b || long.Totals.ToolChats != 32 {
		t.Errorf("so is the last use of a tool: %s, %s; %+v", a, b, long.Totals)
	}

	// Without the database a report about now has what memory knows.
	path := d.path
	d.path, d.history = path+".gone", nil
	alone := buildReport(month, now)
	if alone.Totals != r.Totals || alone.Before != nil || alone.DeadWeight == nil || alone.DeadWeight.Tools != 1 {
		t.Errorf("without the file: %+v, before %+v, dead weight %+v", alone.Totals, alone.Before, alone.DeadWeight)
	}
	d.path = path
}

// ask sends a report request the way the core does.
func ask(t *testing.T, q url.Values) (code int, body string) {
	t.Helper()
	var resp struct {
		StatusCode int
		Body       []byte
	}
	e := invoke(t, "management.handle", map[string]any{"Method": "GET", "Path": "/v0/management/pullsweight/report", "Query": q})
	if err := json.Unmarshal(e.Result, &resp); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(resp.Body)
}

// The page asks for whole local days. When the clocks change a day has 23, 25 or
// 23.5 hours, and in some zones midnight is at half past or a quarter to. Every
// hour still counts in exactly one day, and the days add up to the month.
func TestWindowsOfLocalDays(t *testing.T) {
	for _, x := range []struct {
		zone string
		day  time.Time // the first of 28 days, with a clock change among them
		odd  int       // how many hours one of them has instead of 24
	}{
		{"America/New_York", time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC), 25},
		{"America/New_York", time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), 23},
		{"Australia/Lord_Howe", time.Date(2026, 9, 20, 0, 0, 0, 0, time.UTC), 23}, // half an hour less, so one hour starts less or not
		{"Asia/Kolkata", time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC), 24},
		{"Asia/Kathmandu", time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC), 24},
	} {
		zone, err := time.LoadLocation(x.zone)
		if err != nil {
			t.Skip(err)
		}
		midnight := func(day int) int64 {
			return time.Date(x.day.Year(), x.day.Month(), x.day.Day()+day, 0, 0, 0, 0, zone).Unix()
		}
		now := time.Unix(midnight(29), 0)
		d := reopen(t, filepath.Join(t.TempDir(), "usage.db"), now).use(t)
		// A call of its own size and some savings in every hour, half an hour in.
		first := midnight(0)/3600 - 24
		for h := first; h < midnight(29)/3600; h++ {
			d.record(time.Unix(h*3600+1800, 0), "ann", "Claude Code", scanned{Session: "s", Calls: []call{{ID: fmt.Sprint(h), Name: "Bash", Bytes: int(h - first)}}})
			if err := d.recordReport(now, "ann", localReport{V: 1, S: []json.RawMessage{json.RawMessage(fmt.Sprintf("[%d, %d, 1]", h*3600, h-first))}}); err != nil {
				t.Fatal(err)
			}
		}
		persist(t, d, now)
		var sum report
		odd := 0
		for day := range 28 {
			r := buildReport(between(midnight(day), midnight(day+1)), now)
			if hours := len(r.Series.Hours); hours != int(r.Totals.Calls) || len(r.Saved.Hours) != hours {
				t.Errorf("%s, day %d: %d calls in %d bars, and %d hours with savings", x.zone, day, r.Totals.Calls, hours, len(r.Saved.Hours))
			} else if hours != 24 {
				odd = hours
			}
			if h := r.Series.Hours[0][0]; h < midnight(day) || h >= midnight(day)+3600 {
				t.Errorf("%s, day %d starts at %d, and its first bar at %d", x.zone, day, midnight(day), h)
			}
			sum.Totals.Calls += r.Totals.Calls
			sum.Totals.Bytes += r.Totals.Bytes
			sum.Saved.RTK += r.Saved.RTK
		}
		all := buildReport(between(midnight(0), midnight(28)), now)
		if sum.Totals.Calls != all.Totals.Calls || sum.Totals.Bytes != all.Totals.Bytes || sum.Saved.RTK != all.Saved.RTK || all.Totals.Bytes != all.Saved.RTK {
			t.Errorf("%s: the days have %d calls, %d bytes and %d tokens, and the month %+v, %d", x.zone, sum.Totals.Calls, sum.Totals.Bytes, sum.Saved.RTK, all.Totals, all.Saved.RTK)
		}
		if odd != 0 && odd != x.odd || odd == 0 && x.odd != 24 && x.zone != "Australia/Lord_Howe" {
			t.Errorf("%s: a day with %d hours, want %d", x.zone, odd, x.odd)
		}
		// A window in which no hour starts has nothing in it.
		if r := buildReport(between(midnight(3)/3600*3600+600, midnight(3)/3600*3600+3000), now); r.Totals != (totals{}) || len(r.Series.Hours)+len(r.Groups)+len(r.People) != 0 {
			t.Errorf("%s: 40 minutes without the start of an hour: %+v", x.zone, r.Totals)
		}
	}
}

// In India a day ends in the middle of a stored hour. That hour counts for the
// day it starts in, and goes on for 30 minutes after midnight. Yesterday is over
// all the same, so its report says nothing about now.
func TestYesterdayRightAfterMidnight(t *testing.T) {
	midnight := time.Date(2026, 12, 20, 18, 30, 0, 0, time.UTC).Unix()
	now := time.Unix(midnight+15*60, 0)
	for _, database := range []bool{true, false} {
		d := reopen(t, filepath.Join(t.TempDir(), "usage.db"), now.Add(-48*time.Hour)).use(t)
		for i, at := range []int64{midnight - 5*3600, midnight - 20*60, midnight + 10*60} { // the last one isn't saved
			if i == 2 {
				persist(t, d, now)
			}
			d.record(time.Unix(at, 0), "ann", "Claude Code", scanned{Session: fmt.Sprint(i), Tools: definitions([]string{"Bash", "Edit"}), Calls: []call{{ID: fmt.Sprint(i), Name: "Bash", Bytes: 5}}})
		}
		if err := d.recordReport(now, "ann", localReport{V: 1, S: []json.RawMessage{json.RawMessage(fmt.Sprintf("[%d, 100, 1]", midnight-5*3600))}}); err != nil {
			t.Fatal(err)
		}
		store := d.store
		if !database {
			d.store = nil
		}
		r := buildReport(between(midnight-86400, midnight), now)
		if r.Totals.Calls != 3 || r.Totals.Chats != 3 || r.Totals.ChatsMax != 0 || r.Totals.ToolChats != 3 || r.Totals.ToolChatsMax != 0 {
			t.Errorf("database %v: yesterday: %+v", database, r.Totals)
		}
		if x := rowOf(r, "builtin", "Edit"); r.DeadWeight != nil || x == nil || x.Recent != nil || x.Offered != 3 || !r.People[0].RTKReport.IsZero() || r.People[0].LastCall != 0 {
			t.Errorf("database %v: yesterday's report is about now: %+v, %+v, %+v", database, r.DeadWeight, x, r.People)
		}
		// Today has none of it yet, and is at now.
		r = buildReport(between(midnight, midnight+86400), now)
		if r.Totals != (totals{}) || r.DeadWeight == nil {
			t.Errorf("database %v: today: %+v, %+v", database, r.Totals, r.DeadWeight)
		}
		d.store = store
	}
}

// soon fails the test if f doesn't finish, instead of hanging with it.
func soon(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s waits for a report about the past", what)
	}
}

// A report about the past that takes forever holds nothing up: not counting,
// not saving, not the page about now, and not the next version of the plugin.
func TestSlowPastReport(t *testing.T) {
	path, turn := quiesceable(t)
	begun, stuck := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(stuck) })
	read := readPast
	readPast = func(d *db, w window) error {
		close(begun)
		<-stuck
		return read(d, w)
	}
	defer func() { readPast = read }()
	defer release() // also when the test fails, or its cleanup would hang
	now := time.Now().Unix()
	answer := make(chan int, 1)
	go func() {
		code, _ := ask(t, between(now-30*86400, now-86400))
		answer <- code
	}()
	<-begun

	soon(t, "counting", func() {
		turn("a_")
		for counted := int64(0); counted == 0; time.Sleep(time.Millisecond) {
			st.Lock()
			counted = st.scanned
			st.Unlock()
		}
	})
	soon(t, "saving", func() { flush(time.Now()) })
	soon(t, "a report about now", func() {
		for _, q := range []url.Values{between(now-86400, now+3600), between(now-29*86400, now+3600), {"range": {"30d"}}} {
			if code, body := ask(t, q); code != 200 || !strings.Contains(body, `"calls":2,`) {
				t.Errorf("now: %d %.200s", code, body)
			}
		}
	})
	soon(t, "the next version", func() { invoke(t, "plugin.quiesce", nil) })
	next := reopen(t, path, time.Now())
	next.record(time.Now(), "alice", "Claude Code", mustScan(t, claudeBody, http.Header{"X-Claude-Code-Session-Id": {"s2"}}))
	persist(t, next, time.Now())
	release()
	if code := <-answer; code != 200 {
		t.Errorf("the slow report got %d", code)
	}
}

// A bug in a report about the past is an error for the one who asked, and the
// next one gets an answer.
func TestPastReportPanics(t *testing.T) {
	quiesceable(t)
	read := readPast
	defer func() { readPast = read }()
	readPast = func(*db, window) error { panic("boom") }
	now := time.Now().Unix()
	q := between(now-3*86400, now-86400)
	body := mustJSON(t, map[string]any{"Method": "GET", "Path": "/v0/management/pullsweight/report", "Query": q})
	if _, err := safeHandle("management.handle", body); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("the panic should be an error: %v", err)
	}
	readPast = read
	soon(t, "the next one", func() {
		if code, body := ask(t, q); code != 200 {
			t.Errorf("the next one: %d %s", code, body)
		}
		flush(time.Now())
	})
}

// Several people page through the past while the worker counts and saves and
// the core loads the plugin again and again. go test -race looks for races here.
func TestPastReportsWhileCounting(t *testing.T) {
	path, _ := quiesceable(t)
	// Forty days of history that no longer change.
	now := time.Now()
	st.Lock()
	for back := 40; back > 0; back-- {
		at := now.Add(-time.Duration(back) * 24 * time.Hour)
		st.db.record(at, "ann", "Claude Code", scanned{Session: fmt.Sprint(back / 3), Tools: definitions([]string{"Bash", "Edit"}), Calls: []call{{ID: fmt.Sprint(back), Name: "Bash", Detail: "git", Bytes: 5}}})
	}
	st.Unlock()
	flush(now)
	windows := []url.Values{between(now.Unix()-39*86400, now.Unix()-10*86400), between(now.Unix()-9*86400, now.Unix()-2*86400), between(now.Unix()-3*86400, now.Unix()-2*86400, "person", "ann")}
	numbersOf := func(q url.Values) string {
		r := buildReport(q, now)
		return string(mustJSON(t, []any{r.Totals, r.Groups, r.People, r.Clients, r.Series, r.Before}))
	}
	var want []string
	for _, q := range windows {
		want = append(want, numbersOf(q))
	}
	st.Lock()
	before := st.scanned
	st.Unlock()

	var all sync.WaitGroup
	var end atomic.Bool
	var answers, stopped atomic.Int64
	loop := func(n int, f func(i int)) {
		for range n {
			all.Go(func() {
				for i := 0; !end.Load(); i++ {
					f(i)
				}
			})
		}
	}
	var id atomic.Int64
	loop(2, func(int) {
		body := strings.ReplaceAll(claudeBody, "toolu_", fmt.Sprintf("n%d_", id.Add(1)))
		_, _ = interceptBefore(mustJSON(t, map[string]any{"Body": []byte(body), "CallerScope": "bob", "Headers": http.Header{"X-Claude-Code-Session-Id": {fmt.Sprint(id.Load() % 7)}}}), time.Now())
		time.Sleep(200 * time.Microsecond)
	})
	loop(4, func(i int) {
		q := windows[i%len(windows)]
		r, err := answerReport(q, now)
		if errors.Is(err, errStopping) {
			stopped.Add(1)
			time.Sleep(time.Millisecond)
			return
		}
		if err != nil {
			t.Errorf("%v: %v", q, err)
			return
		}
		if got := string(mustJSON(t, []any{r.Totals, r.Groups, r.People, r.Clients, r.Series, r.Before})); got != want[i%len(windows)] {
			t.Errorf("%v changed:\n%s\nwas:\n%s", q, got, want[i%len(windows)])
			end.Store(true)
		}
		answers.Add(1)
	})
	loop(1, func(i int) {
		at := now.Unix()
		q := []url.Values{between(at-86400, at+3600), between(at-29*86400, at+3600), between(at-31*86400, at+3600), {"range": {"7d"}}}[i%4]
		if code, body := ask(t, q); code != 200 && code != 503 {
			t.Errorf("now: %d %.200s", code, body)
		}
	})
	loop(1, func(int) { flush(time.Now()); time.Sleep(time.Millisecond) })
	loop(1, func(int) {
		time.Sleep(20 * time.Millisecond)
		config := map[string]any{"schema_version": 16, "config_yaml": []byte("data_file: " + path)}
		for _, x := range []struct {
			method string
			body   any
		}{{"plugin.quiesce", nil}, {"plugin.register", config}} {
			if e := invoke(t, x.method, x.body); !e.OK {
				t.Errorf("%s: %+v", x.method, e.Error)
			}
		}
	})
	time.Sleep(1500 * time.Millisecond)
	end.Store(true)
	all.Wait()

	stopWorker()
	st.Lock()
	defer st.Unlock()
	if st.failed != 0 || st.lastErr != "" || st.saveErr != "" {
		t.Errorf("%d failed, last error %q, save error %q", st.failed, st.lastErr, st.saveErr)
	}
	if calls, want := count(t, st.db, "SELECT sum(calls) FROM tool_calls WHERE person = 'bob'"), 2*(st.scanned-before); calls != want || want == 0 {
		t.Errorf("the database has %d calls, and the worker counted %d", calls, want)
	}
	if answers.Load() == 0 {
		t.Error("nobody got an answer")
	}
	t.Logf("%d answers about the past, %d while the plugin was stopped, %d requests counted", answers.Load(), stopped.Load(), st.scanned-before)
}

func TestReportErrors(t *testing.T) {
	path := register(t, "")
	now := time.Now().Unix()
	for _, x := range []struct {
		from, to string
		code     int
		says     string
	}{
		{"", "", 400, "Unix seconds"},
		{"abc", fmt.Sprint(now), 400, "Unix seconds"},
		{fmt.Sprint(now - 3600), "1.5e9", 400, "Unix seconds"},
		{"-5", "3600", 400, "Unix seconds"},
		{"99999999999999999999", fmt.Sprint(now), 400, "Unix seconds"},
		{fmt.Sprint(now), fmt.Sprint(now), 400, "later than from"},
		{fmt.Sprint(now - 60), fmt.Sprint(now - 120), 400, "later than from"},
		{fmt.Sprint(now + 60), fmt.Sprint(now + 7200), 400, "in the future"},
		{fmt.Sprint(now - 32*86400), fmt.Sprint(now + 1), 400, "32 days"},
		{"0", "9223372036854775807", 400, "32 days"},
		{fmt.Sprint(now - 32*86400), fmt.Sprint(now), 200, `"window":`},
		{"0", "3600", 200, `"window":{"from":0,"to":3600}`},
	} {
		code, body := ask(t, url.Values{"from": {x.from}, "to": {x.to}})
		if code != x.code || !strings.Contains(body, x.says) || (code != 200 && !strings.HasPrefix(body, `{"error":"`)) {
			t.Errorf("from %q to %q: %d %.200s", x.from, x.to, code, body)
		}
	}
	for _, q := range []url.Values{{"from": {fmt.Sprint(now - 3600)}}, {"to": {fmt.Sprint(now)}}} {
		if code, body := ask(t, q); code != 400 || !strings.Contains(body, "both") {
			t.Errorf("%v: %d %s", q, code, body)
		}
	}

	st.Lock()
	d := st.db
	st.Unlock()
	if d.store == nil {
		return
	}
	// A database that can't be read is an error and never an empty report. A
	// report about now doesn't need it.
	d.path += ".gone"
	past, live := between(now-3*86400, now-2*86400), between(now-86400, now+3600)
	if code, body := ask(t, past); code != 503 || !strings.Contains(body, "couldn't read its database") {
		t.Errorf("without the file: %d %s", code, body)
	}
	if code, body := ask(t, live); code != 200 {
		t.Errorf("now, without the file: %d %.200s", code, body)
	}
	d.path = path
	if code, _ := ask(t, past); code != 200 {
		t.Errorf("with the file again: %d", code)
	}
	// Without SQLite there are 30 days, in memory.
	store := d.store
	d.store = nil
	if code, body := ask(t, between(now-40*86400, now-39*86400)); code != 503 || !strings.Contains(body, "last 30 days") {
		t.Errorf("without SQLite: %d %s", code, body)
	}
	if code, _ := ask(t, past); code != 200 {
		t.Errorf("three days ago without SQLite: %d", code)
	}
	d.store = store

	invoke(t, "plugin.quiesce", nil)
	for _, q := range []url.Values{past, live, {"range": {"7d"}}} {
		if code, body := ask(t, q); code != 503 || !strings.Contains(body, "another version") {
			t.Errorf("while the plugin stops: %d %s", code, body)
		}
	}
}
