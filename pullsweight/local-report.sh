#!/bin/sh
# Sends numbers that exist only on this computer to Pulls Weight on the team
# proxy, read from the logs of two tools that work through agent hooks:
#   - rtk rewrites shell commands after the model asks for them, so the proxy
#     never sees the rewrite. From rtk's history.db, for each command its hook
#     saw: when, the chat, whether rtk rewrote it, the first 120 characters of
#     the command and the tool call ID; and rtk's token savings per hour.
#   - context-mode sends big reads and command output to its sandbox instead
#     of the model. From its session logs: per hour, chat and event type, how
#     many times and how many bytes it kept out of the model's context.
# It sends what is new since its last run, in a header on a model list
# request with the team key. The proxy checks the key, a model list costs
# nothing and counts toward no limit, and a proxy without Pulls Weight
# answers it as a plain model list.
#
# Fair Share's setup installs it as a Claude Code Stop hook, so it runs after
# each turn, in the background. It reads the proxy address and key that setup
# saved in ~/.config/fairshare, and keeps its place in ~/.config/pullsweight.
# The first run sends the last 30 days.
#
#   local-report.sh         start in the background and return at once (the hook)
#   local-report.sh --now   run now and say what happened
#
# Needs sqlite3 with JSON functions (3.38 or newer, or a build with JSON1) and
# curl or wget. PULLSWEIGHT_URL, PULLSWEIGHT_KEY, PULLSWEIGHT_RTK_DB and
# PULLSWEIGHT_CTX_DIR override the address, key, rtk log and context-mode's
# session folder.
set -u

if [ "${1:-}" != --now ]; then
  # Claude Code waits for a hook's output, so the work runs detached.
  nohup sh "$0" --now </dev/null >/dev/null 2>&1 &
  exit 0
fi

FS="$HOME/.config/fairshare"
DIR="$HOME/.config/pullsweight"
CURSOR="$DIR/rtk-cursor"
HEADER="X-Pulls-Weight-Report"
ROWS=15  # commands per request, which keeps the header near 4 KB
HOURS=60 # hours of savings per request

say() { printf 'local-report: %s\n' "$*"; }

BASE="${PULLSWEIGHT_URL:-$(sed -n 's/^base=//p' "$FS/setup-state" 2>/dev/null | head -n 1)}"
KEY="${PULLSWEIGHT_KEY:-$(cat "$FS/key" 2>/dev/null || true)}"
[ -n "$BASE" ] && [ -n "$KEY" ] || { say "no proxy address or key; run the team proxy setup"; exit 0; }
case "$KEY" in *[!A-Za-z0-9._-]*) say "unexpected characters in the key"; exit 0 ;; esac
command -v sqlite3 >/dev/null 2>&1 || { say "needs sqlite3"; exit 0; }

DB="${PULLSWEIGHT_RTK_DB:-}"
if [ -z "$DB" ]; then
  for f in "$HOME/Library/Application Support/rtk/history.db" "${XDG_DATA_HOME:-$HOME/.local/share}/rtk/history.db"; do
    if [ -f "$f" ]; then DB="$f"; break; fi
  done
fi
CTX="${PULLSWEIGHT_CTX_DIR:-$HOME/.claude/context-mode/sessions}"
if { [ -z "$DB" ] || [ ! -f "$DB" ]; } && [ ! -d "$CTX" ]; then
  say "neither rtk's history nor context-mode's sessions are here"; exit 0
fi

q() { sqlite3 -batch -noheader "$DB" "$1" 2>/dev/null; }
[ "$(sqlite3 :memory: "select json_array(1)" 2>/dev/null)" = "[1]" ] || { say "this sqlite3 has no JSON functions"; exit 0; }

mkdir -p "$DIR" && chmod 700 "$DIR"
# One run at a time. A lock older than 10 minutes is left from a run that died.
LOCK="$DIR/.rtk-lock"
if ! mkdir "$LOCK" 2>/dev/null; then
  [ -n "$(find "$LOCK" -maxdepth 0 -mmin +10 2>/dev/null)" ] || { say "another run is going"; exit 0; }
  rmdir "$LOCK" 2>/dev/null; mkdir "$LOCK" 2>/dev/null || exit 0
fi
trap 'rmdir "$LOCK" 2>/dev/null' EXIT

# send <json>: sends one report and succeeds if Pulls Weight answered "ok".
send() {
  v=$(printf '%s' "$1" | base64 | tr -d '\n=' | tr '+/' '-_')
  if command -v curl >/dev/null 2>&1; then
    ans=$(curl -sS -m 20 -o /dev/null -D - -H "Authorization: Bearer $KEY" -H "$HEADER: $v" "$BASE/v1/models" 2>/dev/null)
  elif command -v wget >/dev/null 2>&1; then
    ans=$(wget -S -O /dev/null -T 20 --header "Authorization: Bearer $KEY" --header "$HEADER: $v" "$BASE/v1/models" 2>&1)
  else
    say "needs curl or wget"; return 1
  fi
  ans=$(printf '%s\n' "$ans" | tr -d '\r' | awk -v h="$(printf '%s' "$HEADER" | tr 'A-Z' 'a-z'):" 'tolower($1) == h { $1 = ""; sub(/^ /, ""); print; exit }')
  case "$ans" in
    ok*) return 0 ;;
    "") say "the proxy at $BASE has no Pulls Weight, or didn't answer"; return 1 ;;
    *) say "Pulls Weight refused the report: $ans"; return 1 ;;
  esac
}
sent=0

rtk_part() {
[ -n "$DB" ] && [ -f "$DB" ] || return 0
# The cursor is the last hook decision and the last command row sent.
D=$(sed -n 's/^decisions=//p' "$CURSOR" 2>/dev/null | head -n 1)
C=$(sed -n 's/^commands=//p' "$CURSOR" 2>/dev/null | head -n 1)
if [ -z "$D" ] || [ -z "$C" ]; then
  since="strftime('%Y-%m-%dT%H:%M:%S', 'now', '-30 days')"
  D=$(q "select coalesce(max(id), 0) from hook_decisions where timestamp < $since")
  C=$(q "select coalesce(max(id), 0) from commands where timestamp < $since")
fi
case "$D$C" in ''|*[!0-9]*) say "rtk's log has an unexpected shape"; return 0 ;; esac
save() { printf 'decisions=%s\ncommands=%s\n' "$D" "$C" > "$CURSOR.tmp" && mv "$CURSOR.tmp" "$CURSOR"; }

while :; do
  last=$(q "select max(id) from (select id from hook_decisions where id > $D order by id limit $ROWS)")
  [ -n "$last" ] || break
  json=$(q "select json_object('v', 1, 'd', json_group_array(json_array(
      cast(strftime('%s', substr(timestamp, 1, 19)) as integer), session_id,
      (rewritten_cmd is not null and rewritten_cmd != ''), substr(raw_cmd, 1, 120), tool_use_id)))
    from (select * from hook_decisions where id > $D and id <= $last order by id)")
  send "$json" || return 1
  D=$last
  sent=$((sent + 1))
  save
done

# Savings: the full totals of each hour with new commands, so sending an hour
# again replaces it rather than adding to it.
newc=$(q "select coalesce(max(id), 0) from commands")
case "$newc" in ''|*[!0-9]*) newc=$C ;; esac
if [ "$newc" -gt "$C" ]; then
  hours="(select distinct cast(strftime('%s', substr(timestamp, 1, 13) || ':00:00') as integer) as h from commands where id > $C and id <= $newc)"
  off=0
  while :; do
    json=$(q "select json_object('v', 1, 'd', json_array(), 's', json_group_array(json_array(h, t, n))) from (
        select h, sum(saved_tokens) as t, count(*) as n from (
          select cast(strftime('%s', substr(timestamp, 1, 13) || ':00:00') as integer) as h, saved_tokens from commands
          where cast(strftime('%s', substr(timestamp, 1, 13) || ':00:00') as integer) in (select h from $hours order by h limit $HOURS offset $off))
        group by h)")
    case "$json" in *'"s":[]'*) break ;; esac
    send "$json" || return 1
    sent=$((sent + 1))
    off=$((off + HOURS))
  done
  C=$newc
  save
fi
}

# context-mode: each session log changed since the last run, summed per hour,
# chat and event type, from the start of the hour of the last run, so every
# hour it sends is whole and replaces what was sent before.
ctx_part() {
  [ -d "$CTX" ] || return 0
  STAMP="$DIR/ctx-stamp"
  START="$DIR/.ctx-start"
  : > "$START"
  since=$(cat "$STAMP" 2>/dev/null)
  list="$DIR/.ctx-files"
  rowsfile="$DIR/.ctx-rows"
  case "$since" in ''|*[!0-9]*)
    since=$(sqlite3 :memory: "select strftime('%s', 'now', '-30 days')")
    find "$CTX" -maxdepth 1 -name '*.db' -mtime -31 > "$list" 2>/dev/null ;;
  *) find "$CTX" -maxdepth 1 -name '*.db' -newer "$STAMP" > "$list" 2>/dev/null ;;
  esac
  now=$(sqlite3 :memory: "select strftime('%s', 'now')")
  from=$((since / 3600 * 3600))
  rows=""
  n=0
  flush_rows() {
    [ -n "$rows" ] || return 0
    send "{\"v\":1,\"d\":[],\"s\":[],\"c\":[$rows]}" || return 1
    sent=$((sent + 1))
    rows=""
    n=0
  }
  # Lines, not words: paths may have spaces, and a JSON row would be read as
  # a file name pattern.
  while IFS= read -r f; do
    sqlite3 -batch -noheader "$f" "select json_array(h, session_id, type, count(*), sum(bytes_avoided), sum(bytes_returned)) from (
        select cast(strftime('%s', substr(created_at, 1, 13) || ':00:00') as integer) as h, session_id, type, bytes_avoided, bytes_returned
        from session_events where (bytes_avoided > 0 or bytes_returned > 0) and created_at >= datetime($from, 'unixepoch'))
      group by h, session_id, type" > "$rowsfile" 2>/dev/null || continue
    while IFS= read -r r; do
      [ -n "$r" ] || continue
      rows="${rows:+$rows,}$r"
      n=$((n + 1))
      if [ "$n" -ge 25 ]; then flush_rows || return 1; fi
    done < "$rowsfile"
  done < "$list"
  rm -f "$list" "$rowsfile"
  flush_rows || return 1
  printf '%s\n' "$now" > "$STAMP"
  touch -r "$START" "$STAMP" 2>/dev/null
  rm -f "$START"
}

rtk_part || exit 0
ctx_part || exit 0
say "sent $sent reports to $BASE"
