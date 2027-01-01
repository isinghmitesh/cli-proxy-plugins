#!/usr/bin/env bash
# Starts a real CLIProxyAPI core with a built Head Start library and checks,
# through the core's HTTP API, that the plugin sends nothing while a request
# runs on the account or shortly after it, sends one message once the account
# is idle, and hands over to a second version without sending another. CI runs
# it on Mac, Linux and Windows.
#
#   scripts/smoke.sh <cli-proxy-api binary> <plugin library> <goos> <goarch>
#
# Run it from the headstart folder. scripts/mock plays the provider and the
# management API the plugin reads. Nothing leaves the machine, and everything
# lives in a temporary folder that is deleted afterwards. Needs go and node.
set -euo pipefail

CORE=$1 LIB=$2 OS=$3 ARCH=$4
PORT=${SMOKE_PORT:-18617}
MPORT=${SMOKE_MOCK_PORT:-18618}
URL="http://127.0.0.1:$PORT"
MOCK="http://127.0.0.1:$MPORT"
W=$(mktemp -d)

# The core is a native program, so on Windows it needs C:/... paths, not /tmp/...
native() { if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else printf '%s' "$1"; fi; }

DIR="$W/plugins/$OS/$ARCH" EXT=${LIB##*.}
mkdir -p "$DIR" "$W/auth"
# The core uses the library's basename as the plugin ID.
cp "$LIB" "$DIR/headstart.$EXT"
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
    headstart:
      enabled: true
      management_url: "$MOCK"
      management_key: "$MGMT"
      wait_minutes: 0.1
      history_file: "$(native "$W/history.db")"
EOF

"$MOCK_BIN" -listen "127.0.0.1:$MPORT" -key "$MGMT" -delay 25s >"$W/mock.log" 2>&1 &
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

# js <expression over d, the last response body>: prints the result
js() { node -e 'const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8")); const v = ('"$1"'); process.stdout.write(typeof v === "string" ? v : JSON.stringify(v));' "$(native "$W/body")"; }
# get <path>: management GET into CODE and BODY
get() {
  CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -H "Authorization: Bearer $MGMT" "$URL$1") || fail "curl $1"
  BODY=$(cat "$W/body")
}
# until_true <expression over the plugin's status> <what should have happened> [tries, 80 by default]
until_true() {
  for _ in $(seq 1 "${3:-80}"); do
    get /v0/management/headstart/status
    [ "$CODE" = 200 ] && [ "$(js "String(!!($1))")" = true ] && return 0
    sleep 0.5
  done
  fail "$2: HTTP $CODE: ${BODY:0:800}"
}
# said <word>: how often the plugin made the provider do that
said() { grep -c " $1\$" "$W/mock.log" || true; }

get /v0/management/plugins
[ "$CODE" = 200 ] || fail "plugin list: HTTP $CODE"
[ "$(js 'String(!!(d.plugins.find(p => p.id === "headstart") || {}).registered)')" = true ] || fail "headstart is not registered: ${BODY:0:400}"
echo "ok: the core loaded and registered headstart"

# The plugin reads the mock here, so check that the core itself still has the
# routes the plugin uses. Without an account, api-call answers HTTP 400 and
# calls nobody. A route the core dropped answers 404.
get /v8/management/credentials
[ "$CODE" = 200 ] && [ "$(js 'String(Array.isArray(d.files))')" = true ] || fail "the core's account list: HTTP $CODE: ${BODY:0:400}"
CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -X POST -H "Authorization: Bearer $MGMT" -H 'Content-Type: application/json' \
  -d '{}' "$URL/v8/management/requests/api-call") || fail "curl api-call"
[ "$CODE" = 400 ] || fail "the core's api-call route: HTTP $CODE: $(cat "$W/body")"
echo "ok: the core has the routes the plugin uses"

CODE=$(curl -sS -o "$W/body" -w '%{http_code}' "$URL/v0/resource/plugins/headstart/status") || fail "curl status page"
grep -q '<title>Head Start</title>' "$W/body" && [ "$CODE" = 200 ] || fail "status page: HTTP $CODE"
echo "ok: the status page is served"

CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -H "Authorization: Bearer $CLIENT" "$URL/v1/models") || fail "curl /v1/models"
MODEL=$(js '(d.data.find(m => m.id.startsWith("claude-")) || {}).id || ""')
[ -n "$MODEL" ] || fail "the core lists no Claude model: $(head -c 300 "$W/body")"

# A request that takes 25 seconds, four times the plugin's wait. The core names the
# account it picked, and the mock then lists that account.
curl -sS -o "$W/answer" -w '%{http_code}' "$URL/v1/messages" \
  -H "Authorization: Bearer $CLIENT" -H 'Content-Type: application/json' -H 'anthropic-version: 2023-06-01' \
  -d '{"model":"'"$MODEL"'","max_tokens":16,"messages":[{"role":"user","content":"hello"}]}' >"$W/code" &
ASK=$!
until_true 'Object.keys(d.running).length === 1' "the plugin never saw the running request"
ID=$(js 'Object.keys(d.running)[0]')
curl -fsS -o /dev/null -X POST "$MOCK/account" --data-raw "$ID" || fail "name the account"
until_true 'd.accounts[0] && d.accounts[0].state === "busy" && d.accounts[0].running === 1' "the account should be busy while the request runs"
echo "ok: the plugin sees the running request and its account"

wait "$ASK" || fail "the request failed"
[ "$(cat "$W/code")" = 200 ] || fail "the request: HTTP $(cat "$W/code"): $(head -c 300 "$W/answer")"
until_true 'd.accounts[0].state === "waiting" && d.accounts[0].last_use && !Object.keys(d.running).length' "the wait should start over after the request"
[ "$(said message)" = 0 ] || fail "the plugin sent a message while the account was used"
echo "ok: no message while the request ran, and the wait started over after it"

until_true 'd.accounts[0].state === "sent" && d.accounts[0].windows.length === 0' "the idle account never got its message"
# The plugin asks the provider 75 seconds after the message.
until_true 'd.accounts[0].state === "running" && d.accounts[0].windows.length === 1 && d.accounts[0].windows[0].by === "message"' "the plugin never confirmed the window" 240
[ "$(said message)" = 1 ] || fail "the plugin sent $(said message) messages"
echo "ok: the idle account got one message, and its window runs"

# An update. The core loads the same library under another name as a second
# copy. Only the new one gets the changed address, so a request without
# /second after the new one's first can only come from the old one.
cp "$LIB" "$DIR/headstart-v0.0.2.$EXT"
CODE=$(curl -sS -o "$W/body" -w '%{http_code}' -X PATCH -H "Authorization: Bearer $MGMT" -H 'Content-Type: application/json' \
  -d '{"management_url": "'"$MOCK/second"'"}' "$URL/v0/management/plugins/headstart/config") || fail "curl plugin config"
[ "$CODE" = 200 ] || fail "set management_url: HTTP $CODE: $(cat "$W/body")"
for _ in $(seq 1 120); do
  [ "$(grep -c 'GET /second/v8/management/credentials' "$W/mock.log" || true)" -ge 2 ] && break
  sleep 0.5
done
[ "$(grep -c 'GET /second/v8/management/credentials' "$W/mock.log" || true)" -ge 2 ] || fail "the new version never read the accounts twice"
grep -qF "plugin hot reloaded" "$W/core.log" || fail "the core didn't load the second version"
LATE=$(sed '1,/ \/second\//d' "$W/mock.log" | grep -c ' /v8/management/' || true)
[ "$LATE" = 0 ] || fail "the replaced version still runs: it sent $LATE requests after the new version's first"
until_true 'd.accounts[0].state === "running" && d.accounts[0].last_use && d.accounts[0].windows.length === 1 && d.accounts[0].windows[0].by === "message"' "the new version should know the window from the database"
[ "$(said message)" = 1 ] || fail "the update sent another message"
echo "ok: after an update only the new version runs, and it knows the window and the last use"

echo "smoke test passed on $OS/$ARCH"
