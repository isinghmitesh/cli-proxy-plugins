package main

import "strings"

// Groups on the usage page:
//
//	plugin:<name>  a Claude Code plugin: its MCP tools, plus the skills,
//	               subagents and slash commands named "<name>:..."
//	mcp:<server>   an MCP server that doesn't come from a plugin
//	builtin        the agent's own tools, such as Bash or Read
//	commands       slash commands that don't come from a plugin
const (
	groupBuiltin  = "builtin"
	groupCommands = "commands"
)

// row is where one recorded call or offered tool goes on the page.
type row struct {
	Group string // group ID
	Key   string // the row within the group
	Name  string // what the page shows
	Kind  string // tool, skill, agent or command
}

// place puts a tool name and its detail in a group. Skills, subagents and
// slash commands named "<plugin>:<name>" count toward that plugin, so a
// plugin's row covers everything it adds.
func place(tool, detail string) row {
	if strings.HasPrefix(tool, "/") {
		if p, _, ok := strings.Cut(tool[1:], ":"); ok && p != "" {
			return row{Group: "plugin:" + p, Key: tool, Name: tool, Kind: "command"}
		}
		return row{Group: groupCommands, Key: tool, Name: tool, Kind: "command"}
	}
	if p, name, ok := strings.Cut(detail, ":"); ok && p != "" {
		switch tool {
		case "Skill":
			return row{Group: "plugin:" + p, Key: "skill:" + detail, Name: name, Kind: "skill"}
		case "Agent", "Task", "spawn_agent":
			return row{Group: "plugin:" + p, Key: "agent:" + detail, Name: name, Kind: "agent"}
		}
	}
	g, name := groupOf(tool)
	return row{Group: g, Key: tool, Name: name, Kind: "tool"}
}

// groupOf reads the group from a tool name. Claude Code names MCP tools
// mcp__<server>__<tool>, and a plugin's servers mcp__plugin_<plugin>_<server>__<tool>.
// Codex names them <server>__<tool>.
func groupOf(tool string) (group, name string) {
	if rest, ok := strings.CutPrefix(tool, "mcp__"); ok {
		server, t, ok := strings.Cut(rest, "__")
		if !ok {
			return "mcp:" + rest, rest
		}
		if pl, ok := strings.CutPrefix(server, "plugin_"); ok {
			if p, _, ok := strings.Cut(pl, "_"); ok && p != "" {
				return "plugin:" + p, t
			}
			return "plugin:" + pl, t
		}
		return "mcp:" + server, t
	}
	if server, t, ok := strings.Cut(tool, "__"); ok && server != "" && t != "" {
		return "mcp:" + server, t
	}
	return groupBuiltin, tool
}

// callsByName says whether an agent calls each tool by the name in its
// definition, so a tool without calls is one it didn't use. Codex doesn't: it
// offers some tools as a group and runs others from a code snippet, and those
// calls carry the inner tool's name. Codex also runs inside apps that send
// their own agent name, so any agent not listed here may be Codex.
func callsByName(client string) bool {
	switch client {
	case "Claude Code", "Gemini CLI", "Antigravity", "OpenCode":
		return true
	}
	return false
}

// hosted says whether the model provider runs a tool itself. The plugin sees
// the definition and never a result, so it can't tell whether it was called.
func hosted(tool string) bool {
	switch tool {
	case "advisor", "code_execution", "mcp_toolset", "tool_search_tool_bm25", "tool_search_tool_regex", "web_fetch", // Claude
		"code_interpreter", "computer_use_preview", "custom", "file_search", "image_generation", "mcp", "tool_search", // OpenAI
		"codeExecution", "computerUse", "computer_use", "enterpriseWebSearch", "enterprise_web_search", "fileSearch", "googleMaps", "google_maps",
		"googleSearch", "google_search", "googleSearchRetrieval", "google_search_retrieval", "urlContext", "url_context": // Gemini
		return true
	}
	return strings.HasPrefix(tool, "web_search") // also web_search_preview and dated versions
}
