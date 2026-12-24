#!/usr/bin/env bash
# Starts a real CLIProxyAPI core with a built Pulls Weight library, sends it
# Claude Code and Codex requests whose history holds finished tool calls, and
# checks through the management API that the plugin counted each call once
# and flagged the one the user didn't approve. It asks for reports about now and
# about the past. Then it runs local-report.sh against a small rtk log and a
# context-mode session log and checks the numbers. CI runs it on Mac, Linux and Windows; the local report part needs
# sqlite3 and is skipped without it.
#
#   scripts/smoke.sh <cli-proxy-api binary> <plugin library> <goos> <goarch>
#
# Run it from the pullsweight folder. A Claude API key points at scripts/mock,
# which answers every request with "ok". Nothing leaves the machine, and
# everything lives in a temporary folder that is deleted afterwards. Needs go
# and node.
set -euo pipefail

CORE=$1 LIB=$2 OS=$3 ARCH=$4
PORT=${SMOKE_PORT:-18617}
MPORT=${SMOKE_MOCK_PORT:-18618}
URL="http://127.0.0.1:$PORT"
MOCK="http://127.0.0.1:$MPORT"
W=$(mktemp -d)

# The core is a native program, so on Windows it needs C:/... paths, not /tmp/...
native() { if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else printf '%s' "$1"; fi; }

mkdir -p "$W/plugins/$OS/$ARCH" "$W/auth"
# The core uses the library's basename as the plugin ID.
cp "$LIB" "$W/plugins/$OS/$ARCH/pullsweight.${LIB##*.}"
MGMT="smoke-$RANDOM-$RANDOM-$RANDOM"
CLIENT="sk-client-$RANDOM-$RANDOM-$RANDOM"
MOCK_BIN="$W/mock$(go env GOEXE)"
go build -o "$MOCK_BIN" ./scripts/mock

cat >"$W/config.yaml" <<EOF
config-version: 8
server:
  host: "127.0.0.1"
  port: $PORT
  kv-store:
    disabled: true
management:
  secret-key: "$MGMT"
oauth:
  auth-dir: "$(native "$W/auth")"
access:
  api-keys:
    - "$CLIENT"
api-keys:
  claude:
    - name: mock
      base-url: "$MOCK"
      keys:
        - api-key: "sk-mock-a"
plugins:
  enabled: true
  dir: "$(native "$W/plugins")"
  configs:
    pullsweight:
      enabled: true
      data_file: "$(native "$W/usage.db")"
EOF

"$MOCK_BIN" -listen "127.0.0.1:$MPORT" >"$W/mock.log" 2>&1 &
MOCK_PID=$!
"$CORE" -config "$(native "$W/config.yaml")" >"$W/core.log" 2>&1 &
PID=$!
stop() {
  kill "$PID" "$MOCK_PID" 2>/dev/null || true
  if command -v taskkill >/dev/null 2>&1; then
    taskkill //F //IM "$(basename "$CORE")" >/dev/null 2>&1 || true
    taskkill //F //IM "$(basename "$MOCK_BIN")" >/dev/null 2>&1 || true
  fi
  sleep 1
  rm -rf "$W" 2>/dev/null || true
}
fail() {
  echo "FAIL: $*" >&2
  echo "--- core log" >&2
  tail -n "${SMOKE_LOG_LINES:-60}" "$W/core.log" >&2 || true
  echo "--- mock log" >&2
  tail -n 20 "$W/mock.log" >&2 || true
  stop
  exit 1
}
trap stop EXIT
trap 'exit 1' INT TERM HUP PIPE

for _ in $(seq 1 60); do
  curl -fsS -o /dev/null "$URL/v0/management/plugins" -H "Authorization: Bearer $MGMT" 2>/dev/null && break
  sleep 1
done

# js <expression over d, the last response body>: prints the result.
js() { node -e 'const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8")); const v = ('"$1"'); process.stdout.write(typeof v === "string" ? v : JSON.stringify(v));' "$(native "$W/body")"; }

# get <path>: management GET into CODE and BODY
get() {
  CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -H "Authorization: Bearer $MGMT" "$URL$1") || fail "curl $1"
  BODY=$(cat "$W/body")
}

# post <path> <user agent> <body file> [header]: one client request
post() {
  local extra=()
  [ -n "${4:-}" ] && extra=(-H "$4")
  CODE=$(curl -sS -o "$W/body" -w '%{http_code}' "$URL$1" \
    -H "Authorization: Bearer $CLIENT" -H 'Content-Type: application/json' -H 'anthropic-version: 2023-06-01' \
    -H "User-Agent: $2" ${extra[@]+"${extra[@]}"} --data-binary "@$(native "$3")") || fail "curl $1"
  BODY=$(cat "$W/body")
}

# counted <calls>: waits for the plugin's worker to count that many calls
counted() {
  for _ in $(seq 1 30); do
    get "/v0/management/pullsweight/report?range=24h"
    [ "$CODE" = 200 ] && [ "$(js 'String(d.totals.calls)')" = "$1" ] && return 0
    sleep 1
  done
  fail "the plugin never counted $1 calls: ${BODY:0:800}"
}

get /v0/management/plugins
[ "$CODE" = 200 ] || fail "plugin list: HTTP $CODE"
[ "$(js 'String(!!(d.plugins.find(p => p.id === "pullsweight") || {}).registered)')" = true ] || fail "pullsweight is not registered: ${BODY:0:400}"
echo "ok: the core loaded and registered pullsweight"

CODE=$(curl -sS -o "$W/body" -w '%{http_code}' "$URL/v0/resource/plugins/pullsweight/usage") || fail "curl usage page"
grep -q '<title>Pulls Weight</title>' "$W/body" && [ "$CODE" = 200 ] || fail "usage page: HTTP $CODE"
echo "ok: the usage page is served"

CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -H "Authorization: Bearer $CLIENT" "$URL/v1/models") || fail "curl /v1/models"
BODY=$(cat "$W/body")
MODEL=$(js '(d.data.find(m => m.id.startsWith("claude-")) || {}).id || ""')
[ -n "$MODEL" ] || fail "the core lists no Claude model: ${BODY:0:300}"

# A Claude Code turn: the newest user message holds the results of a Bash
# call and a context-mode call. The tools list adds an MCP server that is
# never called.
cat >"$W/claude.json" <<EOF
{"model": "$MODEL", "max_tokens": 16, "stream": true,
 "tools": [
  {"name": "Bash", "description": "Run a command", "input_schema": {"type": "object", "properties": {"command": {"type": "string"}}}},
  {"name": "mcp__plugin_context-mode_context-mode__ctx_execute", "description": "Run code in a sandbox", "input_schema": {"type": "object"}},
  {"name": "mcp__github__get_issue", "description": "Read an issue", "input_schema": {"type": "object"}}],
 "messages": [
  {"role": "user", "content": "run the tests"},
  {"role": "assistant", "content": [
    {"type": "tool_use", "id": "toolu_smoke_1", "name": "Bash", "input": {"command": "cd /repo && go test ./..."}},
    {"type": "tool_use", "id": "toolu_smoke_2", "name": "mcp__plugin_context-mode_context-mode__ctx_execute", "input": {"code": "1"}},
    {"type": "tool_use", "id": "toolu_smoke_3", "name": "Bash", "input": {"command": "git push"}}]},
  {"role": "user", "content": [
    {"type": "tool_result", "tool_use_id": "toolu_smoke_1", "content": "ok  example.com/pkg  0.1s"},
    {"type": "tool_result", "tool_use_id": "toolu_smoke_2", "content": "1"},
    {"type": "tool_result", "tool_use_id": "toolu_smoke_3", "is_error": true, "content": "The user doesn't want to proceed with this tool use. The tool use was rejected (eg. if it was a file edit, the new_string was NOT written to the file)"}]}]}
EOF
post /v1/messages "claude-cli/2.3.1 (external, cli)" "$W/claude.json" "X-Claude-Code-Session-Id: smoke-session-1"
[ "$CODE" = 200 ] || fail "Claude request: HTTP $CODE: ${BODY:0:300}"
# A retry resends the same turn, and so does a token count.
post /v1/messages "claude-cli/2.3.1 (external, cli)" "$W/claude.json" "X-Claude-Code-Session-Id: smoke-session-1"
post /v1/messages/count_tokens "claude-cli/2.3.1 (external, cli)" "$W/claude.json" "X-Claude-Code-Session-Id: smoke-session-1"
counted 3
[ "$(js 'd.totals.chats + "," + d.clients.map(c => c.name).join("+")')" = "1,Claude Code" ] || fail "expected one Claude Code chat: ${BODY:0:600}"
[ "$(js 'd.shell.map(s => s.name + ":" + s.calls).join(",")')" = "git:1,go:1" ] || fail "expected one git and one go command: ${BODY:0:600}"
[ "$(js 'd.totals.denied + " " + d.denied.map(x => x.agent + "/" + x.tool + "/" + x.detail + "/" + x.prompt).join(",")')" = "1 Claude Code/Bash/git/1" ] \
  || fail "expected git push flagged as rejected at the prompt: ${BODY:0:600}"
[ "$(js 'd.groups.filter(g => g.id === "plugin:context-mode" && g.calls === 1).length')" = 1 ] || fail "expected one context-mode call: ${BODY:0:600}"
[ "$(js 'String((d.groups.find(g => g.id === "mcp:github") || {}).offered)')" = 1 ] || fail "expected github offered in one chat: ${BODY:0:600}"
echo "ok: a Claude Code turn counted each tool call once, despite a retry and a token count, and flagged the call the user rejected"

# A Codex turn through the Responses API, which the core translates for the
# Claude upstream. The plugin reads the request before translation.
cat >"$W/codex.json" <<EOF
{"model": "$MODEL", "stream": false, "prompt_cache_key": "smoke-codex-1",
 "tools": [{"type": "function", "name": "shell", "description": "Run a command", "parameters": {"type": "object"}}],
 "input": [
  {"type": "message", "role": "user", "content": [{"type": "input_text", "text": "status?"}]},
  {"type": "function_call", "name": "shell", "arguments": "{\"command\":[\"bash\",\"-lc\",\"git status\"]}", "call_id": "call_smoke_1"},
  {"type": "function_call_output", "call_id": "call_smoke_1", "output": "On branch main"}]}
EOF
post /v1/responses "codex_cli_rs/0.80.0 (Mac OS 26.0.0; arm64)" "$W/codex.json"
[ "$CODE" = 200 ] || echo "note: the Codex request came back HTTP $CODE (the plugin reads it before the upstream answers): ${BODY:0:200}"
counted 4
[ "$(js 'd.totals.chats + "," + d.clients.map(c => c.name).sort().join("+")')" = "2,Claude Code+Codex" ] || fail "expected a Claude Code chat and a Codex chat: ${BODY:0:600}"
[ "$(js 'd.shell.map(s => s.name + ":" + s.calls).sort().join(",")')" = "git:2,go:1" ] || fail "expected git twice and go: ${BODY:0:600}"
echo "ok: a Codex turn through the Responses API counted its shell call"

get "/v0/management/pullsweight/report?range=30d&tz=0"
[ "$CODE" = 200 ] && [ "$(js 'd.range + ":" + d.totals.calls')" = "30d:4" ] || fail "30-day report: ${BODY:0:300}"
echo "ok: the 30-day report has the same calls"

# Any time between from and to, in Unix seconds. The last day has the same
# calls. github was offered minutes ago, so it is new and not dead weight.
ts=$(date +%s)
get "/v0/management/pullsweight/report?from=$((ts - 86400))&to=$((ts + 3600))"
[ "$CODE" = 200 ] && [ "$(js '[d.window.to - d.window.from, d.totals.calls, d.totals.chats, d.dead_weight.tools, (d.groups.find(g => g.id === "mcp:github") || {}).new].join(",")')" = "90000,4,2,0,true" ] \
  || fail "the last day by from and to: ${BODY:0:600}"
# A day in the past comes from the database. This one was before the plugin.
get "/v0/management/pullsweight/report?from=$((ts - 6 * 86400))&to=$((ts - 5 * 86400))"
[ "$CODE" = 200 ] && [ "$(js '[d.window.from, d.totals.calls, d.totals.chats, d.groups.length, "dead_weight" in d].join(",")')" = "$((ts - 6 * 86400)),0,0,0,false" ] \
  || fail "a day before the plugin was there: HTTP $CODE: ${BODY:0:600}"
for q in "from=abc&to=$ts" "from=$ts" "from=$ts&to=$((ts - 60))" "from=$((ts - 40 * 86400))&to=$ts" "from=$((ts + 7200))&to=$((ts + 9000))"; do
  get "/v0/management/pullsweight/report?$q"
  [ "$CODE" = 400 ] && [ -n "$(js 'd.error')" ] || fail "$q: HTTP $CODE: ${BODY:0:300}"
done
echo "ok: reports by from and to, now and in the past, and an error for each bad value"

# Local reports: a small rtk log for the Claude Code chat above, where rtk
# rewrote two git commands, let make through and saved 900 tokens, and one
# command from two days ago. And a context-mode session log where it kept two
# reads out of context.
if command -v sqlite3 >/dev/null 2>&1 && [ "$(sqlite3 :memory: "select json_array(1)" 2>/dev/null)" = "[1]" ]; then
  H="$W/home"
  mkdir -p "$H/.config/fairshare"
  printf '%s' "$CLIENT" > "$H/.config/fairshare/key"
  printf 'base=%s\n' "$URL" > "$H/.config/fairshare/setup-state"
  now=$(date -u +%Y-%m-%dT%H:%M:%S)
  sqlite3 "$W/history.db" <<SQL || fail "could not build the rtk log"
CREATE TABLE commands (id INTEGER PRIMARY KEY, timestamp TEXT NOT NULL, original_cmd TEXT NOT NULL, rtk_cmd TEXT NOT NULL,
  input_tokens INTEGER NOT NULL, output_tokens INTEGER NOT NULL, saved_tokens INTEGER NOT NULL, savings_pct REAL NOT NULL);
CREATE TABLE hook_decisions (id INTEGER PRIMARY KEY, timestamp TEXT NOT NULL, session_id TEXT NOT NULL, tool_use_id TEXT NOT NULL,
  project_path TEXT DEFAULT '', raw_cmd TEXT NOT NULL, decision TEXT NOT NULL, rewritten_cmd TEXT, rtk_version TEXT NOT NULL);
INSERT INTO hook_decisions (timestamp, session_id, tool_use_id, raw_cmd, decision, rewritten_cmd, rtk_version) VALUES
  ('$now.000000+00:00', 'smoke-session-1', 'toolu_rtk_1', 'git status', 'ask', 'rtk git status', '0.50.0'),
  ('$now.000000+00:00', 'smoke-session-1', 'toolu_rtk_2', 'cd /repo && git diff', 'ask', 'cd /repo && rtk git diff', '0.50.0'),
  ('$now.000000+00:00', 'smoke-session-1', 'toolu_rtk_3', 'make build', 'defer', NULL, '0.50.0'),
  (strftime('%Y-%m-%dT%H:%M:%S', $ts - 172800, 'unixepoch') || '.000000+00:00', 'smoke-session-0', 'toolu_rtk_0', 'git log', 'ask', 'rtk git log', '0.50.0');
INSERT INTO commands (timestamp, original_cmd, rtk_cmd, input_tokens, output_tokens, saved_tokens, savings_pct) VALUES
  ('$now.000000+00:00', 'git status', 'rtk git status', 1000, 400, 600, 60),
  ('$now.000000+00:00', 'git diff', 'rtk git diff', 500, 200, 300, 60),
  (strftime('%Y-%m-%dT%H:%M:%S', $ts - 172800, 'unixepoch') || '.000000+00:00', 'git log', 'rtk git log', 300, 180, 120, 40);
SQL
  mkdir -p "$W/ctx"
  ctxnow=$(date -u '+%Y-%m-%d %H:%M:%S')
  sqlite3 "$W/ctx/abc__smoke.db" <<SQL || fail "could not build the context-mode log"
CREATE TABLE session_events (id INTEGER PRIMARY KEY AUTOINCREMENT, session_id TEXT NOT NULL, type TEXT NOT NULL, category TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 2, data TEXT NOT NULL, project_dir TEXT NOT NULL DEFAULT '', attribution_source TEXT NOT NULL DEFAULT 'unknown',
  attribution_confidence REAL NOT NULL DEFAULT 0, bytes_avoided INTEGER NOT NULL DEFAULT 0, bytes_returned INTEGER NOT NULL DEFAULT 0,
  source_hook TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT (datetime('now')), data_hash TEXT NOT NULL DEFAULT '');
INSERT INTO session_events (session_id, type, category, data, bytes_avoided, source_hook, created_at) VALUES
  ('smoke-session-1', 'read-redirected', 'redirect', '', 40000, 'PreToolUse', '$ctxnow'),
  ('smoke-session-1', 'read-redirected', 'redirect', '', 60000, 'PreToolUse', '$ctxnow'),
  ('smoke-session-1', 'cwd', 'cwd', '', 0, 'PostToolUse', '$ctxnow');
SQL
  # context-mode 2 logs each tool call in a database per project. It kept
  # 25000 bytes of a shell command's output out of context, and a search
  # returned 2000 bytes. The cost row and the ctx_stats call don't count.
  mkdir -p "$W/ctx2/projects/0123456789abcdef"
  ms=$(($(date +%s) * 1000))
  sqlite3 "$W/ctx2/projects/0123456789abcdef/context.db" <<SQL || fail "could not build the context-mode 2 log"
CREATE TABLE events (seq INTEGER PRIMARY KEY AUTOINCREMENT, session_id TEXT NOT NULL, worktree TEXT NOT NULL, agent TEXT NOT NULL,
  kind TEXT NOT NULL, tool TEXT, key TEXT, path TEXT, ok INTEGER, exit_code INTEGER, bytes INTEGER, body TEXT, turn INTEGER NOT NULL,
  sandbox_bytes INTEGER NOT NULL DEFAULT 0, returned_bytes INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL, accessed_at INTEGER NOT NULL,
  subagent TEXT, call_id TEXT);
INSERT INTO events (session_id, worktree, agent, kind, tool, turn, sandbox_bytes, returned_bytes, created_at, accessed_at) VALUES
  ('smoke-session-1', '/repo', 'claude-code', 'cmd', 'Bash', 1, 30000, 5000, $ms, $ms),
  ('smoke-session-1', '/repo', 'claude-code', 'cmd', 'ctx_search', 1, 0, 2000, $ms, $ms),
  ('smoke-session-1', '/repo', 'claude-code', 'cost', 'Bash', 1, 9000, 0, $ms, $ms),
  ('smoke-session-1', '/repo', 'claude-code', 'cmd', 'ctx_stats', 1, 0, 700, $ms, $ms),
  ('smoke-session-1', '/repo', 'claude-code', 'prompt', NULL, 1, 0, 0, $ms, $ms);
SQL
  report() { HOME="$H" PULLSWEIGHT_RTK_DB="$(native "$W/history.db")" PULLSWEIGHT_CTX_DIR="$(native "$W/ctx")" CONTEXT_MODE_DATA_DIR="$(native "$W/ctx2")" sh local-report.sh --now; }
  out=$(report) || fail "local-report.sh failed: $out"
  case "$out" in *"sent 3 reports"*) ;; *) fail "local-report.sh: $out" ;; esac
  # A second run sends nothing new for rtk, and context-mode's hour again,
  # which replaces it.
  sleep 1
  touch "$W/ctx/abc__smoke.db" "$W/ctx2/projects/0123456789abcdef/context.db"
  out=$(report)
  case "$out" in *"sent 1 reports"*) ;; *) fail "local-report.sh again: $out" ;; esac
  get "/v0/management/pullsweight/report?range=24h"
  [ "$(js '[d.rtk.rewritten, d.rtk.passed, d.rtk.saved_tokens, d.rtk.chats, d.rtk.programs.map(p => p.name + ":" + p.rewritten).join("+")].join(",")')" = "2,1,900,1,git:2+make:0" ] \
    || fail "rtk numbers: $(js 'JSON.stringify(d.rtk)')"
  [ "$(js '[d.context_mode.bytes_kept_out, d.context_mode.chats, d.context_mode.kinds.map(k => k.name + ":" + k.events).join("+")].join(",")')" = "125000,1,read-redirected:2+Bash:1+ctx_search:1" ] \
    || fail "context-mode numbers: $(js 'JSON.stringify(d.context_mode)')"
  echo "ok: local-report.sh sent rtk's rewrites and savings and context-mode's, from both its log formats, and a second run counted nothing twice"
  # The command from two days ago is in the report for that time, also in the
  # minute before the plugin saves it.
  get "/v0/management/pullsweight/report?from=$((ts - 172800 - 7200))&to=$((ts - 172800 + 7200))"
  [ "$(js '[d.rtk.rewritten, d.saved.rtk_tokens, d.saved.hours.length, d.totals.calls, "dead_weight" in d].join(",")')" = "1,120,1,0,false" ] \
    || fail "two days ago: HTTP $CODE: ${BODY:0:600}"
  echo "ok: a report for two days ago has the command and the savings of that hour"
else
  echo "skip: no sqlite3 with JSON functions, so the rtk reporter wasn't tested"
fi

echo "smoke test passed on $OS/$ARCH"
