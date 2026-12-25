package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// namesNow is when the reports of namesAnswers are made.
var namesNow = time.Date(2026, 12, 20, 12, 40, 0, 0, time.UTC)

// namesAnswers plays 75 days of a team whose agents write MCP names in both
// ways, and returns the reports about some times, now and past. An older version
// recorded the first 40 days. It only uses what version 0.5.0 had too.
func namesAnswers(t *testing.T) []report {
	t.Helper()
	zone := time.Local
	time.Local = time.UTC // the answer has times in the core's zone
	t.Cleanup(func() { time.Local = zone })
	const day = 24 * time.Hour
	path := filepath.Join(t.TempDir(), "usage.db")
	start := namesNow.Add(-75 * day)
	d := reopen(t, path, start)
	r := rand.New(rand.NewSource(1))
	n := 0
	turn := func(at time.Time, person, client, session string, tools, calls []string) {
		s := scanned{Session: session, Tools: definitions(tools)}
		for _, name := range calls {
			n++
			x := call{ID: fmt.Sprint("t", n), Name: name, Bytes: r.Intn(4000)}
			switch r.Intn(10) {
			case 0:
				x.Error = true
			case 1:
				x.Denied = []string{"prompt", "auto", "rule", "hook"}[r.Intn(4)]
			}
			s.Calls = append(s.Calls, x)
		}
		d.record(at, person, client, s)
	}
	some := func(names ...string) []string {
		if r.Intn(3) == 0 {
			return nil
		}
		return []string{names[r.Intn(len(names))]}
	}
	play := func(from, to int) { // days before now
		for back := from; back > to; back-- {
			for hour := range 10 {
				at := namesNow.Add(-time.Duration(back)*day + time.Duration(hour)*67*time.Minute)
				chat := fmt.Sprint(back/3, "-", hour%2)
				claude := []string{"Bash", "mcp__github__get_issue", "mcp__github__list_prs", "mcp__github__search_code", "mcp__linear__find", "mcp__notion__search", "mcp__wiki__read", "mcp__two__run"}
				if back < 25 {
					claude = append(claude, "mcp__fresh__look")
				}
				used := []string{"Bash", "mcp__github__get_issue", "mcp__github__list_prs", "mcp__linear__find", "mcp__two__run"}
				if back > 45 {
					used = append(used, "mcp__notion__search")
				}
				turn(at, "alice", "Claude Code", "a"+chat, claude, some(used...))
				if back%2 == 0 {
					turn(at.Add(time.Minute), "bob", "Codex", "b"+chat, []string{"exec_command", "github__get_issue", "github__list_prs", "github__search_code", "jira__list"}, some("exec_command", "github__get_issue"))
				}
				// Linear, notion and fresh go only to agents whose calls the plugin can follow.
				if hour%3 == 0 {
					gemini := []string{"read_file", "linear__find", "notion__search", "notion__page"}
					if back < 3 {
						gemini = append(gemini, "fresh__look")
					}
					turn(at.Add(2*time.Minute), "cara", "Gemini CLI", "c"+chat, gemini, some("read_file"))
				}
				// This one offers both names at once, so they are two tools.
				if hour%4 == 0 {
					turn(at.Add(3*time.Minute), "dan", "OpenCode", "d"+chat, []string{"read", "two__run", "mcp__two__run"}, some("read", "mcp__two__run"))
				}
				// An agent that changed the names in the middle of its chats.
				if hour > 4 {
					name := []string{"github__get_issue", "mcp__github__get_issue"}[hour%2]
					turn(at.Add(4*time.Minute), "eve", "Codex", fmt.Sprint("e", back/4), []string{"exec_command", name}, some("exec_command", name, name))
				}
			}
			// Codex calls this one from code, by another name than its definition has.
			if back == 10 || back == 50 {
				turn(namesNow.Add(-time.Duration(back)*day), "bob", "Codex", "code", nil, []string{"mcp__jira__list"})
			}
		}
	}
	olderVersion(t, d, true, func() {
		play(75, 35)
		persist(t, d, namesNow.Add(-35*day))
	})
	d = reopen(t, path, namesNow.Add(-35*day))
	play(35, 1)
	persist(t, d, namesNow.Add(-day))
	d = reopen(t, path, namesNow).use(t)
	play(1, 0) // not saved yet

	midnight := namesNow.Unix() / 86400 * 86400
	at := func(from, to int64, more ...string) url.Values {
		return between(midnight+from*86400, midnight+to*86400, more...)
	}
	var out []report
	for _, q := range []url.Values{
		at(0, 1), at(-6, 1), at(-29, 1), at(-29, 1, "person", "eve"), at(-1, 1), at(-1, 1, "person", "bob"), // up to now
		at(-1, 0), at(-14, -7), at(-9, -8, "person", "cara"), // with every hour of every chat
		at(-50, -49), at(-49, -42), at(-60, -30), at(-49, -42, "person", "eve"), // from the older version
	} {
		out = append(out, buildReport(q, namesNow))
	}
	return out
}

// asJSON is v with its parts as the page gets them.
func asJSON(t *testing.T, v any) string {
	t.Helper()
	return string(mustJSON(t, v))
}

// Every number of a report is what version 0.5.0 said, but for the tools with
// two names: they have one row with the sums, and the two rows that 0.5.0 had
// are in it. names-0.5.0.jsonl has what namesAnswers returned with the code of
// the tag pullsweight-v0.5.0, without the health.
func TestNamesAgainst050(t *testing.T) {
	raw, err := os.ReadFile("testdata/names-0.5.0.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	lines, joined := bytes.Split(bytes.TrimSpace(raw), []byte("\n")), 0
	answers := namesAnswers(t)
	if len(lines) != len(answers) {
		t.Fatalf("%d reports, and %d of 0.5.0", len(answers), len(lines))
	}
	for i, r := range answers {
		var old report
		if err := json.Unmarshal(lines[i], &old); err != nil {
			t.Fatal(err)
		}
		if len(r.Groups) != len(old.Groups) {
			t.Fatalf("report %d has %d groups, and %d in 0.5.0", i, len(r.Groups), len(old.Groups))
		}
		for j, g := range r.Groups {
			o := old.Groups[j]
			want, keys := map[string]*toolRow{}, map[string]bool{}
			for _, x := range o.Rows {
				want[x.Key] = x
			}
			for _, x := range g.Rows {
				if keys[shortName(x.Key)] && g.ID != "mcp:two" {
					t.Errorf("report %d: two rows for %s", i, x.Key)
				}
				keys[shortName(x.Key)] = true
				names := []*toolRow{x}
				if x.Names != nil {
					joined++
					names = x.Names
				}
				for _, y := range names {
					was := want[y.Key]
					delete(want, y.Key)
					part := *y
					if x.Names != nil {
						part.Agent = ""
						if part.Recent != nil {
							rec := *part.Recent
							rec.UnusedIn, rec.UnseenIn, part.Recent = "", "", &rec
							// A name without a definition had no 30 days in 0.5.0.
							if was != nil && was.Recent == nil && rec == (Recent{LastUsed: rec.LastUsed}) {
								part.Recent = nil
							}
						}
					}
					if was == nil { // 0.5.0 left out a name that was used in the 30 days and not in the window
						if y.Calls != 0 || y.Offered != 0 || y.Recent == nil || y.Idle || y.Unseen || y.LastUsed == 0 {
							t.Errorf("report %d: 0.5.0 had no %s: %s", i, y.Key, asJSON(t, y))
						}
					} else if a, b := asJSON(t, part), asJSON(t, was); a != b {
						t.Errorf("report %d: %s is\n%s\nand in 0.5.0\n%s", i, y.Key, a, b)
					}
				}
				if x.Names != nil {
					checkSums(t, fmt.Sprint("report ", i), x)
				}
			}
			if len(want) != 0 {
				t.Errorf("report %d: rows of 0.5.0 are missing: %s", i, asJSON(t, want))
			}
			g.Rows, o.Rows = nil, nil
		}
		if w, o := r.DeadWeight, old.DeadWeight; w != nil {
			list := append(slices.Clone(w.List), w.Part...)
			var first, resent, chats, was int64
			tools := map[string]bool{}
			for _, x := range list {
				first, resent, chats = first+x.First, resent+x.Resent, chats+x.Chats
			}
			for _, x := range o.List {
				was += x.Chats
				if tools[shortName(x.Key)] = true; x.Group == "mcp:two" {
					tools[x.Key] = true
				}
			}
			if first != o.First || resent != o.Resent || chats != was {
				t.Errorf("report %d: the list adds up to %d and %d bytes in %d chats, and in 0.5.0 to %d, %d and %d", i, first, resent, chats, o.First, o.Resent, was)
			}
			if int(w.Tools) != len(w.List) || len(tools) < len(list) {
				t.Errorf("report %d: %d unused tools, %d in the list, %d in part", i, w.Tools, len(w.List), len(w.Part))
			}
			w.List, w.Part, w.Tools, w.Unseen.Tools, w.Unseen.Part = nil, nil, 0, 0, 0
			o.List, o.Tools, o.Unseen.Tools = nil, 0, 0
		}
		r.Health = health{}
		if a, b := asJSON(t, r), asJSON(t, old); a != b {
			t.Errorf("report %d is\n%s\nand in 0.5.0\n%s", i, a, b)
		}
	}
	if joined < 30 {
		t.Errorf("only %d rows have two names", joined)
	}
}

// checkSums compares a row with the names in it.
func checkSums(t *testing.T, what string, x *toolRow) {
	t.Helper()
	if len(x.Names) != 2 {
		t.Fatalf("%s: %s has %d names", what, x.Key, len(x.Names))
	}
	a, b := x.Names[0], x.Names[1]
	if x.Calls != a.Calls+b.Calls || x.Errors != a.Errors+b.Errors || x.Denied != a.Denied+b.Denied || x.Bytes != a.Bytes+b.Bytes || x.Offered != a.Offered+b.Offered {
		t.Errorf("%s: %s is not the sum of its names: %s", what, x.Key, asJSON(t, x))
	}
	if most := max(x.Chats, x.ChatsMax); x.Chats < max(a.Chats, b.Chats) || x.Chats > a.Chats+b.Chats || most > max(a.Chats, a.ChatsMax)+max(b.Chats, b.ChatsMax) {
		t.Errorf("%s: chats of %s: %s", what, x.Key, asJSON(t, x))
	}
	if a.Recent == nil {
		a.Recent = &Recent{}
	}
	if b.Recent == nil {
		b.Recent = &Recent{}
	}
	if r := x.Recent; r != nil && (r.DefFirst != a.DefFirst+b.DefFirst || r.DefResent != a.DefResent+b.DefResent || r.LastUsed < max(a.LastUsed, b.LastUsed)) {
		t.Errorf("%s: the cost or last use of %s: %s", what, x.Key, asJSON(t, x))
	}
	if a.Agent == "" || b.Agent == "" {
		t.Errorf("%s: %s doesn't say whose names it has: %q, %q", what, x.Key, a.Agent, b.Agent)
	}
}

func TestOtherName(t *testing.T) {
	for tool, want := range map[string]string{
		"mcp__github__get_issue":   "github__get_issue",
		"github__get_issue":        "mcp__github__get_issue",
		"mcp__a__b__c":             "a__b__c",
		"mcp__my-docs__find":       "my-docs__find",
		"Read":                     "",
		"read":                     "",
		"mcp__github":              "", // a group of tools, as Codex can offer them
		"mcp_github_get_issue":     "", // Gemini CLI, which doesn't say where the server ends
		"github_get_issue":         "", // OpenCode, the same
		"mcp__mcp__get_issue":      "",
		"mcp__plugin_docs_x__find": "", // a plugin's server, and a server with that name
		"plugin_docs_x__find":      "",
		"":                         "",
	} {
		if got := otherName(tool); got != want {
			t.Errorf("the other name of %q is %q, want %q", tool, got, want)
		}
	}
}

// names returns the names of a row with their agents, for a short comparison.
func names(x *toolRow) string {
	var out []string
	for _, y := range x.Names {
		out = append(out, y.Key+" "+y.Agent)
	}
	slices.Sort(out)
	return strings.Join(out, "; ")
}

// A definition that one agent sends for nothing costs tokens even if another
// agent uses the tool. The tool isn't dead weight, and the cost shows.
func TestDeadWeightOfTwoNames(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	const day = 24 * time.Hour
	at := func(back time.Duration) int64 { return now.Add(-back).Unix() }
	n := 0
	rec := func(back time.Duration, client, name string, tools ...string) {
		t.Helper()
		n++
		recordAt(t, now.Add(-back), "ann", client, client+back.Truncate(40*day).String(), claudeTurn(fmt.Sprint("t", n), name, `{}`, 5, tools...))
	}
	restart(t, path, now.Add(-50*day))
	rec(50*day, "Claude Code", "mcp__old__run", "mcp__old__run")
	restart(t, path, now)
	// find is used in one agent, search in none, look is new in one of them, and
	// nobody sends the name anymore by which old was last called.
	claude := []string{"mcp__linear__find", "mcp__notion__search", "mcp__fresh__look"}
	gemini := []string{"linear__find", "notion__search", "old__run"}
	rec(20*day, "Claude Code", "mcp__linear__find", claude...)
	rec(19*day, "Claude Code", "", claude...)
	rec(20*day, "Gemini CLI", "", gemini...)
	rec(time.Hour, "Gemini CLI", "", append(gemini, "fresh__look")...)

	check := func(what string) {
		t.Helper()
		r := buildReport(lastDay(now), now)
		d := r.DeadWeight
		list := []deadTool{
			{"mcp:notion", "notion", "mcp__notion__search", "search", defSize("mcp__notion__search"), defSize("mcp__notion__search", "notion__search"), defSize("mcp__notion__search", "notion__search"), 2, 0, at(20 * day), ""},
			{"mcp:fresh", "fresh", "mcp__fresh__look", "look", defSize("mcp__fresh__look"), defSize("mcp__fresh__look"), defSize("mcp__fresh__look"), 1, 0, at(20 * day), ""},
			{"mcp:old", "old", "old__run", "run", defSize("old__run"), defSize("old__run"), defSize("old__run"), 1, at(50*day) / 3600 * 3600, at(20 * day), ""},
		}
		part := []deadTool{{"mcp:linear", "linear", "linear__find", "find", defSize("linear__find"), defSize("linear__find"), defSize("linear__find"), 1, at(20 * day), at(20 * day), "Gemini CLI"}}
		if fmt.Sprint(d.List) != fmt.Sprint(list) || fmt.Sprint(d.Part) != fmt.Sprint(part) || d.Tools != 3 {
			t.Errorf("%s: %d unused tools\n%+v\n%+v\nwant\n%+v\n%+v", what, d.Tools, d.List, d.Part, list, part)
		}
		if sum := defSize("mcp__notion__search", "notion__search", "mcp__fresh__look", "old__run", "linear__find"); d.First != sum || d.Resent != sum {
			t.Errorf("%s: %d and %d bytes, want %d of each", what, d.First, d.Resent, sum)
		}

		// Claude Code called find before this day. Its row is there all the same.
		find := rowOf(r, "mcp:linear", "mcp__linear__find")
		if find == nil || find.Idle || find.Unseen || find.LastUsed != at(20*day) || find.UnusedIn != "Gemini CLI" || find.Calls != 0 || find.Offered != 1 ||
			find.DefFirst != defSize("mcp__linear__find", "linear__find") || find.Defs != defSize("mcp__linear__find") ||
			names(find) != "linear__find Gemini CLI; mcp__linear__find Claude Code" {
			t.Errorf("%s: find: %s", what, asJSON(t, find))
		}
		search := rowOf(r, "mcp:notion", "mcp__notion__search")
		if search == nil || !search.Idle || search.New || search.UnusedIn != "" || *search.First != list[0].First || len(search.Names) != 2 {
			t.Errorf("%s: search: %s", what, asJSON(t, search))
		}
		// It isn't new, because one agent has sent it for 20 days.
		look := rowOf(r, "mcp:fresh", "mcp__fresh__look")
		if look == nil || !look.Idle || look.New || look.Recent.Offered != at(20*day) || len(look.Names) != 2 {
			t.Errorf("%s: look: %s", what, asJSON(t, look))
		}
		if old := rowOf(r, "mcp:old", "old__run"); old == nil || !old.Idle || old.LastUsed != at(50*day)/3600*3600 || old.Names != nil {
			t.Errorf("%s: old: %s", what, asJSON(t, old))
		}
	}
	check("first")
	restart(t, path, now)
	check("after a restart")
	// A page older than 0.5.0 gets each name on its own, as always.
	old := buildReport(url.Values{"range": {"30d"}}, now)
	if raw := asJSON(t, old); old.DeadWeight.Tools != 6 || strings.Contains(raw, "unused_in") || strings.Contains(raw, "names") {
		t.Errorf("a range: %s", raw)
	}

	// Codex may have called it. Then nobody can say it is unused, and the cost
	// is among those of the calls the plugin can't see.
	rec(time.Hour, "Codex", "", "linear__find")
	d := buildReport(lastDay(now), now).DeadWeight
	if len(d.Part) != 0 || d.Tools != 3 || *d.Unseen != (unseen{Part: 1, First: 2 * defSize("linear__find"), Resent: defSize("linear__find")}) {
		t.Errorf("with Codex: %+v, unseen %+v", d, d.Unseen)
	}
	if x := rowOf(buildReport(lastDay(now), now), "mcp:linear", "mcp__linear__find"); x == nil || x.Unseen || x.UnusedIn != "" || x.UnseenIn != "Codex, Gemini CLI" {
		t.Errorf("with Codex: %s", asJSON(t, x))
	}
}

// Codex calls some tools from code, where the name can be another one than its
// definition has. That agent does use the tool.
func TestTwoNamesOfOneAgent(t *testing.T) {
	register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	recordAt(t, now.Add(-5*24*time.Hour), "ann", "Codex", "a", claudeTurn("t1", "mcp__github__get_issue", `{}`, 5, "github__get_issue"))
	x := rowOf(buildReport(lastDay(now), now), "mcp:github", "mcp__github__get_issue")
	if x == nil || x.Unseen || x.UnusedIn+x.UnseenIn != "" || x.LastUsed != now.Add(-5*24*time.Hour).Unix() || names(x) != "github__get_issue Codex; mcp__github__get_issue Codex" {
		t.Errorf("a tool Codex called by its other name: %s", asJSON(t, x))
	}
}

// Two tools that one agent has side by side stay two, at any time and for
// everyone, also when a report's own chats don't show it.
func TestNamesSideBySide(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.db")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	const day = 24 * time.Hour
	d := reopen(t, path, now.Add(-60*day))
	const long, short = "mcp__github__get_issue", "github__get_issue"
	turn := func(back time.Duration, person, client string, name string, tools ...string) {
		d.record(now.Add(-back), person, client, scanned{Session: client + back.String(), Tools: definitions(tools), Calls: []call{{ID: back.String(), Name: name, Bytes: 5}}})
	}
	turn(60*day, "ben", "my-agent", short, long, short)
	persist(t, d, now.Add(-60*day))
	d = reopen(t, path, now).use(t)
	turn(2*day, "ann", "Claude Code", long, long)
	turn(2*day+time.Minute, "ann", "Codex", short, short)
	hour := (now.Unix() - 2*86400) / 3600 * 3600
	for what, q := range map[string]url.Values{"now": between(hour-3600, now.Unix()+3600), "past": between(hour-3600, hour+3600)} {
		if g, _ := findRow(buildReport(q, now), "mcp:github", ""); g == nil || len(g.Rows) != 2 || g.Rows[0].Names != nil {
			t.Errorf("%s: two tools in one row: %s", what, asJSON(t, g))
		}
	}
	// Without the old chat in the history nothing says that they are two.
	d.path, d.history = path+".gone", nil
	clear(d.apart)
	if g, _ := findRow(buildReport(between(hour-3600, now.Unix()+3600), now), "mcp:github", ""); len(g.Rows) != 1 || g.Rows[0].Chats != 2 {
		t.Errorf("one tool: %s", asJSON(t, g))
	}
}

// A chat that called a tool by both names counts once.
func TestChatWithBothNames(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	d := reopen(t, filepath.Join(t.TempDir(), "usage.db"), now).use(t)
	for i, name := range []string{"github__get_issue", "mcp__github__get_issue", "mcp__github__get_issue"} {
		at := now.Add(time.Duration(i-30) * time.Hour)
		d.record(at, "ann", "Codex", scanned{Session: "a", Tools: definitions([]string{name}), Calls: []call{{ID: fmt.Sprint(i), Name: name, Bytes: 5}}})
	}
	persist(t, d, now)
	hour := now.Unix() / 3600 * 3600
	for what, q := range map[string]url.Values{"now": between(hour-40*3600, hour+3600), "past": between(hour-40*3600, hour-20*3600)} {
		x := rowOf(buildReport(q, now), "mcp:github", "mcp__github__get_issue")
		if x == nil || x.Calls != 3 || x.Chats != 1 || x.ChatsMax != 0 || x.Offered != 1 || x.OfferedMax != 0 || len(x.Names) != 2 || x.Names[1].Chats != 1 {
			t.Errorf("%s: %s", what, asJSON(t, x))
		}
	}
	// A page older than 0.5.0 gets a row for each name, as always.
	if g, _ := findRow(buildReport(url.Values{"range": {"30d"}}, now), "mcp:github", ""); len(g.Rows) != 2 || g.Rows[0].Names != nil {
		t.Errorf("a range: %s", asJSON(t, g))
	}
}

// Codex can write a tool's - as _ when it calls it. That is no name anyone sends,
// so the rows stay apart, and still the tool isn't dead weight.
func TestUnusedNameCalledWithUnderscores(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	const page, call = "mcp__docs__get-page", "docs__get_page"
	for _, c := range []struct {
		client string
		tools  []string // that the caller sends
		rows   int
	}{{"Codex", nil, 2}, {"Codex", []string{"docs__get-page"}, 2}, {"OpenCode", []string{"docs__get-page"}, 2}} {
		register(t, "")
		recordAt(t, now.Add(-10*24*time.Hour), "ann", "Claude Code", "a", claudeTurn("", "", "", 0, page))
		recordAt(t, now.Add(-2*time.Hour), "ann", c.client, "b", claudeTurn("t1", call, `{}`, 5, c.tools...))
		r := buildReport(lastDay(now), now)
		d := r.DeadWeight
		if d.Tools != 0 || len(d.List) != 0 || d.Unseen.Tools != 0 || len(d.Part)+int(d.Unseen.Part) != 1 || d.First+d.Unseen.First != defSize(page) {
			t.Errorf("%+v: %+v, unseen %+v", c, d, d.Unseen)
		}
		g, x := findRow(r, "mcp:docs", page)
		if x == nil || x.Idle || x.Unseen || x.UnusedIn+x.UnseenIn != "Claude Code" || x.LastUsed != now.Add(-2*time.Hour).Unix() || len(g.Rows) != c.rows {
			t.Errorf("%+v: %s", c, asJSON(t, g))
		}
	}
}

// Nobody can say yet that an agent doesn't need what it has for less than a week.
func TestNewNameOfAUsedTool(t *testing.T) {
	register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	recordAt(t, now.Add(-10*24*time.Hour), "ann", "Claude Code", "a", claudeTurn("t1", "mcp__docs__find", `{}`, 5, "mcp__docs__find"))
	recordAt(t, now.Add(-2*time.Hour), "ann", "Gemini CLI", "b", claudeTurn("", "", "", 0, "docs__find"))
	r := buildReport(lastDay(now), now)
	if x := rowOf(r, "mcp:docs", "mcp__docs__find"); x == nil || x.UnusedIn != "" || x.New || x.Idle || len(x.Names) != 2 || len(r.DeadWeight.Part) != 0 {
		t.Errorf("%s, %+v", asJSON(t, x), r.DeadWeight)
	}
}

// Only the last 30 days and the person picked say who doesn't use a tool.
func TestUnusedInCountsTheRightChats(t *testing.T) {
	path := register(t, "")
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	const day = 24 * time.Hour
	const long, short = "mcp__docs__find", "docs__find"
	restart(t, path, now.Add(-40*day))
	// Gemini CLI called it by the other name, but long ago.
	recordAt(t, now.Add(-40*day), "ann", "Gemini CLI", "a", claudeTurn("t1", long, `{}`, 5, long))
	recordAt(t, now.Add(-9*day), "ann", "Gemini CLI", "a", claudeTurn("", "", "", 0, short))
	recordAt(t, now.Add(-9*day), "ann", "Claude Code", "b", claudeTurn("t2", long, `{}`, 5, long))
	recordAt(t, now.Add(-9*day), "ben", "OpenCode", "c", claudeTurn("", "", "", 0, short))
	for person, want := range map[string]string{"": "Gemini CLI, OpenCode", "ann": "Gemini CLI"} {
		if x := rowOf(buildReport(lastDay(now, "person", person), now), "mcp:docs", long); x == nil || x.UnusedIn != want {
			t.Errorf("person %q: %s, want %q", person, asJSON(t, x), want)
		}
	}
}

// A report about the past also knows which names memory has seen side by side.
func TestNamesSideBySideInMemory(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	d := reopen(t, filepath.Join(t.TempDir(), "usage.db"), now).use(t)
	const long, short = "mcp__github__get_issue", "github__get_issue"
	for i, name := range []string{long, short} {
		d.record(now.Add(-48*time.Hour), "ann", []string{"Claude Code", "Codex"}[i], scanned{Session: name, Tools: definitions([]string{name}), Calls: []call{{ID: name, Name: name, Bytes: 5}}})
	}
	persist(t, d, now)
	past := between(now.Unix()/3600*3600-50*3600, now.Unix()/3600*3600-40*3600)
	rows := func() int { g, _ := findRow(buildReport(past, now), "mcp:github", ""); return len(g.Rows) }
	if n := rows(); n != 1 {
		t.Errorf("%d rows for one tool", n)
	}
	d.record(now, "ann", "my-agent", scanned{Session: "both", Tools: definitions([]string{long, short})})
	persist(t, d, now)
	if n := rows(); n != 2 {
		t.Errorf("%d rows for two tools", n)
	}
}
