#!/usr/bin/env bash
# Starts a real CLIProxyAPI core with a built Best Before library and checks,
# through the core's HTTP API, that new sessions bind to the account the plugin
# ranks first and that a running session keeps its account. Then it has the core
# swap the library for a second version and checks that the first one stops. CI
# runs it on Mac, Linux and Windows.
#
#   scripts/smoke.sh <cli-proxy-api binary> <plugin library> <goos> <goarch>
#
# Run it from the bestbefore folder. Three Claude API keys point at
# scripts/mock, which answers every request with "served by <key>". The mock
# also plays the management API the plugin reads quota from, so the test sets
# each account's quota. Nothing leaves the machine, and everything lives in a
# temporary folder that is deleted afterwards. Needs go and node.
set -euo pipefail

CORE=$1 LIB=$2 OS=$3 ARCH=$4
PORT=${SMOKE_PORT:-18517}
MPORT=${SMOKE_MOCK_PORT:-18518}
URL="http://127.0.0.1:$PORT"
MOCK="http://127.0.0.1:$MPORT"
W=$(mktemp -d)

# The core is a native program, so on Windows it needs C:/... paths, not /tmp/...
native() { if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else printf '%s' "$1"; fi; }

DIR="$W/plugins/$OS/$ARCH" EXT=${LIB##*.}
mkdir -p "$DIR" "$W/auth"
# The core uses the library's basename as the plugin ID.
cp "$LIB" "$DIR/bestbefore.$EXT"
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
routing:
  strategy: "round-robin"
  session-affinity: true
api-keys:
  claude:
    - name: mock
      base-url: "$MOCK"
      keys:
        - api-key: "sk-mock-a"
        - api-key: "sk-mock-b"
        - api-key: "sk-mock-c"
plugins:
  enabled: true
  dir: "$(native "$W/plugins")"
  store-sources:
    - "$MOCK/registry.json"
  store-auth:
    - match: "$MOCK/"
      apply-to: ["registry"]
      type: "none"
      allow-insecure: true
  configs:
    bestbefore:
      enabled: true
      management_url: "$MOCK"
      management_key: "$MGMT"
      refresh_seconds: 5
      history_file: "$(native "$W/history.json")"
EOF

# History from a version before 0.10.0, which the plugin copies into its database.
printf '{"accounts":{"smoke-imported":[[%s,12,3]]}}' "$(date +%s)" >"$W/history.json"

"$MOCK_BIN" -listen "127.0.0.1:$MPORT" -key "$MGMT" -registry "$(native "$(cd .. && pwd)/registry.json")" >"$W/mock.log" 2>&1 &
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
  echo "--- the plugin's requests" >&2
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

# js <expression over d, the last response body>: prints the result. It reads
# the body from its file: the plugin store listing is too large for one
# command-line argument on Linux (128 KB) and Windows (32K characters).
js() { node -e 'const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8")); const v = ('"$1"'); process.stdout.write(typeof v === "string" ? v : JSON.stringify(v));' "$(native "$W/body")"; }

# get <path>: management GET into CODE and BODY
get() {
  CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -H "Authorization: Bearer $MGMT" "$URL$1") || fail "curl $1"
  BODY=$(cat "$W/body")
}

# ask <session id>: one Claude request in that session; sets SERVED to the key that answered
ask() {
  local body='{"model":"'"$MODEL"'","max_tokens":16,"messages":[{"role":"user","content":"hello from '"$1 $RANDOM"'"}]}'
  CODE=$(curl -sS -o "$W/body" -w '%{http_code}' "$URL/v1/messages" \
    -H "Authorization: Bearer $CLIENT" -H 'Content-Type: application/json' -H 'anthropic-version: 2023-06-01' \
    -H "X-Claude-Code-Session-Id: $1" -d "$body") || fail "curl /v1/messages"
  BODY=$(cat "$W/body")
  [ "$CODE" = 200 ] || fail "request in session $1: HTTP $CODE: ${BODY:0:300}"
  SERVED=$(js 'd.content[0].text.replace("served by ", "")')
}

# ranked_first <id>: waits for the plugin's next quota read to put id first
ranked_first() {
  for _ in $(seq 1 30); do
    get /v0/management/bestbefore/ranking
    [ "$CODE" = 200 ] && [ "$(js '(d.providers[0] && d.providers[0].places[0] && d.providers[0].places[0].id) || ""')" = "$1" ] && return 0
    sleep 1
  done
  fail "the plugin never ranked $1 first: ${BODY:0:600}"
}

decisions() { get /v0/management/bestbefore/ranking; [ "$CODE" = 200 ] || fail "ranking: HTTP $CODE"; }

CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -H "Authorization: Bearer $CLIENT" "$URL/v1/models") || fail "curl /v1/models"
BODY=$(cat "$W/body")
MODEL=$(js '(d.data.find(m => m.id.startsWith("claude-")) || {}).id || ""')
[ -n "$MODEL" ] || fail "the core lists no Claude model: ${BODY:0:300}"

get /v0/management/plugins
[ "$CODE" = 200 ] || fail "plugin list: HTTP $CODE"
[ "$(js 'String(!!(d.plugins.find(p => p.id === "bestbefore") || {}).registered)')" = true ] || fail "bestbefore is not registered: ${BODY:0:400}"
echo "ok: the core loaded and registered bestbefore"

# The plugin reads the mock here, so check that the core itself still has the
# routes the plugin uses. Without an account, the two POST routes answer HTTP 400
# and call nobody. A route the core dropped answers 404.
get /v8/management/credentials
[ "$CODE" = 200 ] && [ "$(js 'String(Array.isArray(d.files))')" = true ] || fail "the core's account list: HTTP $CODE: ${BODY:0:400}"
get /v8/management/config
[ "$CODE" = 200 ] && [ "$(js 'String(d.routing["session-affinity"] === true && d["api-keys"].claude[0].keys.length === 3)')" = true ] \
  || fail "the core's config: HTTP $CODE: ${BODY:0:400}"
for route in requests/api-call routing/cooldown/reset; do
  CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -X POST -H "Authorization: Bearer $MGMT" -H 'Content-Type: application/json' \
    -d '{}' "$URL/v8/management/$route") || fail "curl $route"
  [ "$CODE" = 400 ] || fail "the core's $route route: HTTP $CODE: $(cat "$W/body")"
done
echo "ok: the core has the routes the plugin uses"

# The repository's registry.json, served by the mock, as the plugin store reads it.
get /v0/management/plugin-store
[ "$CODE" = 200 ] || fail "plugin store: HTTP $CODE"
[ "$(js '(d.source_errors || []).filter(e => e.source_url.startsWith("'"$MOCK"'")).length')" = 0 ] \
  || fail "the core refused the repository's registry.json: $(js 'JSON.stringify(d.source_errors)')"
# registry.json gets the bestbefore entry from the first bestbefore-v* release,
# so the builds before and for that release can't find it there.
LISTED=0
node -e 'process.exit(JSON.parse(require("fs").readFileSync(process.argv[1], "utf8")).plugins.some(p => p.id === "bestbefore") ? 0 : 3)' \
  "$(native "$(cd .. && pwd)/registry.json")" || LISTED=$?
case "$LISTED" in
  0)
    [ "$(js 'd.plugins.filter(p => p.id === "bestbefore" && p.source_url && p.source_url.startsWith("'"$MOCK"'")).length')" = 1 ] \
      || fail "the plugin store does not list bestbefore from the repository's registry.json. Listed: $(js 'JSON.stringify(d.plugins.map(p => p.source_url + " " + p.id))'). Source errors: $(js 'JSON.stringify(d.source_errors)'). Mock log: $(cat "$W/mock.log")"
    echo "ok: the core accepts the repository's registry.json and lists bestbefore from it" ;;
  3) echo "ok: the core accepts the repository's registry.json, which has no bestbefore entry before the first bestbefore release" ;;
  *) fail "could not read the repository's registry.json" ;;
esac

CODE=$(curl -sS -o "$W/body" -w '%{http_code}' "$URL/v0/resource/plugins/bestbefore/status") || fail "curl status page"
grep -q '<title>Best Before</title>' "$W/body" && [ "$CODE" = 200 ] || fail "status page: HTTP $CODE"
echo "ok: the status page is served"

# With no quota data the plugin leaves the binding to the core, and the
# decision log shows which accounts the core offered.
ask s0
decisions
[ "$(js 'd.decisions.length')" = 1 ] || fail "the core did not ask the plugin about a new session: ${BODY:0:400}"
[ "$(js 'd.decisions[0].chosen || ""')" = "" ] || fail "the plugin chose without quota data: ${BODY:0:400}"
[ "$(js 'd.decisions[0].candidates.length')" = 3 ] || fail "the core should offer all three accounts: ${BODY:0:400}"
IDS=($(js 'd.decisions[0].candidates.join(" ")'))
echo "ok: with no quota data the plugin left the session to the core"

# A resets its week last. B resets its week soonest among the ready accounts.
# C resets its week first, but its 5-hour window is at 95%.
quota() { curl -fsS -o /dev/null -X POST "$MOCK/accounts" -d "$1" || fail "set quota"; }
quota '[
  {"id": "'"${IDS[0]}"'", "used_5h": 0.10, "reset_5h": 7200, "used_7d": 0.30, "reset_7d": 518400},
  {"id": "'"${IDS[1]}"'", "usage_only": true, "used_5h": 0.10, "reset_5h": 10800, "used_7d": 0.50, "reset_7d": 172800},
  {"id": "'"${IDS[2]}"'", "used_5h": 0.95, "reset_5h": 3600, "used_7d": 0.20, "reset_7d": 86400}]'
ranked_first "${IDS[1]}"
[ "$(js 'd.providers[0].places[0].week.source')" = provider ] || fail "expected quota from api-call"
[ "$(js 'String(!!d.routing.read && !!d.routing.session_affinity && d.routing.strategy === "round-robin")')" = true ] \
  || fail "routing settings not read: ${BODY:0:400}"
echo "ok: the plugin ranks the soonest weekly reset first and holds back the account over its 5-hour gate"

ask s1
FIRST=$SERVED
for s in s1 s2 s3; do
  ask $s
  [ "$SERVED" = "$FIRST" ] || fail "session $s went to $SERVED, not $FIRST"
done
decisions
[ "$(js 'd.decisions.length')" = 4 ] || fail "s1's second request should reuse its binding without asking the plugin: ${BODY:0:600}"
[ "$(js 'd.decisions.slice(0, 3).every(x => x.chosen === "'"${IDS[1]}"'")')" = true ] || fail "the plugin should have chosen ${IDS[1]} three times: ${BODY:0:600}"
echo "ok: three new sessions all bound to the account the plugin chose ($FIRST)"

# B's 5-hour window fills up. New sessions move to A, and s1 stays on B.
quota '[
  {"id": "'"${IDS[0]}"'", "used_5h": 0.10, "reset_5h": 7200, "used_7d": 0.30, "reset_7d": 518400},
  {"id": "'"${IDS[1]}"'", "used_5h": 0.97, "reset_5h": 10800, "used_7d": 0.50, "reset_7d": 172800},
  {"id": "'"${IDS[2]}"'", "used_5h": 0.95, "reset_5h": 3600, "used_7d": 0.20, "reset_7d": 86400}]'
ranked_first "${IDS[0]}"
ask s1
[ "$SERVED" = "$FIRST" ] || fail "s1 moved to $SERVED after the ranking changed"
echo "ok: a running session keeps its account after the ranking changes"
ask s4
[ "$SERVED" != "$FIRST" ] || fail "a new session still went to $FIRST, which is over its 5-hour gate"
decisions
[ "$(js 'd.decisions[0].chosen')" = "${IDS[0]}" ] || fail "the plugin should have chosen ${IDS[0]}: ${BODY:0:400}"
echo "ok: a new session went to the next account ($SERVED)"

# Each account's quota history goes to the SQLite database beside
# history_file, and an account's first reading is written at once. SQLite
# stores text as it is, so the account IDs can be found in its files.
history_has() { for id in "$@"; do grep -aqF "$id" "$W"/history.db* 2>/dev/null || return 1; done; }
for _ in $(seq 1 20); do
  history_has "${IDS[@]}" && break
  sleep 1
done
history_has "${IDS[@]}" || fail "the history database should hold all three accounts: $(ls -l "$W" 2>&1)"
history_has smoke-imported || fail "the history database lacks the old history file's account"
echo "ok: the plugin keeps each account's quota history in its database and copied the old history file"

# The status page goes back in time with this route. The core has to pass its
# query on. The five decisions so far reach the database with a save after a
# quota read.
window() { local now; now=$(date +%s); get "/v0/management/bestbefore/history?from=$((now + $1))&to=$((now + $2))"; }
for _ in $(seq 1 20); do
  window -3600 60
  [ "$CODE" = 200 ] || fail "history: HTTP $CODE: ${BODY:0:400}"
  [ "$(js 'd.sessions.total')" = 5 ] && break
  sleep 1
done
[ "$(js 'd.sessions.total + " " + d.sessions.core + " " + d.sessions.accounts[0].id')" = "5 1 ${IDS[1]}" ] \
  || fail "the last hour should have 5 new sessions, 1 left to the core and most on ${IDS[1]}: $(js 'd.sessions')"
[ "$(js 'd.accounts.filter(a => a.listed && a.samples.length).length + " " + d.accounts.filter(a => !a.listed).map(a => a.id)')" = "3 smoke-imported" ] \
  || fail "the last hour should have the three accounts and the imported one: ${BODY:0:600}"
window 60 120
[ "$CODE" = 400 ] && [ -n "$(js 'd.error')" ] || fail "a time that hasn't come yet: HTTP $CODE: ${BODY:0:400}"
echo "ok: the plugin reads a stretch of the past from its database"

# Refresh on the status page. How many accounts it checks depends on how fast
# this machine is, because the worker checks them by itself too, so the unit
# tests count those.
CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -X POST -H "Authorization: Bearer $MGMT" "$URL/v0/management/bestbefore/refresh") || fail "curl refresh"
BODY=$(cat "$W/body")
[ "$CODE" = 200 ] && [ "$(js 'd.providers.length')" = 1 ] || fail "refresh: HTTP $CODE: ${BODY:0:400}"
for _ in $(seq 1 30); do
  decisions
  [ "$(js 'String(!d.checking)')" = true ] && break
  sleep 1
done
[ "$(js 'String(!d.checking)')" = true ] || fail "the checks that Refresh asked for never ended: ${BODY:0:600}"
echo "ok: the core passes Refresh to the plugin, and its checks end"

# setting <name> <JSON value>: changes one of the plugin's settings. The core
# looks for a newer library only when its config changes.
setting() {
  CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -X PATCH -H "Authorization: Bearer $MGMT" -H 'Content-Type: application/json' \
    -d '{"'"$1"'": '"$2"'}' "$URL/v0/management/plugins/bestbefore/config") || fail "curl plugin config"
  [ "$CODE" = 200 ] || fail "set $1: HTTP $CODE: $(cat "$W/body")"
}

# logged <text>: waits until the core has logged it
logged() {
  for _ in $(seq 1 60); do
    grep -qF "$1" "$W/core.log" && return 0
    sleep 0.5
  done
  fail "the core never logged \"$1\""
}

# polls <path>: how many times the plugin read the account list at that path
polls() { grep -c "GET $1/v8/management/credentials" "$W/mock.log" || true; }

# polled <path> <n>: waits until it has done so more than n times
polled() {
  for _ in $(seq 1 60); do
    [ "$(polls "$1")" -gt "$2" ] && return 0
    sleep 0.5
  done
  fail "the plugin stopped polling at $MOCK$1"
}

# An update that doesn't load. The core has stopped the running version by
# then, so it has to start that one again.
echo "not a library" >"$DIR/bestbefore-v0.0.1.$EXT"
setting tie_hours 11
logged "failed to load plugin bestbefore"
polled "" "$(polls "")"
rm "$DIR/bestbefore-v0.0.1.$EXT"
echo "ok: after an update that doesn't load, the running version goes on"

# An update that does. The core loads the same library under another name as a
# second copy. Only the new one gets the changed address, so a request without
# /second after the new one's first can only come from the old one.
cp "$LIB" "$DIR/bestbefore-v0.0.2.$EXT"
setting management_url "\"$MOCK/second\""
logged "plugin hot reloaded"
polled /second 2
LATE=$(sed '1,/ \/second\//d' "$W/mock.log" | grep -c ' /v8/management/' || true)
[ "$LATE" = 0 ] || fail "the replaced version still runs: it sent $LATE requests after the new version's first"
ask s5
decisions
# The new version read the five from before the update from the database.
[ "$(js 'd.decisions.length')" = 6 ] && [ "$(js 'd.decisions[0].chosen')" = "${IDS[0]}" ] && [ -n "$(js 'd.decisions[0].reason')" ] \
  || fail "the new version should have the next session on top of the five before it: ${BODY:0:600}"
window -3600 60
[ "$CODE" = 200 ] && [ "$(js 'd.accounts.length')" = 4 ] || fail "history after the update: HTTP $CODE: ${BODY:0:400}"
echo "ok: after an update only the new version polls, and it knows the sessions before it"

echo "smoke test passed on $OS/$ARCH"
