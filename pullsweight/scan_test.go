package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func mustScan(t *testing.T, body string, h http.Header) scanned {
	t.Helper()
	s, err := scanRequest([]byte(body), h)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// A Claude Code request: the newest user message carries the results of the
// two calls in the assistant message before it. The Read call in the older
// turn was counted with an earlier request.
const claudeBody = `{
  "model": "claude-opus-5-5",
  "metadata": {"user_id": "{\"device_id\":\"d1\",\"session_id\":\"0f6a3c1e-1111-2222-3333-444455556666\"}"},
  "tools": [
    {"name": "Bash", "description": "Run a command", "input_schema": {"type": "object"}},
    {"name": "Skill", "description": "Load a skill", "input_schema": {"type": "object"}},
    {"name": "mcp__plugin_context-mode_context-mode__ctx_execute", "description": "Run code", "input_schema": {"type": "object"}},
    {"type": "web_search_20250305", "name": "web_search"}
  ],
  "messages": [
    {"role": "user", "content": "fix the build"},
    {"role": "assistant", "content": [{"type": "tool_use", "id": "toolu_old", "name": "Read", "input": {"file_path": "/a.go"}}]},
    {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "toolu_old", "content": "package main"}]},
    {"role": "assistant", "content": [
      {"type": "text", "text": "Running the tests."},
      {"type": "tool_use", "id": "toolu_1", "name": "Bash", "input": {"command": "cd /repo && FOO=1 rtk go test ./..."}},
      {"type": "tool_use", "id": "toolu_2", "name": "mcp__plugin_context-mode_context-mode__ctx_execute", "input": {"code": "x"}}
    ]},
    {"role": "user", "content": [
      {"type": "tool_result", "tool_use_id": "toolu_1", "content": "FAIL\nexit 1", "is_error": true},
      {"type": "tool_result", "tool_use_id": "toolu_2", "content": [{"type": "text", "text": "12 lines"}, {"type": "image", "source": {"type": "base64", "data": "AAAA"}}]},
      {"type": "text", "text": "<system-reminder>ok</system-reminder>"}
    ]}
  ]
}`

func TestScanClaude(t *testing.T) {
	s := mustScan(t, claudeBody, nil)
	want := []call{
		{ID: "toolu_1", Name: "Bash", Detail: "rtk go", Bytes: len("FAIL\nexit 1"), Error: true},
		{ID: "toolu_2", Name: "mcp__plugin_context-mode_context-mode__ctx_execute", Bytes: len("12 lines") + 4},
	}
	if !reflect.DeepEqual(s.Calls, want) {
		t.Errorf("calls:\n got %+v\nwant %+v", s.Calls, want)
	}
	var names []string
	for _, o := range s.Tools {
		names = append(names, o.Name)
		if o.Bytes < 20 {
			t.Errorf("%s definition is %d bytes", o.Name, o.Bytes)
		}
	}
	if strings.Join(names, ",") != "Bash,Skill,mcp__plugin_context-mode_context-mode__ctx_execute,web_search" {
		t.Errorf("tools: %v", names)
	}
	if s.Session != "0f6a3c1e-1111-2222-3333-444455556666" {
		t.Errorf("session from metadata.user_id: %q", s.Session)
	}
	if s.Commands != nil {
		t.Errorf("no slash command expected: %v", s.Commands)
	}
}

func TestScanClaudeSlashCommandAndSkill(t *testing.T) {
	cmd := mustScan(t, `{"messages": [{"role": "user", "content": "<command-message>review</command-message>\n<command-name>/compound-engineering:ce-review</command-name>\n<command-args></command-args>"}]}`,
		http.Header{"x-claude-code-session-id": {"abc"}})
	if !reflect.DeepEqual(cmd.Commands, []string{"/compound-engineering:ce-review"}) || cmd.CommandsKey == "" {
		t.Errorf("commands: %v key %q", cmd.Commands, cmd.CommandsKey)
	}
	if cmd.Session != "abc" {
		t.Errorf("session from a lower-case header: %q", cmd.Session)
	}
	skill := mustScan(t, `{"messages": [
	  {"role": "assistant", "content": [{"type": "tool_use", "id": "t1", "name": "Skill", "input": {"skill": "context-mode:ctx-stats"}},
	    {"type": "tool_use", "id": "t2", "name": "Agent", "input": {"description": "x", "prompt": "y"}},
	    {"type": "tool_use", "id": "t3", "name": "Agent", "input": {"subagent_type": "Explore"}}]},
	  {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "t1", "content": "loaded"},
	    {"type": "tool_result", "tool_use_id": "t2", "content": "done"}, {"type": "tool_result", "tool_use_id": "t3", "content": "found"}]}]}`, nil)
	got := []string{}
	for _, c := range skill.Calls {
		got = append(got, c.Name+"="+c.Detail)
	}
	if strings.Join(got, " ") != "Skill=context-mode:ctx-stats Agent=general-purpose Agent=Explore" {
		t.Errorf("details: %v", got)
	}
}

func TestScanResponses(t *testing.T) {
	// Codex: the items after the newest message. call_1 is a shell call given
	// as an argv list, call_2 a custom tool and call_3 an MCP tool.
	body := `{
	  "model": "gpt-6.1",
	  "prompt_cache_key": "codex-session-9",
	  "tools": [{"type": "function", "name": "shell", "parameters": {}}, {"type": "custom", "name": "apply_patch"}, {"type": "web_search"}],
	  "input": [
	    {"type": "message", "role": "user", "content": [{"type": "input_text", "text": "hi"}]},
	    {"type": "reasoning", "summary": []},
	    {"type": "function_call", "name": "shell", "arguments": "{\"command\":[\"bash\",\"-lc\",\"git status\"]}", "call_id": "call_1"},
	    {"type": "function_call_output", "call_id": "call_1", "output": "On branch main"},
	    {"type": "custom_tool_call", "name": "apply_patch", "input": "*** Begin Patch", "call_id": "call_2"},
	    {"type": "custom_tool_call_output", "call_id": "call_2", "output": {"content": "failed", "success": false}},
	    {"type": "function_call", "name": "github__get_issue", "arguments": "{}", "call_id": "call_3"},
	    {"type": "function_call_output", "call_id": "call_3", "output": [{"type": "input_text", "text": "issue"}]}
	  ]
	}`
	s := mustScan(t, body, http.Header{"Session_id": {"codex-header"}})
	want := []call{
		{ID: "call_1", Name: "shell", Detail: "git", Bytes: len("On branch main")},
		{ID: "call_2", Name: "apply_patch", Bytes: len("failed"), Error: true},
		{ID: "call_3", Name: "github__get_issue", Bytes: len("issue")},
	}
	if !reflect.DeepEqual(s.Calls, want) {
		t.Errorf("calls:\n got %+v\nwant %+v", s.Calls, want)
	}
	if len(s.Tools) != 3 || s.Tools[2].Name != "web_search" {
		t.Errorf("tools: %+v", s.Tools)
	}
	if s.Session != "codex-header" {
		t.Errorf("the Session_id header wins over prompt_cache_key: %q", s.Session)
	}
	// After the model answers in text, the calls are history.
	answered := strings.Replace(body, `"output": [{"type": "input_text", "text": "issue"}]}`, `"output": "x"}, {"type": "message", "role": "assistant", "content": []}`, 1)
	if s := mustScan(t, answered, nil); len(s.Calls) != 0 || s.Session != "codex-session-9" {
		t.Errorf("calls before the newest message are history: %+v, session %q", s.Calls, s.Session)
	}
}

func TestScanChatCompletions(t *testing.T) {
	s := mustScan(t, `{
	  "tools": [{"type": "function", "function": {"name": "run_terminal_cmd", "parameters": {}}}],
	  "messages": [
	    {"role": "user", "content": "go"},
	    {"role": "assistant", "content": null, "tool_calls": [
	      {"id": "c1", "type": "function", "function": {"name": "run_terminal_cmd", "arguments": "{\"command\":\"sudo npm test\"}"}},
	      {"id": "c2", "type": "function", "function": {"name": "read_file", "arguments": "{}"}}]},
	    {"role": "tool", "tool_call_id": "c1", "content": "ok"},
	    {"role": "tool", "tool_call_id": "c2", "content": [{"type": "text", "text": "abc"}]}
	  ]}`, nil)
	want := []call{{ID: "c1", Name: "run_terminal_cmd", Detail: "npm", Bytes: 2}, {ID: "c2", Name: "read_file", Bytes: 3}}
	if !reflect.DeepEqual(s.Calls, want) || len(s.Tools) != 1 || s.Tools[0].Name != "run_terminal_cmd" {
		t.Errorf("got %+v, tools %+v", s.Calls, s.Tools)
	}
}

func TestScanGeminiAndAntigravity(t *testing.T) {
	contents := `[
	  {"role": "user", "parts": [{"text": "list files"}]},
	  {"role": "model", "parts": [{"functionCall": {"name": "run_shell_command", "args": {"command": "ls -la"}}}, {"functionCall": {"name": "read_file", "args": {}}}]},
	  {"role": "user", "parts": [{"functionResponse": {"name": "run_shell_command", "response": {"output": "a b"}}}, {"functionResponse": {"name": "read_file", "response": {"error": "missing"}}}]}
	]`
	tools := `[{"functionDeclarations": [{"name": "run_shell_command", "parameters": {}}, {"name": "read_file"}]}, {"googleSearch": {}}]`
	for name, body := range map[string]string{
		"gemini":      `{"contents": ` + contents + `, "tools": ` + tools + `}`,
		"antigravity": `{"model": "gemini-4", "request": {"sessionId": "agy-1", "contents": ` + contents + `, "tools": ` + tools + `}}`,
	} {
		s := mustScan(t, body, nil)
		if len(s.Calls) != 2 || s.Calls[0].Detail != "ls" || !strings.HasPrefix(s.Calls[0].ID, "gemini:") || s.Calls[0].ID == s.Calls[1].ID || s.Calls[1].Name != "read_file" || !s.Calls[1].Error {
			t.Errorf("%s calls: %+v", name, s.Calls)
		}
		if len(s.Tools) != 3 {
			t.Errorf("%s tools: %+v", name, s.Tools)
		}
	}
	if s := mustScan(t, `{"request": {"sessionId": "agy-1", "contents": `+contents+`}}`, nil); s.Session != "agy-1" {
		t.Errorf("antigravity session: %q", s.Session)
	}
}

func TestScanEdges(t *testing.T) {
	if _, err := scanRequest([]byte(`{"messages": [`), nil); err == nil {
		t.Error("broken JSON should fail")
	}
	for _, body := range []string{
		`{}`,
		`{"messages": [{"role": "user", "content": "hello"}]}`,
		`{"messages": [{"role": "user", "content": [{"type": "tool_result", "tool_use_id": "x", "content": "orphan"}]}]}`,
		`{"input": "just a string"}`,
		`{"messages": [{"role": "tool", "tool_call_id": "a", "content": "x"}]}`,
		`{"contents": [{"role": "user", "parts": [{"text": "hi"}]}]}`,
	} {
		if s := mustScan(t, body, nil); len(s.Calls) != 0 {
			t.Errorf("%s: %+v", body, s.Calls)
		}
	}
	// The legacy Claude Code user_id format.
	if s := mustScan(t, `{"metadata": {"user_id": "user_abc_account_def_session_7d1f0c2e-aaaa-bbbb"}, "messages": [{"role": "user", "content": "x"}]}`, nil); s.Session != "7d1f0c2e-aaaa-bbbb" {
		t.Errorf("legacy session: %q", s.Session)
	}
}

func TestProgram(t *testing.T) {
	for cmd, want := range map[string]string{
		"git status":                          "git",
		"cd /repo && go test ./...":           "go",
		"  cd x; cd y && GOFLAGS=-v make all": "make",
		"sudo -n /usr/bin/apt-get install x":  "apt-get",
		"timeout --foreground 30 go test":     "go",
		"timeout 30 npm run build":            "npm",
		"rtk git diff":                        "rtk git",
		"rtk -v proxy curl x":                 "rtk proxy",
		"rtk":                                 "rtk",
		"export A=1\npython3 -c 'print(1)'":   "python3",
		`"/opt/homebrew/bin/rg" foo`:          "rg",
		"(cd sub && cargo build)":             "cargo",
		"echo hi | tee out.txt":               "echo",
		"":                                    "",
		"cd /tmp":                             "",
		`C:\\tools\\node.exe script.js`:       "node.exe",
		"git log --format='%h %ad | %s' -3":   "git",
		`"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless`: "Google Chrome",
		"for h in $(ls | head); do printf '%s' $h; done":                            "printf",
		"for c in a b; do\n  echo $c\ndone":                                         "echo",
		"X=$(git rev-parse HEAD) && go test":                                        "go",
		"if [ -f x ]; then make; fi":                                                "make",
		"go test ./... 2>&1 | tail -5":                                              "go",
		"ssh host 'cd /a && ls'":                                                    "ssh",
		"echo `date`; uptime":                                                       "echo",
		"ls -la \\\n  /tmp":                                                         "ls",
		"find . -name x | xargs -0 rm":                                              "find",
		"env FOO=1 BAR=2 ./scripts/smoke.sh a":                                      "smoke.sh",
	} {
		if got := program(cmd); got != want {
			t.Errorf("program(%q) = %q, want %q", cmd, got, want)
		}
	}
}

func TestClientName(t *testing.T) {
	for ua, want := range map[string]string{
		"claude-cli/2.3.1 (external, cli)":    "Claude Code",
		"codex_cli_rs/0.80.0 (Mac OS 26.0.0)": "Codex",
		"antigravity/1.4.0 darwin/arm64":      "Antigravity",
		"GeminiCLI/0.30.0 (darwin; arm64)":    "Gemini CLI",
		"opencode/1.0.0":                      "OpenCode",
		"python-httpx/0.28":                   "python-httpx",
		"":                                    "Unknown",
	} {
		if got := clientName(http.Header{"User-Agent": {ua}}); got != want {
			t.Errorf("clientName(%q) = %q, want %q", ua, got, want)
		}
	}
}

func TestPlace(t *testing.T) {
	for _, c := range []struct {
		tool, detail string
		want         row
	}{
		{"Bash", "git", row{"builtin", "Bash", "Bash", "tool"}},
		{"mcp__plugin_context-mode_context-mode__ctx_execute", "", row{"plugin:context-mode", "mcp__plugin_context-mode_context-mode__ctx_execute", "ctx_execute", "tool"}},
		{"mcp__terminal__run_in_terminal", "", row{"mcp:terminal", "mcp__terminal__run_in_terminal", "run_in_terminal", "tool"}},
		{"mcp__t3-code__t3_thread_read", "", row{"mcp:t3-code", "mcp__t3-code__t3_thread_read", "t3_thread_read", "tool"}},
		{"github__get_issue", "", row{"mcp:github", "github__get_issue", "get_issue", "tool"}},
		{"Skill", "context-mode:ctx-stats", row{"plugin:context-mode", "skill:context-mode:ctx-stats", "ctx-stats", "skill"}},
		{"Skill", "grilling", row{"builtin", "Skill", "Skill", "tool"}},
		{"Agent", "compound-engineering:ce-correctness-reviewer", row{"plugin:compound-engineering", "agent:compound-engineering:ce-correctness-reviewer", "ce-correctness-reviewer", "agent"}},
		{"/context-mode:ctx-stats", "", row{"plugin:context-mode", "/context-mode:ctx-stats", "/context-mode:ctx-stats", "command"}},
		{"/model", "", row{"commands", "/model", "/model", "command"}},
		{"web_search", "", row{"builtin", "web_search", "web_search", "tool"}},
	} {
		if got := place(c.tool, c.detail); got != c.want {
			t.Errorf("place(%q, %q) = %+v, want %+v", c.tool, c.detail, got, c.want)
		}
	}
}

func TestScanCodexCodeMode(t *testing.T) {
	// Codex's code mode: one exec call runs a snippet that calls the real tools.
	snippet := "const a = await tools.exec_command({\"cmd\":\"cd /repo && git status --short\",\"workdir\":\"/repo\",\"yield_time_ms\":1000});\n" +
		"const b = await tools.mcp__context_mode__ctx_batch_execute({\n  cwd: \"/repo\",\n  commands: [{label: \"diff\", command: \"git diff\"}]\n});\n" +
		"const c = await tools.exec_command({cmd: 'ls -la', workdir: \"/repo\"});\n" +
		"text(a.output + b + c.output);\n"
	body := `{"input": [
	  {"type": "message", "role": "user", "content": []},
	  {"type": "custom_tool_call", "name": "exec", "input": ` + jsonQuote(snippet) + `, "call_id": "call_x"},
	  {"type": "custom_tool_call_output", "call_id": "call_x", "output": "0123456789"},
	  {"type": "function_call", "name": "spawn_agent", "arguments": "{\"task_name\":\"review\",\"agent_type\":\"explorer\"}", "call_id": "call_y"},
	  {"type": "function_call_output", "call_id": "call_y", "output": "started"},
	  {"type": "custom_tool_call", "name": "exec", "input": "text(1 + 1)", "call_id": "call_z"},
	  {"type": "custom_tool_call_output", "call_id": "call_z", "output": "2"}]}`
	s := mustScan(t, body, nil)
	var got []string
	for _, c := range s.Calls {
		got = append(got, fmt.Sprintf("%s|%s|%s|%d", c.ID, c.Name, c.Detail, c.Bytes))
	}
	want := []string{
		"call_x:0|exec_command|git|3",
		"call_x:1|mcp__context_mode__ctx_batch_execute||3",
		"call_x:2|exec_command|ls|4",
		"call_y|spawn_agent|explorer|7",
		"call_z|exec||1",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if r := place("mcp__context_mode__ctx_batch_execute", ""); r.Group != "mcp:context_mode" {
		t.Errorf("Codex's context-mode server: %+v", r)
	}
}

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
