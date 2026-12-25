# Pulls Weight

Pulls Weight is a [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) plugin that shows which tools coding agents use across every chat that goes through the proxy, and which ones they carry without using. It works with the plain core and with EasyCLIProxyAPI, which runs the same core.

It reads Claude Code, Codex, Gemini CLI, Antigravity and Chat Completions clients, and counts:

- Calls to each built-in tool, such as Bash, Read or Codex's shell.
- Calls to each MCP server and to each Claude Code plugin, such as context-mode. A plugin's row includes its MCP tools and the skills, subagents and slash commands named `<plugin>:...`.
- The program each shell call ran, such as `git` or `go`.
- Skills, subagent types and slash commands.
- How many chats used each one in the chosen range, out of the chats whose agent offered it. Subagents share their chat and get fewer tools, so a chat counts the largest set of tools it was offered.
- The size of each result the agent sent back to the model, and how many calls failed.
- The size of each tool's definition, which the agent sends with every request, and when the tool was last called. A tool nobody called in 30 days is dead weight, and the report says what it cost. See [Dead weight](#dead-weight).
- Calls the agent asked for and didn't run, marked "not approved", by tool, agent and reason. See [Not approved](#not-approved).
- With the reporter that [Fair Share](../fairshare)'s setup installs, the shell commands rtk rewrote on each teammate's computer and the tokens it saved, and what context-mode kept out of the model's context there. See [rtk and context-mode](#rtk-and-context-mode).

With Fair Share installed, the page names each person and can show one person's usage.

## Dead weight

A tool is dead weight when an agent offered it to the model in the last 30 days and nobody called it in that time. These 30 days end now, whatever time the page shows. A tool someone used last week isn't dead weight in the 24-hour view. A tool nobody used is listed there even if no chat was offered it today.

A plugin or MCP server is dead weight when nobody called any of its tools, skills, subagents or commands. If only some of a server's tools went unused, those tools are dead weight and the server isn't. The total counts each unused tool once and doesn't add its server again. If you choose a person, only that person's chats count.

For each unused tool the report gives the size of its definition and two costs:

- The definition's bytes once for each chat that was offered it, for the first time the chat sends it.
- The definition's bytes for every later request of those chats.

Both costs are estimates. The plugin assumes that every request of a chat carried the largest set of tools the chat was offered. Subagents get fewer tools, so chats that use them come out too high. The plugin keeps one request count per chat. If a chat began before the 30 days, the plugin spreads its requests evenly over the chat's life and counts the part inside them.

Claude Code calls an MCP tool `mcp__github__get_issue`. Codex does too or calls it `github__get_issue`, depending on its version and settings. Both are one tool with one row, which has the sum of all agents and opens to the numbers of each name. It isn't dead weight if somebody called it by either name. An agent that sends the definition and never calls the tool still pays for it. That cost is in the total, and the row and the list say "unused in" with the agent's name. The number of unused tools doesn't include such a tool.

The plugin joins two names only if they differ in nothing but the `mcp__`. If an agent sends both in one request, they are two tools and stay apart. Gemini CLI writes `mcp_github_get_issue` and OpenCode `github_get_issue`, which doesn't say where the server's name ends, so those stay apart too. The database keeps every name as the agent wrote it.

The plugin calls a tool unused only when it would have seen the calls. Claude Code, Gemini CLI, Antigravity and OpenCode call each tool by the name in its definition. Codex offers some tools as a group and runs others from a code snippet, so a tool it used can look unused. Codex also runs inside apps that send their own name. So the plugin never marks a tool or server as dead weight if Codex or an agent it doesn't know was offered it. The same goes for tools the model provider runs itself, such as `web_search`. If the plugin saw no call to such a tool, its row says "no call seen". The text behind the eye of "Dead weight" says how many there are and what they cost.

## Not approved

Agents tell the model when they didn't run a call, and the plugin reads that answer:

| Reason | What the agent sent back |
| --- | --- |
| Said no | Claude Code: "The user doesn't want to proceed with this tool use". Codex: "... rejected by user". |
| Auto mode | Claude Code: "Permission for this action was denied by the Claude Code auto mode classifier". |
| Rule | Claude Code: "Permission to use ... has been denied", or a permission nobody granted in non-interactive mode. Codex: "rejected by user approval settings". |
| Hook | Claude Code: "PreToolUse:... hook ..." when a hook blocked the call, for example context-mode sending `curl` to its own tool. |

These calls count as calls, not as failures. A tool that people keep saying yes to at the prompt doesn't show here, because the agent sends the result as usual.

## rtk and context-mode

Two tools that many of us run work through agent hooks on the teammate's computer, where the proxy can't see them:

- rtk rewrites shell commands after the model asks for them, for example `git status` to `rtk git status`, and filters their output. The agent then sends the model's own `git status` back with the result, so the proxy never sees the rewrite. rtk logs each rewrite and its token savings in `history.db`.
- context-mode sends big file reads, command output and web pages to its sandbox instead of the model, and logs how many bytes each tool call produced and how many went to the model. context-mode 2 keeps a database per project in `~/.context-mode/projects` (or `$CONTEXT_MODE_DATA_DIR/projects`). Earlier versions keep session logs under `~/.claude/context-mode/sessions`. Its MCP tool calls do reach the proxy and show under Plugins and MCP servers.

[local-report.sh](local-report.sh) sends what those logs say to the plugin. The setup command of [Fair Share](../fairshare) 0.12.0 or newer installs it as a Claude Code Stop hook when the proxy runs Pulls Weight, rtk or context-mode is there, and `sqlite3` 3.38 or newer is installed. After each turn it starts in the background, reads what is new since its last run, and sends it in an `X-Pulls-Weight-Report` header on a model list request with the teammate's own key. The core checks the key, a model list costs nothing and counts toward no limit, and a proxy without Pulls Weight answers it as a plain model list. The first run sends the last 30 days, which for a heavy rtk user is a few thousand requests over several minutes. Each background run adds a line to `~/.config/pullsweight/report.log`, such as `sent 3 reports` or why it sent nothing. `sh ~/.config/pullsweight/local-report.sh --now` runs it in the terminal.

From rtk, for each command its hook saw, it sends when, the session, whether rtk rewrote it, the first 120 characters of the command and the tool call ID. The plugin keeps only the program and the counts. It also sends rtk's token savings for each hour with new commands. From context-mode it sends, per hour, session and tool (context-mode 2) or event type (earlier versions), how many times and how many bytes. For context-mode 2 it counts calls the way its own `ctx_stats` does: the bytes kept out are what a tool produced minus what went to the model, and `ctx_stats` calls and cost rows don't count. Savings arrive as each hour's full totals, so an hour sent again replaces the old numbers, and an rtk command counts once, by its tool call ID. Sending rows again after a reinstall changes nothing.

The page shows the share of shell commands rtk rewrote, by program and person, the chats where it rewrote something, the tokens rtk says it saved, and who has sent reports and who hasn't. Its context-mode panel shows the bytes context-mode kept out of context, by tool or by what it redirected. The report also adds both up as saved tokens, per hour for the last 24 hours, per day for the longer ranges, and per person. rtk counts tokens itself. For context-mode the plugin divides the bytes by 4, because a token is about 4 bytes. A person whose computer never sent a report has no number instead of 0. If the reports stopped, the page says when the last one came. A teammate who ran Fair Share's setup before the proxy had both Pulls Weight and Fair Share 0.12.0 runs it again to get the reporter. Windows has no reporter yet.

## What it can't see

The plugin sees what the agent sends to the model, plus what the local reporter sends.

- When a Codex request continues an earlier response with `previous_response_id` and carries only the new outputs, the plugin can't name those calls and skips them.
- A tool call counts when its result goes back to the model. A chat that stops during a tool call, before the next request, doesn't count that call.
- The plugin reads requests from a queue beside the request path, so it never slows a request down. If 64 requests or 64 MB of request bodies are already waiting, the next ones go uncounted, and the page says how many.
- When the core loads another version of the plugin without a restart, the old version saves its counts and stops before the new one starts. Requests that arrive in between go uncounted. On a Mac that takes about a third of a second. If another program has locked the database, the core keeps the old version and loads the new one the next time its config changes or it restarts. If the old version can't save for any other reason, such as a full disk, it stops anyway and loses what it counted since its last save.
- If another program locks the database for more than about 25 seconds while the core starts, the plugin stays off and counts nothing. Save its settings in the Management Center, or restart the core.

## What it keeps

The plugin keeps its counts for good in a SQLite database, `~/.config/pullsweight/usage.db` by default. The last 30 days are also in memory for the page. It writes the rows that changed once a minute, when the core stops and when the core loads another version of the plugin. It uses the SQLite library that comes with the operating system, so it adds nothing to install. Without one, as on some minimal Linux systems, it keeps the last 30 days in memory only and says so on the page.

| Table | One row per |
| --- | --- |
| `tool_calls` | hour, person, agent, tool and detail (the shell program, skill or subagent type): calls, failed calls, result bytes, calls not approved |
| `plugin_usage` | hour, person, agent and plugin, MCP server or set of built-in tools, with `kind` set to `plugin`, `mcp`, `builtin` or `commands`: the same counts, added up for charts by plugin |
| `denials` | hour, person, agent, tool, detail and reason (`prompt`, `auto`, `rule` or `hook`) |
| `rtk_commands`, `rtk_savings` | hour, person and program: commands rtk rewrote or let through; hour and person: rtk's token savings |
| `ctx_savings` | hour, person, session and context-mode tool or event type: times and bytes kept out of context |
| `chats`, `chat_tools`, `toolsets` | chat: when, which agent, the tools it called, and the tool definitions it was offered |
| `chat_hours` | chat and hour in which it sent a request, with one more row for each tool and detail it called then. Kept from 0.5.0 on |
| `seen`, `rtk_seen`, `reporters` | hashes of call IDs already counted, and each person's last local report |

`hour` is the Unix time of the hour's start, so `datetime(hour, 'unixepoch')` reads it. A person is the core's caller scope, a SHA-256 hash of the key's owner, and a chat is a hash of the agent's session ID. The database never stores prompts, commands, file contents or results. The plugin deletes only the `seen` rows, after 24 hours. They are hashes of call IDs that keep a retried request from counting twice.

Versions before 0.2.0 deleted counts older than `retention_days`, 30 by default. That setting now does nothing. If you go back to such a version, it can't open the database. It renames the file to `usage.db.unreadable-<time>` and starts a new one, so the old counts stay on disk.

You can read the database while the core runs. This lists each plugin's calls per month:

```sh
sqlite3 -readonly ~/.config/pullsweight/usage.db "SELECT strftime('%Y-%m', hour, 'unixepoch') AS month, kind, name, sum(calls) AS calls FROM plugin_usage GROUP BY month, kind, name ORDER BY month, calls DESC"
```

To back it up while the core runs, use `sqlite3 ~/.config/pullsweight/usage.db ".backup usage-copy.db"`. A plain copy can miss the newest counts, which SQLite first writes to `usage.db-wal`.

## Install

### From the plugin store

1. Open the core's `config.yaml`. In EasyCLIProxyAPI on a Mac it is `~/Library/Application Support/com.cpa.gui/cpa-core/config.yaml`.
2. Turn plugins on and add this repository's registry:

   ```yaml
   plugins:
     enabled: true
     store-sources:
       - "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/registry.json"
   ```

3. Open the plugin store in the Management Center, find Pulls Weight and install it.

### By hand

1. Download `pullsweight_<version>_<os>_<arch>.zip` for your platform and `checksums.txt` from the newest `pullsweight-v*` release on the [releases page](https://github.com/isinghmitesh/cli-proxy-plugins/releases).
2. Unzip `pullsweight.so`, `pullsweight.dylib` or `pullsweight.dll` into the core's `plugins/<os>/<arch>/` folder.
3. In `config.yaml`, set `plugins.enabled: true` and `plugins.configs.pullsweight.enabled: true`.

Pulls Weight runs on Linux (amd64, arm64), macOS on Apple silicon and Windows (amd64, arm64). It has no Intel Mac build, for the reason the [Fair Share README](../fairshare/README.md#install) gives. It needs a core with plugin schema 13 or newer and has been tested with CLIProxyAPI 8.1.31.

## Configuration

```yaml
plugins:
  configs:
    pullsweight:
      enabled: true
```

| Field | Default | Meaning |
| --- | --- | --- |
| `data_file` | `~/.config/pullsweight/usage.db` | The SQLite database where the plugin keeps its counts. If it can't be read, for example because it isn't a database or a newer version wrote it, the plugin renames it to `usage.db.unreadable-<time>`, starts a new one and says so on the page. |

## Usage page

Open `/v0/resource/plugins/pullsweight/usage` on the proxy. The Management Center lists it under Plugins as "Pulls Weight". The page signs in with the management key. Inside the EasyCLIProxyAPI app, or in the web Management Center with "Remember password" on, it signs in by itself.

- "Day", "Week" and "Month" show the last 24 hours, 7 days or 30 days. Days are the viewer's local days, and a week means today and the six days before it.
- The arrows beside them go back and forward by a day, a week or a month, and by one day with Shift held. Shift with the left or right arrow key does the same anywhere on the page. Click the name of the time to pick a date, which becomes the last day shown. "Back to now" returns to the last report. You can go back to the first day in the [database](#what-it-keeps). See [Going back in time](#going-back-in-time) for what differs there.
- "Saved, at API prices" is what the tokens rtk and context-mode kept out would have cost at pay-per-token prices. The low number counts each token once, at the average price of new input. The high number adds the times agents would have sent it again, at the re-read price. The prices are Fair Share's averages over its last 7 days, so this needs Fair Share 0.18.0 or newer on the same proxy. Without it the page shows tokens. On a subscription this is use you avoided, not money back. context-mode counts everything it kept out, even output an agent would have cut short, so the number can be too high.
- "Dead weight" is what unused tool definitions cost over 30 days, at the same prices. Click it for the list of tools. A tool offered for less than 7 days is new and doesn't count yet. The size per request is an average over the requests of all chats that sent tool definitions. Up to 0.4.0 it was the sum of all unused definitions, about five times as much, although no request carries all of them.
- "Saved per day", or per hour for 24 hours, shows both tools' savings at the low number, with each one's sum above the bars. The rtk tile and the panels of both tools give the same range as the first tile.
- The chart shows the size of the results sent to the model, or the number of tool calls, per hour or per day. Sizes are split by the five tools, plugins or servers that sent the most, and each built-in tool such as Bash or Read counts on its own. Calls are split by the five busiest plugins, servers or tool sets. context-mode has a color of its own and shows beside them if it is among the first six. The rest add up as "Other". Hover over a bar, or focus the chart and use the arrow keys, to read it. Drag across the bars to zoom both charts, and click a name above them to see it alone. "Show as a table" lists the same numbers.
- "Not approved" lists the calls agents didn't run, by tool, agent and reason. Rows elsewhere carry a "not approved" label with their count.
- "Plugins and MCP servers" lists each one with the size of the results it sent to the model, its calls, chats, definition size, and failed calls with their share. Hover over a size for the average per call. Open a row to see its tools, skills and commands. A tool with two names opens too. "Find a tool" also takes a full name, such as `github__get_issue`.
- "Built-in tools", "Shell commands", "rtk", "context-mode", "Skills", "Subagents" and "Slash commands" list the rest.
- With more than one person, "People" lists each one with what rtk and context-mode saved them and the share of their shell commands rtk rewrote. "Not set up" means their computer sent no report. Click a name, or use the menu at the top, to see only that person.
- Every table sorts by the column you click, and "Find a tool" searches all of them.
- Hover over a time, focus it or tap it for the exact moment with its time zone.

### Going back in time

The whole page shows the time you pick. Each tile but "rtk rewrote" says how it changed from the time before, if the records go back that far. "Dead weight", unused tools and last reports are about now and don't show. Dollars use this week's average price, because nobody keeps the prices of the past.

Some numbers of chats say "about 21". Before 0.5.0 the plugin kept only when a chat began, when it ended and when it last used each tool, so whether a chat was there on a given day isn't always known. Hover over the number for the least and the most it can be. Version 0.5.0 also keeps every hour of a chat, in the table `chat_hours`, so chats are exact from the day you installed it. For the days before that, the size of a tool's definitions is the largest of each chat's life.

`GET /v0/management/pullsweight/report?from=<unix seconds>&to=<unix seconds>` gives any stretch of up to 32 days, with the management key. An hour counts when it starts inside. The answer has the times in `window`. A stretch that ended in the past has no `dead_weight`. Wherever `chats` isn't exact, `chats_max` is the most it can be. `before` has the totals of the same length of time just before. `range=24h`, `7d` or `30d` still answers as in 0.4.0.

The page reads its report when you open it and then every 10 minutes while its tab is visible. The header counts down to the next read, and "Refresh" reads at once. After a failed read the page tries again in a minute.

If you leave the page and come back within 10 minutes, it shows the report it last read and the countdown goes on. A span or person you saw in the last 10 minutes shows the same way. The page reads any other one when you pick it. For this it keeps the last report of each span in the browser. They are in local storage if your management key comes from the Management Center, and in session storage if you typed the key into the page. The page removes them when it finds no key or the proxy refuses the key. Logging out of the Management Center doesn't remove them by itself: that happens when the page next opens and finds no key. Reports about one person or about the past stay in memory and go when you leave.

## How it works

The plugin is a request interceptor. Before the core picks an account, it gets each request's body in the client's own format and puts it in a queue. It always lets the request through unchanged. A worker reads the newest turn of each request:

- Anthropic Messages: the `tool_result` blocks in the newest user message and the `tool_use` blocks in the assistant message before it.
- OpenAI Responses, which Codex uses: the `function_call`, `custom_tool_call` and `local_shell_call` items after the newest message, with their outputs. In Codex's code mode, one `exec` call runs a JavaScript snippet that calls the real tools as `tools.exec_command(...)` or `tools.mcp__<server>__<tool>(...)`. Each of those counts as a call, and the snippet's output size is shared among them.
- Chat Completions: the trailing `tool` messages and the assistant's `tool_calls`.
- Gemini and Antigravity: the `functionResponse` parts in the newest content and the `functionCall` parts before it.

Agents resend the whole conversation with every request, so each call appears once as the newest turn. Retries and token counts resend the same turn, and the call's ID keeps them from counting twice. The session ID comes from the same headers and fields the core's session affinity reads, such as `X-Claude-Code-Session-Id` or Codex's `session_id`. The agent's name comes from its `User-Agent`.

For a shell call the plugin keeps only the first program the command runs. It reads the command the way a shell would, with quotes, `$(...)` and pipes, and skips `cd`, variable assignments, loop headers and wrappers such as `sudo` or `timeout`.

The plugin is also a response interceptor, but it reads only model list responses whose request has the `X-Pulls-Weight-Report` header. It answers in the same header: `ok` and its version, or `error` and why. Fair Share's setup sends `probe` with its key check to learn whether the proxy runs Pulls Weight and which version, and downloads the reporter from that version's release.

Fair Share names people, but the core gives other plugins only a hash of each name. The page asks Fair Share's admin API for the names and sends them with its request, and the plugin hashes each one the same way to match them.

## Building and testing

The plugin is a Go shared library, so building it needs cgo and a C compiler. Run these in this folder:

```sh
go test ./...
node pagetest.mjs page.go     # the usage page's script against a fake DOM, in three time zones
go build -trimpath -buildmode=c-shared -o pullsweight.dylib .   # pullsweight.so on Linux, pullsweight.dll on Windows

# Load the library into a real core on spare ports and check the counts.
bash scripts/smoke.sh /path/to/cli-proxy-api pullsweight.dylib darwin arm64
```

The smoke test gives the core a Claude API key pointed at [scripts/mock](scripts/mock/main.go), which answers every request with "ok". It sends a Claude Code turn with three tool calls, one of them rejected by the user, then the same turn again and as a token count. It checks that each call counted once and that the rejected one is flagged. Then it sends a Codex turn through the Responses API and checks its shell call. Last, it builds a small rtk log and a context-mode session log with `sqlite3`, runs `local-report.sh` against the core twice, and checks that the numbers arrived once. Without `sqlite3` it skips that part. Nothing leaves the machine.

[The build workflow](../.github/workflows/pullsweight.yml) runs all of this on every platform. Pushing a tag such as `pullsweight-v1.2.3` publishes a release and adds that version to the repository's `registry.json`.

## License

MIT. See [LICENSE](../LICENSE).
