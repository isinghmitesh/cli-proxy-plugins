package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// A client sends the whole conversation with every request. The newest turn
// holds the results of the tool calls the model asked for in the turn before,
// so each finished call shows up once as "just answered". The plugin reads
// only that tail, plus the tool definitions, and never stores message text.

// call is one tool call whose result the client sends in this request.
type call struct {
	ID     string // the call's ID, or a stand-in built from its position when the format has none
	Name   string // the tool's name as the model sees it
	Detail string // skill name, subagent type or shell program; empty for other tools
	Bytes  int    // size of the result the client sends back to the model
	Error  bool   // it ran and failed
	Denied string // it didn't run, and why: prompt, auto, rule or hook
}

// offered is one tool definition the client sends with a request.
type offered struct {
	Name  string `json:"n"`
	Bytes int    `json:"b"` // size of its JSON definition, which every request repeats
}

type scanned struct {
	Calls       []call
	Tools       []offered
	Commands    []string // slash commands in the newest user message
	CommandsKey string   // tells a resent message from a new one
	Session     string   // the client's own session ID; empty when it sends none
}

type requestBody struct {
	Messages []json.RawMessage `json:"messages"`
	Input    json.RawMessage   `json:"input"`
	Contents []json.RawMessage `json:"contents"`
	Tools    []json.RawMessage `json:"tools"`
	// The Antigravity format wraps a Gemini request.
	Request *struct {
		Contents  []json.RawMessage `json:"contents"`
		Tools     []json.RawMessage `json:"tools"`
		SessionID string            `json:"sessionId"`
	} `json:"request"`
	Metadata       json.RawMessage `json:"metadata"`
	PromptCacheKey string          `json:"prompt_cache_key"`
	ConversationID string          `json:"conversation_id"`
}

// scanRequest reads one request body in any format the core accepts:
// Anthropic Messages, OpenAI Responses, OpenAI Chat Completions, Gemini and
// Antigravity.
func scanRequest(body []byte, headers http.Header) (scanned, error) {
	var r requestBody
	if err := json.Unmarshal(body, &r); err != nil {
		return scanned{}, err
	}
	var s scanned
	switch {
	case r.Request != nil && len(r.Request.Contents) > 0:
		s.Calls = geminiCalls(r.Request.Contents)
		s.Tools = geminiTools(r.Request.Tools)
	case len(r.Contents) > 0:
		s.Calls = geminiCalls(r.Contents)
		s.Tools = geminiTools(r.Tools)
	case len(r.Input) > 0 && r.Input[0] == '[':
		var items []json.RawMessage
		if err := json.Unmarshal(r.Input, &items); err != nil {
			return scanned{}, fmt.Errorf("input: %w", err)
		}
		s.Calls = responsesCalls(items)
		s.Tools = flatTools(r.Tools)
	case len(r.Messages) > 0:
		s.Calls, s.Commands, s.CommandsKey = messagesCalls(r.Messages)
		s.Tools = flatTools(r.Tools)
	default:
		s.Tools = flatTools(r.Tools)
	}
	s.Session = sessionID(headers, &r)
	return s, nil
}

// ---------- Anthropic Messages and OpenAI Chat Completions ----------

type message struct {
	Role      string          `json:"role"`
	Content   json.RawMessage `json:"content"`
	ToolCalls []struct {
		ID       string `json:"id"`
		Function struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		} `json:"function"`
	} `json:"tool_calls"`
	ToolCallID string `json:"tool_call_id"`
}

type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
	Source    *struct {
		Data string `json:"data"`
	} `json:"source"`
}

func messagesCalls(msgs []json.RawMessage) (calls []call, commands []string, commandsKey string) {
	n := len(msgs)
	var last message
	if json.Unmarshal(msgs[n-1], &last) != nil {
		return nil, nil, ""
	}
	switch last.Role {
	case "user":
		// Anthropic: the results are tool_result blocks in the newest user
		// message, and the calls are tool_use blocks in the message before it.
		blocks, text := contentBlocks(last.Content)
		commands = slashCommands(text)
		if len(commands) > 0 {
			// The same command typed twice is the same text at a new position.
			commandsKey = fmt.Sprintf("%s:%d", shortHash(msgs[n-1]), n)
		}
		if n < 2 {
			return nil, commands, commandsKey
		}
		var prev message
		if json.Unmarshal(msgs[n-2], &prev) != nil {
			return nil, commands, commandsKey
		}
		asked, _ := contentBlocks(prev.Content)
		uses := map[string]block{}
		for _, b := range asked {
			if b.Type == "tool_use" && b.ID != "" {
				uses[b.ID] = b
			}
		}
		for _, b := range blocks {
			if b.Type != "tool_result" {
				continue
			}
			u, ok := uses[b.ToolUseID]
			if !ok {
				continue
			}
			size, head := result(b.Content)
			c := call{ID: b.ToolUseID, Name: u.Name, Detail: detailFor(u.Name, u.Input), Bytes: size, Error: b.IsError}
			// Claude Code marks a call it didn't run as an error result.
			if b.IsError {
				if c.Denied = denial(head); c.Denied != "" {
					c.Error = false
				}
			}
			calls = append(calls, c)
		}
	case "tool":
		// Chat Completions: one role "tool" message per result, after the
		// assistant message that asked for them.
		results := map[string]message{}
		i := n - 1
		for ; i >= 0; i-- {
			var m message
			if json.Unmarshal(msgs[i], &m) != nil || m.Role != "tool" {
				break
			}
			results[m.ToolCallID] = m
		}
		if i < 0 {
			return nil, nil, ""
		}
		var asst message
		if json.Unmarshal(msgs[i], &asst) != nil {
			return nil, nil, ""
		}
		for _, tc := range asst.ToolCalls {
			r, ok := results[tc.ID]
			if !ok {
				continue
			}
			id := tc.ID
			if id == "" {
				id = "chat:" + shortHash(msgs[i])
			}
			args := jsonString(tc.Function.Arguments)
			size, head := result(r.Content)
			calls = append(calls, call{ID: id, Name: tc.Function.Name, Detail: detailFor(tc.Function.Name, json.RawMessage(args)), Bytes: size, Denied: denial(head)})
		}
	}
	return calls, commands, commandsKey
}

// contentBlocks reads message content, which is either a string or a list of
// blocks, and returns the blocks and the text.
func contentBlocks(raw json.RawMessage) ([]block, string) {
	if len(raw) == 0 {
		return nil, ""
	}
	if raw[0] == '"' {
		var s string
		_ = json.Unmarshal(raw, &s)
		return nil, s
	}
	var blocks []block
	if json.Unmarshal(raw, &blocks) != nil {
		return nil, ""
	}
	var text strings.Builder
	for _, b := range blocks {
		if b.Type == "text" || b.Type == "input_text" {
			text.WriteString(b.Text)
			text.WriteByte('\n')
		}
	}
	return blocks, text.String()
}

// result reads a tool result as the model sees it: its size, counting the
// text and the encoded data of any image, and the start of its text.
func result(raw json.RawMessage) (int, string) {
	if len(raw) == 0 {
		return 0, ""
	}
	switch raw[0] {
	case '"':
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return len(s), clip(s, headSize)
		}
	case '[':
		var blocks []block
		if json.Unmarshal(raw, &blocks) == nil {
			n, head := 0, ""
			for _, b := range blocks {
				n += len(b.Text)
				if b.Source != nil {
					n += len(b.Source.Data)
				}
				if len(head) < headSize && b.Text != "" {
					head = clip(head+b.Text+"\n", headSize)
				}
			}
			return n, head
		}
	}
	return len(raw), ""
}

// headSize is how much of a result denial reads. Agents put the reason first.
const headSize = 400

// denial says whether a result is an agent's message for a call it didn't
// run, and who stopped it:
//
//	prompt  the user said no when the agent asked
//	auto    Claude Code's auto mode classifier denied it
//	rule    a permission rule or approval setting denied it, or it needed
//	        a permission nobody had granted
//	hook    a PreToolUse hook blocked it
func denial(head string) string {
	t := strings.TrimSpace(head)
	switch {
	case t == "":
		return ""
	case strings.HasPrefix(t, "The user doesn't want to proceed with this tool use"):
		return "prompt"
	case strings.HasPrefix(t, "Permission for this action was denied by the Claude Code auto mode classifier"):
		return "auto"
	case strings.HasPrefix(t, "Permission to use ") && strings.Contains(t, " has been denied"),
		strings.Contains(t, "granted it yet"),
		strings.Contains(t, "rejected by user approval settings"):
		return "rule"
	case strings.HasPrefix(t, "PreToolUse:") && strings.Contains(t, "hook"):
		return "hook"
	// Codex: "exec command rejected by user", "patch rejected by user".
	case len(t) < 200 && (strings.Contains(t, "rejected by user") || strings.Contains(t, "declined by user")):
		return "prompt"
	}
	return ""
}

var commandNameRe = regexp.MustCompile(`<command-name>\s*/?([^<\s]+)\s*</command-name>`)

// slashCommands finds the commands Claude Code records when the user types
// one, as <command-name>/review</command-name>.
func slashCommands(text string) []string {
	if !strings.Contains(text, "<command-name>") {
		return nil
	}
	var out []string
	for _, m := range commandNameRe.FindAllStringSubmatch(text, 4) {
		out = append(out, "/"+m[1])
	}
	return out
}

// ---------- OpenAI Responses (Codex) ----------

type item struct {
	Type      string          `json:"type"`
	Role      string          `json:"role"`
	CallID    string          `json:"call_id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	Input     json.RawMessage `json:"input"`
	Action    json.RawMessage `json:"action"`
	Output    json.RawMessage `json:"output"`
}

// responsesCalls reads the items after the newest message. Codex sends each
// call and its output there until the model answers in text.
func responsesCalls(items []json.RawMessage) []call {
	start := len(items)
	parsed := make([]item, len(items))
	for start > 0 {
		var it item
		if json.Unmarshal(items[start-1], &it) != nil || it.Type == "message" || it.Type == "" {
			break
		}
		start--
		parsed[start] = it
	}
	asked := map[string]item{}
	for _, it := range parsed[start:] {
		switch it.Type {
		case "function_call", "custom_tool_call", "local_shell_call":
			asked[it.CallID] = it
		}
	}
	var calls []call
	for _, it := range parsed[start:] {
		switch it.Type {
		case "function_call_output", "custom_tool_call_output", "local_shell_call_output":
		default:
			continue
		}
		a, ok := asked[it.CallID]
		if !ok {
			continue
		}
		name, args := a.Name, json.RawMessage(jsonString(a.Arguments))
		switch a.Type {
		case "custom_tool_call":
			args = a.Input
			if s := jsonString(a.Input); s != "" {
				args = json.RawMessage(s)
			}
		case "local_shell_call":
			name, args = "local_shell", a.Action
		}
		bytes, head, failed := responsesOutput(it.Output)
		denied := denial(head)
		if denied != "" {
			failed = false
		}
		// Codex's code mode runs a JavaScript snippet that calls the real
		// tools. Each of those counts, and the snippet's output is shared out
		// among them. The last one gets the snippet's failure or denial, since
		// that is where it stopped.
		if nested := codeCalls(a.Type, name, args); len(nested) > 0 {
			for i, n := range nested {
				last := i == len(nested)-1
				c := call{ID: fmt.Sprintf("%s:%d", it.CallID, i), Name: n.name, Detail: detailFor(n.name, n.args), Bytes: bytes / len(nested)}
				if last {
					c.Bytes += bytes % len(nested)
					c.Error, c.Denied = failed, denied
				}
				calls = append(calls, c)
			}
			continue
		}
		calls = append(calls, call{ID: it.CallID, Name: name, Detail: detailFor(name, args), Bytes: bytes, Error: failed, Denied: denied})
	}
	return calls
}

type codeCall struct {
	name string
	args json.RawMessage
}

var toolsCallRe = regexp.MustCompile(`\btools\.([A-Za-z_][A-Za-z0-9_]*)\s*\(`)

// codeCalls finds the tools a Codex code-mode snippet calls, written as
// await tools.exec_command({"cmd": "git status"}). Codex names its code
// tool exec and sends the snippet as the input of a custom tool call.
func codeCalls(kind, name string, src json.RawMessage) []codeCall {
	if kind != "custom_tool_call" || name != "exec" {
		return nil
	}
	code := string(src)
	var out []codeCall
	for _, m := range toolsCallRe.FindAllStringSubmatchIndex(code, 64) {
		out = append(out, codeCall{name: code[m[2]:m[3]], args: objectArg(code[m[1]:])})
	}
	return out
}

var cmdFieldRe = regexp.MustCompile(`["']?(?:cmd|command)["']?\s*:\s*(?:"((?:[^"\\]|\\.)*)"|'((?:[^'\\]|\\.)*)')`)

// objectArg reads the object literal a call starts with. Codex writes it as
// JSON; for a JavaScript literal it keeps just the command, which is all
// detailFor needs.
func objectArg(rest string) json.RawMessage {
	rest = strings.TrimLeft(rest, " \t\n")
	if !strings.HasPrefix(rest, "{") {
		return nil
	}
	depth, quote, escaped := 0, byte(0), false
	for i := 0; i < len(rest); i++ {
		c := rest[i]
		switch {
		case escaped:
			escaped = false
		case quote != 0:
			if c == '\\' {
				escaped = true
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				obj := rest[:i+1]
				if json.Valid([]byte(obj)) {
					return json.RawMessage(obj)
				}
				m := cmdFieldRe.FindStringSubmatch(obj)
				if m == nil {
					return nil
				}
				cmd := m[2]
				if m[1] != "" {
					if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &cmd); err != nil {
						cmd = m[1]
					}
				}
				raw, _ := json.Marshal(map[string]string{"cmd": strings.ReplaceAll(cmd, `\'`, "'")})
				return raw
			}
		}
	}
	return nil
}

// responsesOutput sizes a call output, which is a string, a list of content
// items or an object with content and success.
func responsesOutput(raw json.RawMessage) (int, string, bool) {
	if len(raw) > 0 && raw[0] == '{' {
		var o struct {
			Content json.RawMessage `json:"content"`
			Success *bool           `json:"success"`
		}
		if json.Unmarshal(raw, &o) == nil {
			size, head := result(o.Content)
			return size, head, o.Success != nil && !*o.Success
		}
	}
	size, head := result(raw)
	return size, head, false
}

// ---------- Gemini and Antigravity ----------

type geminiContent struct {
	Role  string `json:"role"`
	Parts []struct {
		FunctionCall *struct {
			ID   string          `json:"id"`
			Name string          `json:"name"`
			Args json.RawMessage `json:"args"`
		} `json:"functionCall"`
		FunctionResponse *struct {
			ID       string          `json:"id"`
			Name     string          `json:"name"`
			Response json.RawMessage `json:"response"`
		} `json:"functionResponse"`
	} `json:"parts"`
}

// geminiCalls matches the function responses in the newest content to the
// function calls in the one before it, by ID when there is one, otherwise by
// name in order.
func geminiCalls(contents []json.RawMessage) []call {
	n := len(contents)
	if n < 2 {
		return nil
	}
	var last, prev geminiContent
	if json.Unmarshal(contents[n-1], &last) != nil || json.Unmarshal(contents[n-2], &prev) != nil {
		return nil
	}
	turn := shortHash(append(append([]byte{}, contents[n-2]...), contents[n-1]...))
	type asked struct {
		id, name string
		args     json.RawMessage
		used     bool
	}
	var calls []asked
	for _, p := range prev.Parts {
		if fc := p.FunctionCall; fc != nil {
			calls = append(calls, asked{id: fc.ID, name: fc.Name, args: fc.Args})
		}
	}
	var out []call
	for i, p := range last.Parts {
		fr := p.FunctionResponse
		if fr == nil {
			continue
		}
		var match *asked
		for j := range calls {
			c := &calls[j]
			if c.used || (fr.ID != "" && c.id != "" && c.id != fr.ID) || (c.name != fr.Name && fr.Name != "") {
				continue
			}
			match = c
			break
		}
		if match == nil {
			continue
		}
		match.used = true
		id := fr.ID
		if id == "" {
			// No ID: the call and its response, which a retry resends unchanged
			// and another chat almost never repeats.
			id = fmt.Sprintf("gemini:%s:%d", turn, i)
		}
		failed := false
		var resp struct {
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(fr.Response, &resp) == nil && len(resp.Error) > 0 && string(resp.Error) != "null" {
			failed = true
		}
		out = append(out, call{ID: id, Name: match.name, Detail: detailFor(match.name, match.args), Bytes: len(fr.Response), Error: failed})
	}
	return out
}

func geminiTools(raw []json.RawMessage) []offered {
	var out []offered
	for _, t := range raw {
		var groups map[string]json.RawMessage
		if json.Unmarshal(t, &groups) != nil {
			continue
		}
		keys := make([]string, 0, len(groups))
		for k := range groups {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			v := groups[k]
			if k != "functionDeclarations" && k != "function_declarations" {
				out = append(out, offered{Name: k, Bytes: len(v)})
				continue
			}
			var decls []json.RawMessage
			if json.Unmarshal(v, &decls) != nil {
				continue
			}
			for _, d := range decls {
				var named struct {
					Name string `json:"name"`
				}
				if json.Unmarshal(d, &named) == nil && named.Name != "" {
					out = append(out, offered{Name: named.Name, Bytes: len(d)})
				}
			}
		}
	}
	return out
}

// flatTools reads tool definitions in the Anthropic, Responses and Chat
// Completions shapes. Hosted tools such as web_search have only a type.
func flatTools(raw []json.RawMessage) []offered {
	var out []offered
	for _, t := range raw {
		var d struct {
			Name     string `json:"name"`
			Type     string `json:"type"`
			Function *struct {
				Name string `json:"name"`
			} `json:"function"`
		}
		if json.Unmarshal(t, &d) != nil {
			continue
		}
		name := d.Name
		if name == "" && d.Function != nil {
			name = d.Function.Name
		}
		if name == "" {
			name = d.Type
		}
		if name != "" {
			out = append(out, offered{Name: name, Bytes: len(t)})
		}
	}
	return out
}

// ---------- details ----------

// shellTools are the tools that run a shell command, across Claude Code,
// Codex, Gemini CLI and Chat Completions clients.
var shellTools = map[string]bool{
	"Bash": true, "bash": true, "shell": true, "shell_command": true, "exec_command": true,
	"local_shell": true, "run_shell_command": true, "run_terminal_cmd": true, "run_command": true,
}

func isShell(name string) bool { return shellTools[name] }

// isAgent says whether a tool starts a subagent: Claude Code's Agent, which
// was called Task, and Codex's spawn_agent.
func isAgent(name string) bool { return name == "Agent" || name == "Task" || name == "spawn_agent" }

// detailFor names what a call did when the tool name alone doesn't say: the
// program a shell call ran, the skill a Skill call loaded or the subagent
// type an Agent call started.
func detailFor(name string, input json.RawMessage) string {
	switch {
	case isShell(name):
		var in struct {
			Command json.RawMessage `json:"command"`
			Cmd     json.RawMessage `json:"cmd"`
		}
		if json.Unmarshal(input, &in) != nil {
			return ""
		}
		cmd := commandLine(in.Command)
		if cmd == "" {
			cmd = commandLine(in.Cmd)
		}
		return program(cmd)
	case name == "Skill":
		var in struct {
			Skill   string `json:"skill"`
			Command string `json:"command"`
		}
		if json.Unmarshal(input, &in) != nil {
			return ""
		}
		s := strings.TrimPrefix(strings.TrimSpace(in.Skill), "/")
		if s == "" {
			s = strings.TrimPrefix(strings.TrimSpace(in.Command), "/")
		}
		return clip(s, 80)
	case isAgent(name):
		var in struct {
			Type      string `json:"subagent_type"`
			AgentType string `json:"agent_type"`
		}
		if json.Unmarshal(input, &in) != nil {
			return ""
		}
		if t := strings.TrimSpace(in.Type + in.AgentType); t != "" {
			return clip(t, 80)
		}
		return "general-purpose"
	}
	return ""
}

// commandLine reads a shell command given as a string or as an argv list such
// as ["bash", "-lc", "git status"].
func commandLine(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	if raw[0] == '"' {
		return jsonString(raw)
	}
	var argv []string
	if json.Unmarshal(raw, &argv) != nil || len(argv) == 0 {
		return ""
	}
	if len(argv) >= 3 {
		switch base(argv[0]) {
		case "bash", "sh", "zsh", "pwsh", "powershell", "cmd", "cmd.exe":
			return argv[len(argv)-1]
		}
	}
	return strings.Join(argv, " ")
}

var assignmentRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// notPrograms are words that start a simple command without naming the
// program the call is about: directory changes, variables, tests and loop
// headers. program moves on to the next command.
var notPrograms = map[string]bool{
	"cd": true, "pushd": true, "popd": true, "export": true, "unset": true, "set": true, "source": true, ".": true,
	"true": true, "false": true, "local": true, "declare": true, "readonly": true, "shift": true, "trap": true, "wait": true,
	"for": true, "while": true, "until": true, "case": true, "select": true, "[": true, "[[": true, "test": true,
	"done": true, "fi": true, "esac": true, "}": true, ")": true, "return": true, "exit": true, "break": true, "continue": true,
}

// prefixWords come before the program in the same simple command.
var prefixWords = map[string]bool{
	"if": true, "then": true, "do": true, "else": true, "elif": true, "{": true, "(": true, "!": true,
	"sudo": true, "time": true, "nice": true, "nohup": true, "command": true, "exec": true, "env": true, "xargs": true,
}

// program is the first real program a command line runs. It skips cd,
// variable assignments, loop headers and wrappers such as sudo or timeout.
// rtk commands keep their subcommand, as in "rtk git".
func program(cmd string) string {
	for _, words := range simpleCommands(cmd, 12) {
		i, wrapped := 0, false
	prefix:
		for i < len(words) {
			w := strings.TrimLeft(words[i], "({")
			switch {
			case w == "" || assignmentRe.MatchString(w) || (wrapped && strings.HasPrefix(w, "-")):
				i++
			case strings.HasSuffix(w, "()") || strings.HasSuffix(w, "(){") || strings.HasSuffix(w, "(){}"):
				// A function definition: the program is in its body.
				i++
			case prefixWords[w]:
				i++
				wrapped = w != "if" && w != "then" && w != "do" && w != "else" && w != "elif" && w != "!"
			case w == "timeout" || w == "gtimeout":
				// timeout [flags] <duration> <program>
				for i++; i < len(words) && strings.HasPrefix(words[i], "-"); i++ {
				}
				i++
			default:
				break prefix
			}
		}
		if i >= len(words) {
			continue
		}
		p := base(strings.TrimLeft(words[i], "({"))
		if p == "" || notPrograms[p] {
			continue
		}
		if p == "rtk" {
			for _, w := range words[i+1:] {
				if !strings.HasPrefix(w, "-") {
					return "rtk " + clip(base(w), 40)
				}
			}
		}
		return clip(p, 40)
	}
	return ""
}

// simpleCommands splits a command line into at most max simple commands and
// their words, the way a shell would: quotes, backslashes, $(...) and
// backticks keep their contents in one word, and ;, &&, ||, |, & and newlines
// end a command. Redirections such as 2>&1 stay in their word.
func simpleCommands(cmd string, max int) [][]string {
	var out [][]string
	var words []string
	var w strings.Builder
	inWord, quote, depth, tick := false, rune(0), 0, false
	endWord := func() {
		if inWord {
			words = append(words, w.String())
			w.Reset()
			inWord = false
		}
	}
	endCmd := func() {
		endWord()
		if len(words) > 0 {
			out = append(out, words)
			words = nil
		}
	}
	rs := []rune(cmd)
	for i := 0; i < len(rs) && len(out) < max; i++ {
		r := rs[i]
		switch {
		case quote == '\'':
			if r == '\'' {
				quote = 0
			} else {
				w.WriteRune(r)
			}
			continue
		case quote == '"':
			if r == '"' {
				quote = 0
			} else if r == '\\' && i+1 < len(rs) {
				i++
				w.WriteRune(rs[i])
			} else {
				w.WriteRune(r)
			}
			continue
		case depth > 0 || tick:
			w.WriteRune(r)
			switch {
			case tick && r == '`':
				tick = false
			case depth > 0 && r == '(':
				depth++
			case depth > 0 && r == ')':
				depth--
			}
			continue
		}
		switch r {
		case '\'', '"':
			quote, inWord = r, true
		case '\\':
			if i+1 < len(rs) {
				i++
				if rs[i] != '\n' {
					w.WriteRune(rs[i])
					inWord = true
				}
			}
		case ' ', '\t', '\r':
			endWord()
		case '&':
			if (i > 0 && rs[i-1] == '>') || (i+1 < len(rs) && rs[i+1] == '>') {
				w.WriteRune(r)
				inWord = true
			} else {
				endCmd()
			}
		case ';', '\n', '|':
			endCmd()
		case '$':
			w.WriteRune(r)
			inWord = true
			if i+1 < len(rs) && rs[i+1] == '(' {
				i++
				w.WriteRune('(')
				depth = 1
			}
		case '`':
			w.WriteRune(r)
			inWord, tick = true, true
		default:
			w.WriteRune(r)
			inWord = true
		}
	}
	if len(out) < max {
		endCmd()
	}
	return out
}

func base(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		p = p[i+1:]
	}
	return p
}

func jsonString(raw json.RawMessage) string {
	if len(raw) == 0 || raw[0] != '"' {
		return ""
	}
	var s string
	_ = json.Unmarshal(raw, &s)
	return s
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func shortHash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

// ---------- sessions ----------

var legacyClaudeSessionRe = regexp.MustCompile(`_session_([0-9A-Za-z-]{8,})`)

// sessionID finds the client's session ID the way the core's session
// affinity does: Claude Code and Codex headers first, then IDs in the body.
func sessionID(h http.Header, r *requestBody) string {
	for _, k := range []string{"X-Claude-Code-Session-Id", "Session_id", "Session-Id", "X-Http-Session-Id", "X-Session-Id", "X-Conversation-Id"} {
		if v := headerValue(h, k); v != "" {
			return v
		}
	}
	if len(r.Metadata) > 0 && r.Metadata[0] == '{' {
		var md struct {
			UserID string `json:"user_id"`
		}
		if json.Unmarshal(r.Metadata, &md) == nil && md.UserID != "" {
			if strings.HasPrefix(md.UserID, "{") {
				var u struct {
					SessionID string `json:"session_id"`
				}
				if json.Unmarshal([]byte(md.UserID), &u) == nil && u.SessionID != "" {
					return u.SessionID
				}
			} else if m := legacyClaudeSessionRe.FindStringSubmatch(md.UserID); m != nil {
				return m[1]
			}
		}
	}
	if r.Request != nil && r.Request.SessionID != "" {
		return r.Request.SessionID
	}
	if r.PromptCacheKey != "" {
		return r.PromptCacheKey
	}
	return r.ConversationID
}

func headerValue(h http.Header, name string) string {
	for k, vs := range h {
		if strings.EqualFold(k, name) && len(vs) > 0 {
			return strings.TrimSpace(vs[0])
		}
	}
	return ""
}

// clientName names the agent from its User-Agent.
func clientName(h http.Header) string {
	ua := headerValue(h, "User-Agent")
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "claude-cli") || strings.Contains(l, "claude-code"):
		return "Claude Code"
	case strings.Contains(l, "codex"):
		return "Codex"
	case strings.Contains(l, "antigravity"):
		return "Antigravity"
	case strings.Contains(l, "geminicli") || strings.Contains(l, "gemini-cli"):
		return "Gemini CLI"
	case strings.Contains(l, "opencode"):
		return "OpenCode"
	case ua == "":
		return "Unknown"
	}
	if i := strings.IndexAny(ua, "/ "); i > 0 {
		ua = ua[:i]
	}
	return clip(ua, 40)
}
