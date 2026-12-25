package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// buildReport asks for a report, as the page does.
func buildReport(q url.Values, now time.Time) report {
	r, err := answerReport(q, now)
	if err != nil {
		panic(err)
	}
	return r
}

// recordAt adds one request to the plugin's database, as an agent sent it.
func recordAt(t *testing.T, at time.Time, person, client, session, body string) {
	t.Helper()
	s := mustScan(t, body, http.Header{"X-Claude-Code-Session-Id": {session}})
	st.Lock()
	defer st.Unlock()
	st.db.record(at, person, client, s)
}

// claudeTurn is a request that offers tools and, when name isn't empty,
// returns a result of size bytes for a call to it.
func claudeTurn(id, name, input string, size int, tools ...string) string {
	defs := make([]string, len(tools))
	for i, n := range tools {
		defs[i] = toolDef(n)
	}
	messages := `{"role": "user", "content": "hello"}`
	if name != "" {
		messages = `{"role": "assistant", "content": [{"type": "tool_use", "id": "` + id + `", "name": "` + name + `", "input": ` + input + `}]},
		  {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "` + id + `", "content": "` + strings.Repeat("x", size) + `"}]}`
	}
	return `{"tools": [` + strings.Join(defs, ", ") + `], "messages": [` + messages + `]}`
}

// toolDef is a definition whose size differs per name, so a test can tell
// which ones a total holds.
func toolDef(name string) string {
	return `{"name": "` + name + `", "description": "` + strings.Repeat("d", 10*len(name)) + `"}`
}

func defSize(names ...string) (n int64) {
	for _, name := range names {
		n += int64(len(toolDef(name)))
	}
	return n
}

func findRow(r report, group, key string) (*groupRow, *toolRow) {
	for _, g := range r.Groups {
		if g.ID != group {
			continue
		}
		for _, x := range g.Rows {
			if x.Key == key {
				return g, x
			}
		}
		return g, nil
	}
	return nil, nil
}

// deadSums are the tools, bytes per request, first and resent bytes.
func deadSums(r report) [4]int64 {
	return [4]int64{r.DeadWeight.Tools, r.DeadWeight.Request, r.DeadWeight.First, r.DeadWeight.Resent}
}

// recent writes a row's 30-day fields the way the page gets them.
func recent(r *Recent) string {
	switch {
	case r == nil:
		return "none"
	case !r.Idle && r.LastUsed == 0:
		return "unsure"
	case !r.Idle:
		return fmt.Sprintf("used %d", r.LastUsed)
	}
	return fmt.Sprintf("idle %d+%d, last %d", *r.First, *r.Resent, r.LastUsed)
}

func TestSavedTokens(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	alice, bob, carol := callerScopeFor("fairshare:alice"), callerScopeFor("fairshare:bob"), callerScopeFor("fairshare:carol")
	for _, p := range []string{alice, bob, carol} {
		recordAt(t, now, p, "Claude Code", "s-"+p, claudeTurn("", "", "", 0, "Bash"))
	}
	send := func(person string, s, c [][]any) {
		t.Helper()
		var r localReport
		if err := json.Unmarshal(mustJSON(t, map[string]any{"v": 1, "s": s, "c": c}), &r); err != nil {
			t.Fatal(err)
		}
		st.Lock()
		defer st.Unlock()
		if err := st.db.recordReport(now, person, r); err != nil {
			t.Fatal(err)
		}
	}
	at := func(back time.Duration) int64 { return now.Add(-back).Unix() / 3600 * 3600 }
	day := 24 * time.Hour
	send(alice, [][]any{{at(0), 100, 1}, {at(5 * time.Hour), 40, 1}, {at(3 * day), 1000, 5}, {at(-time.Hour), 7, 1}},
		[][]any{{at(0), "s", "Bash", 1, 4001, 10}, {at(0), "s", "Read", 1, 2, 10}, {at(2 * time.Hour), "s", "Read", 1, 3, 0}, {at(20 * day), "s", "Read", 1, 80000, 0}})
	send(bob, nil, nil) // the reporter runs and saved nothing

	check := func(q url.Values, n int, step, rtk, ctx int64) report {
		t.Helper()
		r := buildReport(q, now)
		var sumRTK, sumCtx int64
		for i, b := range r.Saved.Bars {
			if b.Start != r.From.Unix()+int64(i)*step {
				t.Errorf("%v: bar %d starts at %d", q, i, b.Start)
			}
			sumRTK += b.RTK
			sumCtx += b.Ctx
		}
		if len(r.Saved.Bars) != n || r.Saved.RTK != rtk || r.Saved.Ctx != ctx || sumRTK != rtk || sumCtx != ctx || r.RTK.Saved != rtk || r.Ctx.Kept/4 != ctx {
			t.Errorf("%v: %d bars add up to %d and %d: %+v", q, len(r.Saved.Bars), sumRTK, sumCtx, r.Saved)
		}
		return r
	}
	// The 7 tokens are from a clock an hour ahead and count in the last bar.
	r := check(url.Values{}, 24, 3600, 147, 4006/4)
	if last := r.Saved.Bars[23]; last.Start != now.Unix()/3600*3600 || last.RTK != 107 {
		t.Errorf("last hour: %+v", last)
	}
	people := map[string]string{}
	for _, p := range r.People {
		people[p.ID] = "missing"
		if p.SavedTokens != nil {
			people[p.ID] = fmt.Sprint(*p.SavedTokens)
		}
	}
	if people[alice] != fmt.Sprint(147+4006/4) || people[bob] != "0" || people[carol] != "missing" {
		t.Errorf("alice %s, bob %s, carol %s", people[alice], people[bob], people[carol])
	}
	if raw := string(mustJSON(t, r.People)); strings.Count(raw, `"saved_tokens":`) != 2 {
		t.Errorf("only people with a report have saved_tokens: %s", raw)
	}

	// Days begin at the viewer's midnight. 12:30 UTC is 18:00 in India.
	week := check(url.Values{"range": {"7d"}, "tz": {"330"}}, 7, 86400, 1147, 4006/4)
	if b := week.Saved.Bars[3]; b.Start != time.Date(2026, 12, 16, 18, 30, 0, 0, time.UTC).Unix() || b.RTK != 1000 {
		t.Errorf("three days ago in India: %+v", b)
	}
	check(url.Values{"range": {"30d"}, "tz": {"-300"}}, 30, 86400, 1147, 84006/4)
	check(url.Values{"range": {"30d"}, "person": {bob}}, 30, 86400, 0, 0)

	q := url.Values{"range": {"30d"}, "person": {alice}}
	before := mustJSON(t, check(q, 30, 86400, 1147, 84006/4))
	restart(t, path, now)
	if after := mustJSON(t, buildReport(q, now)); string(before) != string(after) {
		t.Errorf("after a restart:\n%s\nbefore:\n%s", after, before)
	}
}

// restart saves the database and reads it back, as a new core would.
func restart(t *testing.T, path string, now time.Time) {
	t.Helper()
	st.Lock()
	defer st.Unlock()
	old := st.db
	persist(t, old, now)
	st.db = reopen(t, path, now)
	t.Cleanup(func() {
		st.Lock()
		defer st.Unlock()
		if st.db != nil {
			st.db = old
		}
	})
}

func TestSentSeries(t *testing.T) {
	register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	n := 0
	call := func(back time.Duration, person, name, input string, size int) {
		t.Helper()
		n++
		recordAt(t, now.Add(-back), person, "Claude Code", "s"+person, claudeTurn(fmt.Sprint("t", n), name, input, size, name))
	}
	// Bash has the most calls and Read the most bytes.
	for i := 0; i < 3; i++ {
		call(0, "p", "Bash", `{"command": "ls"}`, 100)
	}
	call(0, "p", "Read", `{}`, 5000)
	call(2*time.Hour, "p", "Read", `{}`, 1000)
	call(2*time.Hour, "p", "mcp__github__get_issue", `{}`, 700)
	call(2*time.Hour, "p", "mcp__github__list_prs", `{}`, 800)
	call(0, "p", "Skill", `{"skill": "context-mode:stats"}`, 250)
	call(0, "p", "Grep", `{}`, 90)
	call(0, "p", "Glob", `{}`, 80)
	call(0, "p", "Edit", `{}`, 70)
	call(0, "p", "Write", `{}`, 0)
	call(0, "q", "WebFetch", `{}`, 9000)
	call(50*time.Hour, "p", "Edit", `{}`, 60000)

	sums := func(s series) (out []int64) {
		out = make([]int64, len(s.Groups)+1)
		for _, h := range s.Hours {
			for i, v := range h[1:] {
				out[i] += v
			}
		}
		return out
	}
	r := buildReport(url.Values{"person": {"p"}}, now)
	if got := strings.Join(r.SentSeries.Groups, " "); got != "Read mcp:github Bash plugin:context-mode Grep Glob" {
		t.Errorf("the six largest by bytes: %s", got)
	}
	if got := fmt.Sprint(sums(r.SentSeries)); got != "[6000 1500 300 250 90 80 70]" || r.Totals.Bytes != 8290 {
		t.Errorf("bytes per group and the rest: %s, total %d", got, r.Totals.Bytes)
	}
	if h := r.SentSeries.Hours; len(h) != 2 || h[0][0] != now.Add(-2*time.Hour).Unix()/3600*3600 || h[0][1] != 1000 {
		t.Errorf("hours: %v", h)
	}
	if got := strings.Join(r.Series.Groups, " "); got != "builtin mcp:github plugin:context-mode" {
		t.Errorf("series still has the built-in tools as one group: %s", got)
	}
	if all := buildReport(url.Values{"range": {"7d"}}, now); all.SentSeries.Groups[0] != "Edit" || all.SentSeries.Groups[1] != "WebFetch" {
		t.Errorf("7 days, everyone: %v", all.SentSeries.Groups)
	}
}

func TestDeadWeight(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	day := 24 * time.Hour
	const issue, prs, gone, linear, old = "mcp__github__get_issue", "mcp__github__list_prs", "mcp__github__gone", "mcp__linear__find", "mcp__old__run"
	tools := []string{"Bash", "NotebookEdit", "Skill", "web_search", issue, prs}
	rec := func(back time.Duration, person, session, id, name, input string, tools ...string) {
		t.Helper()
		recordAt(t, now.Add(-back), person, "Claude Code", session, claudeTurn(id, name, input, 5, tools...))
	}
	// Alice called get_issue two days ago, and her chat goes on today. Her only
	// skill belongs to a plugin.
	rec(2*day, "alice", "a", "1", issue, `{}`, tools...)
	rec(time.Hour, "alice", "a", "2", "Bash", `{"command": "ls"}`, tools...)
	rec(time.Hour, "alice", "a", "3", "Skill", `{"skill": "superpowers:plan"}`, tools...)
	// Bob was offered linear ten days ago, in a chat of two requests, and
	// github, with a tool it no longer has, without using it.
	rec(10*day, "bob", "b", "4", "Bash", `{"command": "ls"}`, append([]string{linear, gone}, tools...)...)
	rec(10*day, "bob", "b", "", "", "", append([]string{linear, gone}, tools...)...)
	// Nobody was offered this one in the last 30 days.
	rec(40*day, "bob", "c", "", "", "", old)

	twoDays := now.Add(-2 * day).Unix()
	costs := func(chats, later int64, names ...string) string {
		return fmt.Sprintf("idle %d+%d, last 0", chats*defSize(names...), later*defSize(names...))
	}
	type want struct{ group, key, recent string }
	check := func(what string, r report, dead [4]int64, wants ...want) {
		t.Helper()
		if got := deadSums(r); got != dead {
			t.Errorf("%s: dead weight %+v, want %+v", what, got, dead)
		}
		for _, w := range wants {
			g, x := findRow(r, w.group, w.key)
			got := "no row"
			if w.key == "" && g != nil {
				got = recent(g.Recent)
			} else if x != nil {
				got = recent(x.Recent)
			}
			if got != w.recent {
				t.Errorf("%s: %s %s is %q, want %q", what, w.group, w.key, got, w.recent)
			}
		}
	}

	// Alice's chat had three requests and Bob's two, so every definition both
	// had went out in two first requests and three later ones.
	everyone := [4]int64{4, defSize("NotebookEdit", prs, linear, gone), 2*defSize("NotebookEdit", prs) + defSize(linear, gone), 3*defSize("NotebookEdit", prs) + defSize(linear, gone)}
	wants := []want{
		{"mcp:github", "", fmt.Sprint("used ", twoDays)},
		{"mcp:github", issue, fmt.Sprint("used ", twoDays)},
		{"mcp:github", prs, costs(2, 3, prs)},
		{"mcp:github", gone, costs(1, 1, gone)},
		{"mcp:linear", "", costs(1, 1, linear)},
		{"mcp:linear", linear, costs(1, 1, linear)},
		{"mcp:old", "", "no row"},
		{"builtin", "NotebookEdit", costs(2, 3, "NotebookEdit")},
		{"builtin", "Skill", fmt.Sprint("used ", now.Add(-time.Hour).Unix())}, // through the plugin's skill
		{"builtin", "web_search", "unsure"},                                   // the provider runs it, so nobody can tell
		{"builtin", "", "none"},
	}
	for _, rng := range []string{"24h", "7d", "30d"} {
		check(rng, buildReport(url.Values{"range": {rng}}, now), everyone, wants...)
	}

	r := buildReport(nil, now)
	// Today's requests carried neither linear nor github's old tool. Their rows
	// are new, and github's own numbers are still the range's.
	if g, x := findRow(r, "mcp:linear", linear); g == nil || g.Offered != 0 || g.Calls != 0 || g.Defs != defSize(linear) || x.Defs != defSize(linear) {
		t.Errorf("linear: %+v %+v", g, x)
	}
	if g, x := findRow(r, "mcp:github", gone); g.Defs != defSize(issue, prs) || g.Offered != 1 || g.Calls != 0 || x == nil || x.Defs != defSize(gone) || x.Offered != 0 {
		t.Errorf("github: %+v %+v", g, x)
	}
	raw := string(mustJSON(t, r))
	for _, w := range []string{`"last_used":0,"idle":true,"idle_first_bytes":`, `"last_used":` + fmt.Sprint(twoDays) + `,"idle":false}`, `"dead_weight":{"tools":4,"bytes_per_request":`} {
		if !strings.Contains(raw, w) {
			t.Errorf("the JSON has no %s", w)
		}
	}

	// Bob never used github, and Alice was never offered linear.
	check("bob", buildReport(url.Values{"person": {"bob"}}, now),
		[4]int64{6, defSize("NotebookEdit", "Skill", issue, prs, gone, linear), defSize("NotebookEdit", "Skill", issue, prs, gone, linear), defSize("NotebookEdit", "Skill", issue, prs, gone, linear)},
		want{"mcp:github", "", costs(1, 1, issue, prs, gone)}, want{"mcp:github", issue, costs(1, 1, issue)}, want{"mcp:linear", "", costs(1, 1, linear)})
	check("alice", buildReport(url.Values{"person": {"alice"}}, now),
		[4]int64{2, defSize("NotebookEdit", prs), defSize("NotebookEdit", prs), 2 * defSize("NotebookEdit", prs)},
		want{"mcp:github", "", fmt.Sprint("used ", twoDays)}, want{"mcp:github", prs, costs(1, 2, prs)}, want{"mcp:linear", "", "no row"})

	restart(t, path, now)
	if after := string(mustJSON(t, buildReport(nil, now))); after != raw {
		t.Errorf("after a restart:\n%s\nbefore:\n%s", after, raw)
	}
}

// lastDay is the query for the 24 hours up to now.
func lastDay(now time.Time, more ...string) url.Values {
	end := now.Unix()/3600*3600 + 3600
	return between(end-86400, end, more...)
}

// The list names each unused tool, with what a page needs to decide about it.
func TestDeadWeightList(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	day := 24 * time.Hour
	restart(t, path, now.Add(-50*day))
	const issue, find, search, page, track, sentry = "mcp__github__get_issue", "mcp__linear__find", "mcp__notion__search", "mcp__notion__create-page", "mcp__tracker__search", "mcp__sentry__list"
	n := 0
	rec := func(back time.Duration, person, session, name string, tools ...string) {
		t.Helper()
		n++
		recordAt(t, now.Add(-back), person, "Claude Code", session, claudeTurn(fmt.Sprint("t", n), name, `{}`, 5, tools...))
	}
	// Linear was last used 50 days ago, and is still offered.
	rec(50*day, "alice", "old", find, "Bash", find)
	restart(t, path, now)
	for range 3 {
		rec(20*day, "alice", "a", "Bash", "Bash", issue, find, search, page)
	}
	rec(10*day, "bob", "b", issue, "Bash", issue, search)
	// Someone added a server an hour ago.
	rec(time.Hour, "bob", "c", "Bash", "Bash", track)

	check := func(what string) string {
		t.Helper()
		r := buildReport(lastDay(now), now)
		at := func(back time.Duration) int64 { return now.Add(-back).Unix() }
		want := []deadTool{
			{"mcp:notion", "notion", search, "search", defSize(search), 2 * defSize(search), 2 * defSize(search), 2, 0, at(20 * day), ""},
			{"mcp:notion", "notion", page, "create-page", defSize(page), defSize(page), 2 * defSize(page), 1, 0, at(20 * day), ""},
			{"mcp:linear", "linear", find, "find", defSize(find), defSize(find), 2 * defSize(find), 1, at(50*day) / 3600 * 3600, at(50 * day), ""},
		}
		if got := r.DeadWeight.List; fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: list %+v\nwant %+v", what, got, want)
		}
		sent := 3*defSize(find, page) + 4*defSize(search)
		if d := r.DeadWeight; d.Tools != 3 || d.First+d.Resent != sent || d.Request != (sent+2)/5 || d.From != at(30*day) {
			t.Errorf("%s: %d bytes in 5 requests: %+v", what, sent, d)
		}
		// The new server isn't dead weight yet, and its rows say so.
		g, x := findRow(r, "mcp:tracker", track)
		if g == nil || !g.Idle || !g.New || !x.Idle || !x.New || x.Recent.Offered != at(time.Hour) || g.Recent.Offered != at(time.Hour) {
			t.Errorf("%s: tracker: %+v %+v", what, g, x)
		}
		// A used tool has a cost too, and so does its server.
		if x := rowOf(buildReport(between(at(29*day), at(-day)), now), "mcp:github", issue); x == nil || x.Idle || x.New || x.LastUsed != at(10*day) ||
			x.DefFirst != 2*defSize(issue) || x.DefResent != 2*defSize(issue) || x.Recent.Offered != at(20*day) {
			t.Errorf("%s: github: %+v", what, x)
		}
		if g, _ := findRow(r, "mcp:notion", ""); g == nil || g.New || g.DefFirst != defSize(page)+2*defSize(search) || g.DefResent != 2*defSize(page, search) || g.LastUsed != 0 {
			t.Errorf("%s: notion: %+v", what, g)
		}
		if g, _ := findRow(r, "mcp:linear", ""); g == nil || !g.Idle || g.LastUsed != at(50*day)/3600*3600 {
			t.Errorf("%s: linear: %+v", what, g)
		}
		return string(mustJSON(t, r))
	}
	before := check("first")
	restart(t, path, now)
	if after := check("after a restart"); after != before {
		t.Errorf("after a restart:\n%s\nbefore:\n%s", after, before)
	}
	// Bob never had linear or notion's other tool.
	if d := buildReport(lastDay(now, "person", "bob"), now).DeadWeight; len(d.List) != 1 || d.List[0].Key != search || d.List[0].Chats != 1 || d.Request != (defSize(search)+1)/2 {
		t.Errorf("bob: %+v", d)
	}
	// Sentry's last call is 30 days ago tomorrow. The history was read before
	// that, and has it all the same.
	rec(29*day+12*time.Hour, "cat", "d", sentry, "Bash", sentry)
	rec(2*day, "cat", "e", "Bash", "Bash", sentry)
	restart(t, path, now)
	if d := buildReport(lastDay(now), now).DeadWeight; len(d.List) != 3 {
		t.Errorf("sentry was used in the last 30 days: %+v", d)
	}
	later := now.Add(23 * time.Hour)
	flush(later)
	if d := buildReport(lastDay(later), later).DeadWeight; len(d.List) != 4 || !slices.ContainsFunc(d.List, func(x deadTool) bool {
		return x.Key == sentry && x.LastUsed == now.Add(-29*day-12*time.Hour).Unix()/3600*3600
	}) {
		t.Errorf("23 hours later sentry is dead weight, last used 30 days ago: %+v", d)
	}
}

func rowOf(r report, group, key string) *toolRow {
	_, x := findRow(r, group, key)
	return x
}

// A server that someone adds and uses on in a chat of weeks is as new as in a
// new chat.
func TestToolAddedToAnOldChat(t *testing.T) {
	path := register(t, "")
	start := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	const track = "mcp__tracker__search"
	at := start
	turn := func(tools ...string) {
		t.Helper()
		recordAt(t, at, "ann", "Claude Code", "s", claudeTurn(at.String(), "Bash", `{"command": "ls"}`, 5, tools...))
	}
	turn() // the first request has no tools
	at = at.Add(time.Minute)
	for range 20 {
		turn("Bash", "Edit")
		at = at.Add(24 * time.Hour)
	}
	st.Lock()
	if c := st.db.chats[chatKey("ann", "s")]; c.Added != nil {
		t.Errorf("tools from the first hour are as old as the chat: %v", c.Added)
	}
	st.Unlock()
	at = at.Truncate(time.Hour)
	added := at.Unix()
	turn("Bash", "Edit", track)
	turn("Bash") // a subagent
	// Edit makes way for another tool for an hour, and isn't new after that.
	turn("Bash", "Grep", track)
	at = at.Add(time.Hour)
	turn("Bash", "Edit", track)
	for _, again := range []bool{false, true} {
		if again {
			restart(t, path, at)
		}
		r := buildReport(lastDay(at), at)
		if x := rowOf(r, "mcp:tracker", track); x == nil || !x.New || x.Recent.Offered != added {
			t.Errorf("restarted %v: tracker was offered first at %d: %+v", again, added, x)
		}
		if x := rowOf(r, "builtin", "Edit"); x == nil || x.New || x.Recent.Offered != start.Unix() {
			t.Errorf("restarted %v: Edit is as old as the chat: %+v", again, x)
		}
		if d := r.DeadWeight; d.Tools != 1 || d.List[0].Key != "Edit" {
			t.Errorf("restarted %v: only Edit is dead weight: %+v", again, d)
		}
		r = buildReport(url.Values{}, at)
		if x := rowOf(r, "builtin", "Edit"); x == nil || x.Recent.Offered != 0 {
			t.Errorf("a range says nothing about it: %+v", x)
		}
	}
	at = at.Add(8 * 24 * time.Hour)
	turn("Bash", "Edit", track)
	if d := buildReport(lastDay(at), at).DeadWeight; d.Tools != 2 {
		t.Errorf("after 8 days without a call the new tool is dead weight too: %+v", d)
	}
}

// What a report about now says about people: whose reporter stopped, who left,
// and who saved tokens without a request.
func TestPeopleNow(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	id := func(name string) string { return callerScopeFor("fairshare:" + name) }
	call := func(name string, back time.Duration) {
		t.Helper()
		recordAt(t, now.Add(-back), id(name), "Claude Code", name+back.String(), claudeTurn(name+back.String(), "Bash", `{"command": "ls"}`, 5, "Bash"))
	}
	report := func(name string, back time.Duration, rows map[string]any) {
		t.Helper()
		var r localReport
		if err := json.Unmarshal(mustJSON(t, rows), &r); err != nil {
			t.Fatal(err)
		}
		st.Lock()
		defer st.Unlock()
		if err := st.db.recordReport(now.Add(-back), id(name), r); err != nil {
			t.Fatal(err)
		}
	}
	hour := func(back time.Duration) int64 { return now.Add(-back).Unix() / 3600 * 3600 }
	day := 24 * time.Hour
	for _, name := range []string{"ann", "ben", "cat"} {
		call(name, 2*time.Hour)
	}
	report("ann", 0, map[string]any{"v": 1, "s": [][]any{{hour(3 * time.Hour), 900, 2}}, "d": [][]any{{hour(3 * time.Hour), "x", 1, "git status", "r1"}, {hour(3 * time.Hour), "x", 0, "make", "r2"}}})
	report("ben", 40*day, map[string]any{"v": 1, "s": [][]any{{hour(41 * day), 700, 2}}}) // it stopped 40 days ago
	report("dan", 0, map[string]any{"v": 1, "s": [][]any{{hour(5 * time.Hour), 50, 1}}})  // no request through the proxy

	r := buildReport(lastDay(now, "name", "ann", "name", "ben", "former", "cat", "former", "ann"), now)
	got := map[string]personRow{}
	for _, p := range r.People {
		got[p.ID] = p
	}
	ann, ben, cat, dan := got[id("ann")], got[id("ben")], got[id("cat")], got[id("dan")]
	if ann.Name != "ann" || !ann.Known || ann.Former || ann.RTKReport.Unix() != now.Unix() || ann.LastCall != hour(2*time.Hour) || ann.RTKShare != 0.5 || ann.RTKCommands != 2 || *ann.SavedTokens != 900 {
		t.Errorf("ann: %+v", ann)
	}
	if ben.RTKReport.Unix() != now.Add(-40*day).Unix() || ben.LastCall != hour(2*time.Hour) || ben.SavedTokens == nil || *ben.SavedTokens != 0 || ben.RTKCommands != 0 {
		t.Errorf("ben's reporter stopped 40 days ago: %+v", ben)
	}
	if cat.Name != "cat" || !cat.Known || !cat.Former || cat.SavedTokens != nil || !cat.RTKReport.IsZero() {
		t.Errorf("cat left: %+v", cat)
	}
	if dan.Calls != 0 || dan.Chats != 0 || dan.SavedTokens == nil || *dan.SavedTokens != 50 || dan.LastCall != 0 {
		t.Errorf("dan saved tokens without a request: %+v", dan)
	}
	if r.SavedSince != hour(41*day) || buildReport(lastDay(now, "person", id("ann")), now).SavedSince != hour(3*time.Hour) {
		t.Errorf("savings since %d", r.SavedSince)
	}
	// A page older than 0.5.0 gets none of this.
	raw := string(mustJSON(t, buildReport(nil, now)))
	for _, field := range []string{"window", "saved_since", "chats_exact_since", "before", "hours\":[[1797750000,900", "list", "last_call", "rtk_commands", "started_at", "first_offered", "def_first_bytes"} {
		if strings.Contains(raw, field) {
			t.Errorf("the answer to a range has %s: %s", field, raw)
		}
	}
	// A range has always forgotten a reporter after 30 days. The new answer
	// doesn't, also after a restart.
	restart(t, path, now)
	for _, p := range buildReport(nil, now).People {
		if p.ID == id("ben") && (!p.RTKReport.IsZero() || p.SavedTokens != nil) {
			t.Errorf("a range has ben's report from 40 days ago: %+v", p)
		}
	}
	if !slices.ContainsFunc(buildReport(lastDay(now), now).People, func(p personRow) bool {
		return p.ID == id("ben") && p.RTKReport.Equal(ben.RTKReport)
	}) {
		t.Error("ben's last report is gone after a restart")
	}
	// That day in November, ben's computer had reported, and ann's and dan's hadn't.
	past := buildReport(between(hour(41*day), hour(41*day)+86400), now)
	if len(past.People) != 1 || past.People[0].ID != id("ben") || *past.People[0].SavedTokens != 700 || !past.People[0].RTKReport.IsZero() || past.People[0].LastCall != 0 {
		t.Errorf("in November: %+v", past.People)
	}
}

// Read and read are two tools of two agents, and the rows say whose.
func TestAgentsOfLikeNames(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	yesterday := now.Add(-24 * time.Hour)
	for i, x := range []struct{ client, tool string }{{"Claude Code", "Read"}, {"OpenCode", "read"}, {"my-agent", "read"}, {"Claude Code", "Glob"}} {
		tools := []string{"Read", "Glob", "Bash"}
		if x.client != "Claude Code" {
			tools = []string{"read", "bash"}
		}
		recordAt(t, yesterday, "p", x.client, x.client, claudeTurn(fmt.Sprint("t", i), x.tool, `{}`, 5, tools...))
	}
	restart(t, path, now)
	day := yesterday.Unix() / 86400 * 86400
	for what, q := range map[string]url.Values{"now": between(day, day+2*86400), "yesterday": between(day, day+86400)} {
		r := buildReport(q, now)
		for key, want := range map[string]string{"Read": "Claude Code", "read": "OpenCode, my-agent", "Bash": "Claude Code", "bash": "OpenCode, my-agent", "Glob": ""} {
			if x := rowOf(r, "builtin", key); x == nil || x.Agent != want {
				t.Errorf("%s: %s belongs to %q: %+v", what, key, want, x)
			}
		}
	}
}

// Codex offers tools in groups and calls some from code, so its calls don't
// carry the names of its definitions. The report must not call those unused.
func TestDeadWeightSkipsWhatItCannotSee(t *testing.T) {
	register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	codex := `{"tools": [{"type": "custom", "name": "exec"}, {"type": "function", "name": "wait"}, {"type": "web_search"},
	  {"type": "namespace", "name": "collaboration", "tools": [{"type": "function", "name": "spawn_agent"}]},
	  {"type": "namespace", "name": "mcp__t3_code", "tools": [{"type": "function", "name": "delegate_task"}]}],
	  "input": [{"type": "message", "role": "user", "content": []},
	  {"type": "custom_tool_call", "name": "exec", "input": "await tools.mcp__my_docs__search({})", "call_id": "c1"},
	  {"type": "custom_tool_call_output", "call_id": "c1", "output": "x"},
	  {"type": "function_call", "name": "wait", "arguments": "{}", "call_id": "c2"},
	  {"type": "function_call_output", "call_id": "c2", "output": "x"},
	  {"type": "function_call", "namespace": "mcp__t3_code", "name": "delegate_task", "arguments": "{}", "call_id": "c3"},
	  {"type": "function_call_output", "call_id": "c3", "output": "x"}]}`
	recordAt(t, now, "p", "Codex", "x", codex)
	recordAt(t, now, "p", "some-app", "y", codex) // Codex inside another app
	r := buildReport(nil, now)
	if deadSums(r) != [4]int64{} {
		t.Errorf("nothing here is known to be unused: %+v", r.DeadWeight)
	}
	want := map[string]string{"exec": "unsure", "web_search": "unsure", "collaboration": "unsure", "mcp__t3_code": "unsure", "wait": fmt.Sprint("used ", now.Unix())}
	for _, g := range r.Groups {
		for _, x := range g.Rows {
			if x.Defs > 0 && recent(x.Recent) != want[x.Key] {
				t.Errorf("%s: %s", x.Key, recent(x.Recent))
			}
			delete(want, x.Key)
		}
		if g.ID == "mcp:t3_code" && recent(g.Recent) != "unsure" {
			t.Errorf("t3_code: %s", recent(g.Recent))
		}
	}
	if len(want) != 0 {
		t.Errorf("rows missing: %v", want)
	}

	// Claude Code has the same servers. Codex called my-docs from code, where
	// it writes the name with _, and may have used t3-code.
	recordAt(t, now, "p", "Claude Code", "z", claudeTurn("", "", "", 0, "mcp__my-docs__search", "mcp__t3-code__delegate_task", "mcp__github__get_issue"))
	r = buildReport(nil, now)
	if n := defSize("mcp__github__get_issue"); deadSums(r) != [4]int64{1, n, n, 0} {
		t.Errorf("only github is unused: %+v", r.DeadWeight)
	}
	if g, x := findRow(r, "mcp:my-docs", "mcp__my-docs__search"); recent(g.Recent) != fmt.Sprint("used ", now.Unix()) || recent(x.Recent) != recent(g.Recent) {
		t.Errorf("my-docs: %s", recent(g.Recent))
	}
	if g, x := findRow(r, "mcp:t3-code", "mcp__t3-code__delegate_task"); recent(g.Recent) != "unsure" || recent(x.Recent) != "unsure" {
		t.Errorf("t3-code: %s", recent(g.Recent))
	}
}

func TestRequestsSince(t *testing.T) {
	for _, x := range []struct {
		first, last, requests, want int64
	}{
		{1000, 1000, 1, 1},
		{1000, 5000, 9, 9},
		{0, 2000, 50, 25}, // half its life is inside
		{0, 1000, 50, 1},
	} {
		if got := requestsSince(&chat{First: x.first, Last: x.last, Requests: x.requests}, 1000); got != x.want {
			t.Errorf("%+v: %d", x, got)
		}
	}
}

// Codex can call a tool without the plugin seeing it, and the provider runs
// web_search itself. Without a call such tools aren't dead weight, and the
// report still says that there are some and what they cost.
func TestUnseenTools(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	day := 24 * time.Hour
	const issue, code, find, track = "mcp__github__get_issue", "mcp__github__search_code", "mcp__linear__find", "mcp__tracker__search"
	n := 0
	rec := func(back time.Duration, client, session, name string, tools ...string) {
		t.Helper()
		n++
		recordAt(t, now.Add(-back), "alice", client, session, claudeTurn(fmt.Sprint("t", n), name, `{}`, 5, tools...))
	}
	restart(t, path, now.Add(-50*day))
	rec(50*day, "Codex", "old", find, find)
	restart(t, path, now)
	rec(20*day, "Codex", "a", issue, issue, code, find)
	rec(20*day, "Codex", "a", "", issue, code, find)
	rec(10*day, "Claude Code", "b", "Bash", "Bash", "NotebookEdit", "web_search")
	rec(time.Hour, "Codex", "c", "", track)

	r := buildReport(lastDay(now), now)
	d := r.DeadWeight
	if d.Tools != 1 || len(d.List) != 1 || d.List[0].Key != "NotebookEdit" || d.First != defSize("NotebookEdit") {
		t.Errorf("dead weight: %+v", d)
	}
	if want := (unseen{Tools: 3, First: defSize(code, find, "web_search"), Resent: defSize(code, find)}); d.Unseen == nil || *d.Unseen != want {
		t.Errorf("unseen %+v, want %+v", d.Unseen, want)
	}
	// They have rows, although nobody was offered them today.
	for _, w := range []struct {
		group, key string
		new        bool
		last       int64
	}{
		{"mcp:github", code, false, 0},
		{"mcp:linear", find, false, now.Add(-50*day).Unix() / 3600 * 3600},
		{"mcp:tracker", track, true, 0},
		{"builtin", "web_search", false, 0},
	} {
		g, x := findRow(r, w.group, w.key)
		if x == nil || x.Recent == nil || x.Idle || !x.Unseen || x.New != w.new || x.Recent.LastUsed != w.last {
			t.Errorf("%s: %+v", w.key, x)
		} else if g.Kind == "mcp" && w.group != "mcp:github" && (g.Idle || !g.Unseen || g.New != w.new || g.Recent.LastUsed != w.last) {
			t.Errorf("%s: %+v", w.group, g.Recent)
		}
	}
	if g, _ := findRow(r, "mcp:github", ""); g == nil || g.Unseen || g.Idle {
		t.Errorf("github was used: %+v", g)
	}
	// An older page gets what it always got.
	if raw := string(mustJSON(t, buildReport(url.Values{"range": {"30d"}}, now))); strings.Contains(raw, `"unseen"`) {
		t.Errorf("a range has the new field: %s", raw)
	}
}
