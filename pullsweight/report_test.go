package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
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
	check := func(what string, r report, dead deadWeight, wants ...want) {
		t.Helper()
		if *r.DeadWeight != dead {
			t.Errorf("%s: dead weight %+v, want %+v", what, r.DeadWeight, dead)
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
	everyone := deadWeight{4, defSize("NotebookEdit", prs, linear, gone), 2*defSize("NotebookEdit", prs) + defSize(linear, gone), 3*defSize("NotebookEdit", prs) + defSize(linear, gone)}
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
		deadWeight{6, defSize("NotebookEdit", "Skill", issue, prs, gone, linear), defSize("NotebookEdit", "Skill", issue, prs, gone, linear), defSize("NotebookEdit", "Skill", issue, prs, gone, linear)},
		want{"mcp:github", "", costs(1, 1, issue, prs, gone)}, want{"mcp:github", issue, costs(1, 1, issue)}, want{"mcp:linear", "", costs(1, 1, linear)})
	check("alice", buildReport(url.Values{"person": {"alice"}}, now),
		deadWeight{2, defSize("NotebookEdit", prs), defSize("NotebookEdit", prs), 2 * defSize("NotebookEdit", prs)},
		want{"mcp:github", "", fmt.Sprint("used ", twoDays)}, want{"mcp:github", prs, costs(1, 2, prs)}, want{"mcp:linear", "", "no row"})

	restart(t, path, now)
	if after := string(mustJSON(t, buildReport(nil, now))); after != raw {
		t.Errorf("after a restart:\n%s\nbefore:\n%s", after, raw)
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
	if *r.DeadWeight != (deadWeight{}) {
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
	if n := defSize("mcp__github__get_issue"); *r.DeadWeight != (deadWeight{1, n, n, 0}) {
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
