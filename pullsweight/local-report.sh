#!/bin/sh
# Sends numbers that exist only on this computer to Pulls Weight on the team
# proxy, read from the logs of two tools that work through agent hooks:
#   - rtk rewrites shell commands after the model asks for them, so the proxy
#     never sees the rewrite. From rtk's history.db, for each command its hook
#     saw: when, the chat, whether rtk rewrote it, the first 120 characters of
#     the command and the tool call ID; and rtk's token savings per hour.
#   - context-mode sends big reads and command output to its sandbox instead
#     of the model. From its logs: per hour, chat and tool (context-mode 2) or
#     event type (earlier versions), how many times and how many bytes it kept
#     out of the model's context.
# It sends what is new since its last run, in a header on a model list
# request with the team key. The proxy checks the key, a model list costs
# nothing and counts toward no limit, and a proxy without Pulls Weight
# answers it as a plain model list.
#
# Fair Share's setup installs it as a Claude Code Stop hook, so it runs after
# each turn, in the background. It reads the proxy address and key that setup
# saved in ~/.config/fairshare, and keeps its place in ~/.config/pullsweight.
# Each background run adds what happened to ~/.config/pullsweight/report.log.
# The first run sends the last 30 days.
#
#   local-report.sh         start in the background and return at once (the hook)
#   local-report.sh --now   run now and say what happened
#
# Needs sqlite3 with JSON functions (3.38 or newer, or a build with JSON1) and
# curl or wget. PULLSWEIGHT_URL, PULLSWEIGHT_KEY, PULLSWEIGHT_RTK_DB and
# PULLSWEIGHT_CTX_DIR override the address, key, rtk log and the session
# folder of context-mode before version 2. context-mode 2 keeps its logs in
# $CONTEXT_MODE_DATA_DIR, or ~/.context-mode when that isn't set.
set -u

DIR="$HOME/.config/pullsweight"
LOG="$DIR/report.log"

if [ "${1:-}" != --now ]; then
  # Claude Code waits for a hook's output, so the work runs detached.
  mkdir -p "$DIR" 2>/dev/null && chmod 700 "$DIR" 2>/dev/null
  [ -d "$DIR" ] || LOG=/dev/null
  nohup sh "$0" --now </dev/null >>"$LOG" 2>&1 &
  exit 0
fi

FS="$HOME/.config/fairshare"
CURSOR="$DIR/rtk-cursor"
HEADER="X-Pulls-Weight-Report"
ROWS=15  # commands per request, which keeps the header near 4 KB
HOURS=60 # hours of savings per request

say() { printf '%s local-report: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*"; }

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
CTX2="${CONTEXT_MODE_DATA_DIR:-$HOME/.context-mode}/projects"
if { [ -z "$DB" ] || [ ! -f "$DB" ]; } && [ ! -d "$CTX" ] && [ ! -d "$CTX2" ]; then
  say "neither rtk's history nor context-mode's logs are here"; exit 0
fi

# q <sql>: a query on rtk's log, which fails if sqlite3 can't read it. rtk
# writes to the log after each shell command, so a read waits up to 10
# seconds for the write to finish.
q() { sqlite3 -batch -noheader -cmd ".timeout 10000" "$DB" "$1" 2>/dev/null; }
unreadable() { say "could not read rtk's log after $sent reports; the next run goes on from there"; }
[ "$(sqlite3 :memory: "select json_array(1)" 2>/dev/null)" = "[1]" ] || { say "this sqlite3 has no JSON functions"; exit 0; }

mkdir -p "$DIR" && chmod 700 "$DIR"
# One run at a time. Each report it sends touches the lock, so a lock left
# untouched for 10 minutes is from a run that died.
LOCK="$DIR/.rtk-lock"
if ! mkdir "$LOCK" 2>/dev/null; then
  [ -n "$(find "$LOCK" -maxdepth 0 -mmin +10 2>/dev/null)" ] || { say "another run is going"; exit 0; }
  rmdir "$LOCK" 2>/dev/null; mkdir "$LOCK" 2>/dev/null || exit 0
fi
trap 'rmdir "$LOCK" 2>/dev/null' EXIT

# Keep the log short. It is rewritten in place, so a run that has it open
# keeps adding to its end.
if [ -f "$LOG" ] && [ "$(wc -l < "$LOG")" -gt 200 ]; then
  tail -n 100 "$LOG" > "$LOG.tmp" && cat "$LOG.tmp" > "$LOG"
  rm -f "$LOG.tmp"
fi

# send <json>: sends one report and succeeds if Pulls Weight answered "ok".
send() {
  touch "$LOCK" 2>/dev/null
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
  D=$(q "select coalesce(max(id), 0) from hook_decisions where timestamp < $since") || { unreadable; return 1; }
  C=$(q "select coalesce(max(id), 0) from commands where timestamp < $since") || { unreadable; return 1; }
fi
case "$D$C" in ''|*[!0-9]*) say "rtk's log has an unexpected shape"; return 0 ;; esac
save() { printf 'decisions=%s\ncommands=%s\n' "$D" "$C" > "$CURSOR.tmp" && mv "$CURSOR.tmp" "$CURSOR"; }

while :; do
  last=$(q "select max(id) from (select id from hook_decisions where id > $D order by id limit $ROWS)") || { unreadable; return 1; }
  [ -n "$last" ] || break
  json=$(q "select json_object('v', 1, 'd', json_group_array(json_array(
      cast(strftime('%s', substr(timestamp, 1, 19)) as integer), session_id,
      (rewritten_cmd is not null and rewritten_cmd != ''), substr(raw_cmd, 1, 120), tool_use_id)))
    from (select * from hook_decisions where id > $D and id <= $last order by id)") || { unreadable; return 1; }
  send "$json" || return 1
  D=$last
  sent=$((sent + 1))
  save
done

# Savings: the full totals of each hour with new commands, so sending an hour
# again replaces it rather than adding to it.
newc=$(q "select coalesce(max(id), 0) from commands") || { unreadable; return 1; }
case "$newc" in ''|*[!0-9]*) newc=$C ;; esac
if [ "$newc" -gt "$C" ]; then
  hours="(select distinct cast(strftime('%s', substr(timestamp, 1, 13) || ':00:00') as integer) as h from commands where id > $C and id <= $newc)"
  off=0
  while :; do
    json=$(q "select json_object('v', 1, 'd', json_array(), 's', json_group_array(json_array(h, t, n))) from (
        select h, sum(saved_tokens) as t, count(*) as n from (
          select cast(strftime('%s', substr(timestamp, 1, 13) || ':00:00') as integer) as h, saved_tokens from commands
          where cast(strftime('%s', substr(timestamp, 1, 13) || ':00:00') as integer) in (select h from $hours order by h limit $HOURS offset $off))
        group by h)") || { unreadable; return 1; }
    case "$json" in *'"s":[]'*) break ;; esac
    send "$json" || return 1
    sent=$((sent + 1))
    off=$((off + HOURS))
  done
  C=$newc
  save
fi
}

# context-mode: each log changed since the last run, summed per hour, chat
# and tool or event type, from the start of the hour of the last run, so every
# hour it sends is whole and replaces what was sent before.
#   - context-mode 2 keeps one database per project, $CTX2/<project>/context.db,
#     with a row per tool call in "events". Like its own ctx_stats, it counts
#     calls that have a tool, except ctx_stats and cost rows, and takes the
#     bytes kept out as what the tool produced minus what went to the model.
#   - Earlier versions keep one database per session in $CTX, with
#     bytes_avoided on each row of "session_events".
# One sqlite3 run attaches each changed database in turn and adds up the rows,
# so a chat whose calls sit in two databases still sends whole hours.
ctx_part() {
  [ -d "$CTX" ] || [ -d "$CTX2" ] || return 0
  STAMP="$DIR/ctx-stamp"
  START="$DIR/.ctx-start"
  : > "$START"
  since=$(cat "$STAMP" 2>/dev/null)
  case "$since" in
    ''|*[!0-9]*) since=$(sqlite3 :memory: "select strftime('%s', 'now', '-30 days')"); fresh=1 ;;
    *) fresh=0 ;;
  esac
  now=$(sqlite3 :memory: "select strftime('%s', 'now')")
  from=$((since / 3600 * 3600))
  sql="$DIR/.ctx-sql"
  rowsfile="$DIR/.ctx-rows"
  # changed <db>: the database or its write-ahead log, where new rows wait
  # until a checkpoint, changed since the last run.
  changed() {
    if [ "$fresh" = 1 ]; then
      [ -n "$(find "$1" "$1-wal" -mtime -31 2>/dev/null)" ]
    else
      [ -n "$(find "$1" "$1-wal" -newer "$STAMP" 2>/dev/null)" ]
    fi
  }
  attach() { printf "attach '%s' as l;\n" "$(printf '%s' "$1" | sed "s/'/''/g")" >> "$sql"; }
  printf '.timeout 10000\ncreate temp table r (h integer, s text, k text, n integer, kept integer, ret integer);\n' > "$sql"
  for f in "$CTX2"/*/context.db; do
    [ -f "$f" ] && changed "$f" || continue
    attach "$f"
    cat >> "$sql" <<EOF
insert into r select created_at / 3600000 * 3600 as h, session_id as s, tool as k, count(*),
    sum(sandbox_bytes) - sum(returned_bytes), sum(returned_bytes)
  from l.events where tool is not null and kind <> 'cost' and tool <> 'ctx_stats'
    and (sandbox_bytes > 0 or returned_bytes > 0) and created_at >= $from * 1000
  group by h, s, k;
detach l;
EOF
  done
  for f in "$CTX"/*.db; do
    [ -f "$f" ] && changed "$f" || continue
    attach "$f"
    cat >> "$sql" <<EOF
insert into r select cast(strftime('%s', substr(created_at, 1, 13) || ':00:00') as integer) as h, session_id as s, type as k,
    count(*), sum(bytes_avoided), sum(bytes_returned)
  from l.session_events where (bytes_avoided > 0 or bytes_returned > 0) and created_at >= datetime($from, 'unixepoch')
  group by h, s, k;
detach l;
EOF
  done
  echo "select json_array(h, s, k, sum(n), max(0, sum(kept)), sum(ret)) from r group by h, s, k order by h, s, k;" >> "$sql"
  # A database it can't read adds nothing, and sqlite3 goes on to the next
  # one. Its errors go to the log.
  sqlite3 -batch -noheader :memory: < "$sql" > "$rowsfile"
  rows=""
  n=0
  flush_rows() {
    [ -n "$rows" ] || return 0
    send "{\"v\":1,\"d\":[],\"s\":[],\"c\":[$rows]}" || return 1
    sent=$((sent + 1))
    rows=""
    n=0
  }
  while IFS= read -r r; do
    case "$r" in '['*) ;; *) continue ;; esac
    rows="${rows:+$rows,}$r"
    n=$((n + 1))
    if [ "$n" -ge 25 ]; then flush_rows || return 1; fi
  done < "$rowsfile"
  rm -f "$sql" "$rowsfile"
  flush_rows || return 1
  printf '%s\n' "$now" > "$STAMP"
  touch -r "$START" "$STAMP" 2>/dev/null
  rm -f "$START"
}

rtk_part || exit 0
ctx_part || exit 0
say "sent $sent reports to $BASE"
