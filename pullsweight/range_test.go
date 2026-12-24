package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// rangeAnswers plays 36 days of a small team and returns the answers to
// requests as pages before 0.5.0 sent them, one per line. It only uses what
// version 0.4.0 had too.
func rangeAnswers(t *testing.T) []byte {
	t.Helper()
	zone := time.Local
	time.Local = time.UTC // the answer has times in the core's zone
	t.Cleanup(func() { time.Local = zone })
	now := time.Date(2026, 12, 20, 12, 40, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "usage.db")
	alice, bob := callerScopeFor("fairshare:alice"), callerScopeFor("fairshare:bob")
	d := reopen(t, path, now.Add(-36*24*time.Hour))

	const day = 24 * time.Hour
	agents := []struct {
		person, client string
		tools          []string
	}{
		{alice, "Claude Code", []string{"Bash", "Read", "Skill", "NotebookEdit", "web_search", "mcp__github__get_issue", "mcp__github__list_prs", "mcp__notion__search", "mcp__plugin_docs_docs__find"}},
		{bob, "Codex", []string{"exec_command", "apply_patch", "web_search", "github__get_issue"}},
		{bob, "OpenCode", []string{"bash", "read", "edit"}},
		{"a bare key", "Claude Code", []string{"Bash", "Read", "mcp__linear__find"}},
	}
	details := map[string][]string{"Bash": {"git", "go"}, "bash": {"ls"}, "exec_command": {"rg", "git"}, "Skill": {"pdf", "docs:write"}}
	for i := range 36 * 9 {
		if i == 200 {
			persist(t, d, now.Add(-36*day+time.Duration(i)*160*time.Minute))
			d = reopen(t, path, now)
		}
		at := now.Add(-36*day + time.Duration(i)*160*time.Minute)
		a := agents[i*i%len(agents)]
		s := scanned{Session: fmt.Sprint("s", i/12, a.client)}
		for j, name := range a.tools[:len(a.tools)-i%3%2] {
			s.Tools = append(s.Tools, offered{Name: name, Bytes: 300 + 7*j*len(name)})
		}
		for j := range i % 4 {
			x := call{ID: fmt.Sprint(i, "-", j), Name: a.tools[(i+j*j)%(len(a.tools)-1)], Bytes: 100 * (i%17 + j), Error: i%11 == 0}
			if ds := details[x.Name]; ds != nil {
				x.Detail = ds[i%len(ds)]
			}
			if i%13 == 0 {
				x.Error, x.Denied = false, []string{"prompt", "auto", "rule", "hook"}[i%4]
			}
			s.Calls = append(s.Calls, x)
		}
		if i%25 == 0 {
			s.Commands, s.CommandsKey = []string{"/review", "/docs:write"}, fmt.Sprint(i)
		}
		d.record(at, a.person, a.client, s)
		if a.person == alice && i%5 == 0 {
			hour := at.Unix() / 3600 * 3600
			r := localReport{V: 1,
				D: []json.RawMessage{json.RawMessage(fmt.Sprintf(`[%d, "s%dClaude Code", %d, "git status", "r%d"]`, at.Unix(), i/12, i/5%2, i))},
				S: []json.RawMessage{json.RawMessage(fmt.Sprintf(`[%d, %d, 2]`, hour, 37*i))},
				C: []json.RawMessage{json.RawMessage(fmt.Sprintf(`[%d, "s%d", "Bash", 2, %d, 90]`, hour, i/12, 1001*i))}}
			if err := d.recordReport(at, alice, r); err != nil {
				t.Fatal(err)
			}
		}
	}
	persist(t, d, now)

	st.Lock()
	st.db, st.cfg.dataFile = d, "usage.db"
	st.scanned, st.failed, st.lastErr, st.lastErrAt, st.saveErr = 0, 0, "", time.Time{}, "" // other tests' errors
	st.Unlock()
	dropped.Store(0)
	t.Cleanup(func() {
		st.Lock()
		st.db, st.cfg.dataFile = nil, ""
		st.Unlock()
	})
	var out bytes.Buffer
	for _, q := range []url.Values{
		{}, // the last 24 hours
		{"range": {"24h"}, "tz": {"330"}, "name": {"alice", "bob"}},
		{"range": {"7d"}, "tz": {"330"}, "name": {"alice"}},
		{"range": {"30d"}, "tz": {"-480"}, "name": {"alice", "bob"}},
		{"range": {"30d"}, "person": {alice}},
		{"range": {"7d"}, "tz": {"60"}, "person": {bob}},
		{"range": {"1y"}, "tz": {"9999"}, "person": {"nobody"}},
	} {
		raw, err := json.Marshal(buildReport(q, now))
		if err != nil {
			t.Fatal(err)
		}
		out.Write(append(raw, '\n'))
	}
	return out.Bytes()
}

// A page from before 0.5.0 stays open after an update. It gets the same bytes
// as from its own version. ranges-0.4.0.jsonl has what rangeAnswers returned
// with the code of the tag pullsweight-v0.4.0.
func TestRangeAnswers(t *testing.T) {
	want, err := os.ReadFile("testdata/ranges-0.4.0.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	got := rangeAnswers(t)
	if bytes.Equal(got, want) {
		return
	}
	i := 0
	for i < min(len(got), len(want)) && got[i] == want[i] {
		i++
	}
	near := func(b []byte) []byte { return b[max(0, i-120):min(len(b), i+80)] }
	t.Errorf("answer %d is different:\n%s\n0.4.0 said:\n%s", bytes.Count(got[:i], []byte("\n"))+1, near(got), near(want))
}
