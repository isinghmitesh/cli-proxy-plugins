#!/bin/sh
# Team proxy setup for Claude Code, Codex and the Antigravity CLI (agy).
#
#   curl -fsSL <this file's URL> | FAIRSHARE_URL=https://<proxy> FAIRSHARE_KEY=sk-team-... sh
#   curl -fsSL <this file's URL> | sh -s -- --undo
#   wget -qO- <this file's URL> | FAIRSHARE_URL=https://<proxy> FAIRSHARE_KEY=sk-team-... sh
#
# The usage page gives each person this line with their key, the proxy address and
# the agy models (FAIRSHARE_AGY_MODEL, FAIRSHARE_AGY_MODELS) filled in. It downloads
# this file from GitHub at the tag of the plugin version the proxy runs.
#
# By default, it checks for Claude Code, Codex and agy, installs any missing ones
# using each vendor's official installer (--no-install skips installing), and sets
# up whichever are present:
#   Claude Code  ~/.claude/settings.json: ANTHROPIC_BASE_URL and ANTHROPIC_AUTH_TOKEN under "env".
#   Codex        ~/.codex/config.toml: a "fairshare" model provider, made the default.
#   agy          ~/.gemini/antigravity-cli/settings.json: modelProvider "gemini", a default model
#                and team models. Your shell profile gets GOOGLE_GEMINI_BASE_URL and GEMINI_API_KEY.
#                Desktop apps get GOOGLE_GEMINI_BASE_URL from
#                ~/.config/environment.d/fairshare.conf on Linux, or from a launchd agent on a Mac.
#   T3 Code      ~/.t3/userdata/settings.json, if T3 Code is set up on this computer: its Antigravity
#                provider signs in with the team key and gets GOOGLE_GEMINI_BASE_URL. Its model picker
#                hides the Gemini models the proxy's model list doesn't have. T3 Code keeps Antigravity
#                off until it's turned on. --enable-t3-antigravity or FAIRSHARE_ENABLE_T3_ANTIGRAVITY=1
#                turns it on, and --undo turns it off again.
#   rtk and      if the proxy runs the Pulls Weight plugin and rtk or context-mode is here, a Claude
#   context-mode Code Stop hook runs ~/.config/pullsweight/local-report.sh after each turn. Both work
#                on this computer, where the proxy can't see them, and the reporter sends their own
#                counts to Pulls Weight with the team key. It needs sqlite3 3.38 or newer.
# agy's default model is FAIRSHARE_AGY_MODEL if the proxy's model list has it, else the
# first one in AGY_DEFAULTS below that the list has. agy's own default may not be in the pool.
# The key is saved once in ~/.config/fairshare/key, readable only by you. Each file is copied to
# <file>.fairshare-<time> before it changes. Run it again to change the key; --undo removes it all.
# With --no-install, the only network requests are the key check against the team proxy and,
# for the Pulls Weight reporter, its download from GitHub.
set -eu

BASE="${FAIRSHARE_URL:-}"
AGY_MODEL="${FAIRSHARE_AGY_MODEL:-}"
AGY_MODELS="${FAIRSHARE_AGY_MODELS:-}"
CLAUDE_INSTALL_URL="${FAIRSHARE_CLAUDE_INSTALL_URL:-https://claude.ai/install.sh}"
CODEX_INSTALL_URL="${FAIRSHARE_CODEX_INSTALL_URL:-https://chatgpt.com/codex/install.sh}"
AGY_INSTALL_URL="${FAIRSHARE_AGY_INSTALL_URL:-https://antigravity.google/cli/install.sh}"

MODE=install
NO_INSTALL=0
case "${FAIRSHARE_NO_INSTALL:-0}" in
  1|true|TRUE|yes|YES) NO_INSTALL=1 ;;
esac
# Older versions of this script exit on an unknown option but ignore an unknown
# variable, so a caller that may get an older version sets the variable.
T3_ON=0
case "${FAIRSHARE_ENABLE_T3_ANTIGRAVITY:-0}" in
  1|true|TRUE|yes|YES) T3_ON=1 ;;
esac
while [ "$#" -gt 0 ]; do
  case "$1" in
    --undo|undo) MODE=undo ;;
    --no-install) NO_INSTALL=1 ;;
    --enable-t3-antigravity) T3_ON=1 ;;
    "") ;;
    *) echo "usage: setup.sh [--undo] [--no-install] [--enable-t3-antigravity]" >&2; exit 2 ;;
  esac
  shift
done

DIR="$HOME/.config/fairshare"
KEYFILE="$DIR/key"
STATE="$DIR/setup-state"
STAMP=$(date +%Y%m%d-%H%M%S)
BEGIN="# >>> fairshare >>>"
END="# <<< fairshare <<<"
CLAUDE_DIR="${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
CODEX_DIR="${CODEX_HOME:-$HOME/.codex}"
AGY_DIR="$HOME/.gemini/antigravity-cli"
# Tests set FAIRSHARE_OS and FAIRSHARE_LAUNCHCTL, so they never change the real launchd.
OS="${FAIRSHARE_OS:-$(uname -s)}"
LAUNCHCTL="${FAIRSHARE_LAUNCHCTL:-launchctl}"
ENVD_FILE="${XDG_CONFIG_HOME:-$HOME/.config}/environment.d/fairshare.conf"
ENVD_MARK="# Added by the team proxy setup. Its --undo removes this file."
AGENT_LABEL="fairshare.env"
AGENT_FILE="$HOME/Library/LaunchAgents/$AGENT_LABEL.plist"
# T3 Code runs agy with its own settings folder, sign-in method and environment.
T3_FILE="${T3CODE_HOME:-$HOME/.t3}/userdata/settings.json"
T3_AGY='"providerInstances","antigravity"'
# T3 Code's list of the Antigravity models agy offers, saved when it last checked them.
T3_CACHE="${T3CODE_HOME:-$HOME/.t3}/caches/antigravity.json"
T3_HIDDEN='"providerModelPreferences","antigravity","hiddenModels"'
T3_HIDE=""
T3_OLD_HIDE=""
# 1 when a run of this script turned Antigravity on in T3 Code, so --undo turns it off.
T3_OLD_ON=""
T3_DONE=0
# agy model ID and the label agy's settings take for it, best first.
AGY_DEFAULTS='gemini-4-hydrogen|Gemini 4 Hydrogen (High)
gemini-4-neon|Gemini 4 Neon (High)
gemini-4-carbon|Gemini 4 Carbon (High)
gemini-3.8-flash|Gemini 3.8 Flash (High)'
MODELS=""
HDRS=""
AGY_UNSERVED=""
# Pulls Weight's version, from its answer to the key check. Empty when the proxy doesn't run it.
PW_VERSION=""
PW_DIR="$HOME/.config/pullsweight"
PW_REPORTER="$PW_DIR/local-report.sh"
# The Stop hook's command, as a JSON string for json_edit.
PW_HOOK="sh \\\"$PW_REPORTER\\\""

trap 'rm -f "$DIR/.install.$$" ${MODELS:+"$MODELS"} ${HDRS:+"$HDRS"} 2>/dev/null || true' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

say() { printf '%s\n' "$*"; }
die() { printf 'fairshare setup: %s\n' "$*" >&2; exit 1; }

case "$HOME" in *'"'*|*'\'*) die "your home folder path contains a quote or backslash; set up by hand" ;; esac

# State from the last install, so --undo removes exactly what was added.
state_get() { [ -f "$STATE" ] && sed -n "s/^$1=//p" "$STATE" | head -n 1 || true; }
if [ "$MODE" = undo ]; then
  s=$(state_get base); [ -n "$s" ] && BASE="$s"
  s=$(state_get agy_model); [ -n "$s" ] && AGY_MODEL="$s"
fi
T3_OLD_HIDE=$(state_get t3_hidden)
T3_OLD_ON=$(state_get t3_enabled)

# ---- JSON editing: osascript (macOS), node or python3. Same edit logic in each. ----
JS_EDIT='function fairshareEdit(text, ops) {
  text = (text || "").replace(/^\uFEFF/, "");
  var o = text.trim() ? JSON.parse(text) : {};
  if (o === null || typeof o !== "object" || Array.isArray(o)) throw new Error("not a JSON object");
  ops.forEach(function (x) {
    var op = x[0], path = x[1], cur = o;
    for (var j = 0; j < path.length - 1; j++) {
      var nx = cur[path[j]];
      if (nx === null || typeof nx !== "object" || Array.isArray(nx)) {
        if (op !== "set" && op !== "setentry" && op !== "addhook" && !(op === "hide" && x[3].length)) return;
        nx = cur[path[j]] = {};
      }
      cur = nx;
    }
    var k = path[path.length - 1];
    var named = function (e) { return e !== null && typeof e === "object" && !Array.isArray(e) && e.name === x[2]; };
    if (op === "set") cur[k] = x[2];
    else if (op === "del") { if (x.length < 3 || JSON.stringify(cur[k]) === JSON.stringify(x[2])) delete cur[k]; }
    else if (op === "delprefix") { var t = cur[k]; if (t && typeof t === "object" && !Array.isArray(t)) Object.keys(t).forEach(function (n) { if (n.indexOf(x[2]) === 0) delete t[n]; }); }
    else if (op === "prune") { var p = cur[k]; if (p && typeof p === "object" && !Array.isArray(p) && Object.keys(p).length === 0) delete cur[k]; }
    else if (op === "setentry") {
      if (!Array.isArray(cur[k])) cur[k] = [];
      var a = cur[k], i = 0;
      while (i < a.length && !named(a[i])) i++;
      a[i] = { name: x[2], value: x[3], sensitive: false };
    } else if (op === "delentry" && Array.isArray(cur[k])) {
      cur[k] = cur[k].filter(function (e) { return !(named(e) && e.value === x[3]); });
      if (cur[k].length === 0) delete cur[k];
    } else if (op === "addhook") {
      if (!Array.isArray(cur[k])) cur[k] = [];
      var has = cur[k].some(function (g) {
        return g !== null && typeof g === "object" && Array.isArray(g.hooks) && g.hooks.some(function (e) { return e !== null && typeof e === "object" && e.command === x[2]; });
      });
      if (!has) cur[k].push({ hooks: [{ type: "command", command: x[2] }] });
    } else if (op === "delhook" && Array.isArray(cur[k])) {
      cur[k] = cur[k].map(function (g) {
        if (g === null || typeof g !== "object" || !Array.isArray(g.hooks)) return g;
        var kept = g.hooks.filter(function (e) { return !(e !== null && typeof e === "object" && e.command === x[2]); });
        if (kept.length === g.hooks.length) return g;
        if (!kept.length) return null;
        var c = {};
        Object.keys(g).forEach(function (n) { c[n] = g[n]; });
        c.hooks = kept;
        return c;
      }).filter(function (g) { return g !== null; });
      if (cur[k].length === 0) delete cur[k];
    } else if (op === "hide") {
      var h = (Array.isArray(cur[k]) ? cur[k] : []).filter(function (e) { return x[2].indexOf(e) < 0; });
      x[3].forEach(function (e) { if (h.indexOf(e) < 0) h.push(e); });
      if (h.length) cur[k] = h; else delete cur[k];
    }
  });
  return JSON.stringify(o, null, 2) + "\n";
}'
JS_NODE='var fs = require("fs"); var f = process.argv[1], ops = JSON.parse(process.argv[2]);
var t = fs.existsSync(f) ? fs.readFileSync(f, "utf8") : "";
fs.writeFileSync(f, fairshareEdit(t, ops));'
JS_JXA='ObjC.import("Foundation");
function run(argv) {
  var f = argv[0], ops = JSON.parse(argv[1]), t = "";
  if ($.NSFileManager.defaultManager.fileExistsAtPath(f)) {
    var s = $.NSString.stringWithContentsOfFileEncodingError(f, $.NSUTF8StringEncoding, null);
    if (s.isNil()) throw new Error("cannot read " + f);
    t = ObjC.unwrap(s);
  }
  if (!$(fairshareEdit(t, ops)).writeToFileAtomicallyEncodingError(f, false, $.NSUTF8StringEncoding, null)) throw new Error("cannot write " + f);
  return "";
}'
PY_EDIT='import json, os, sys
f, ops = sys.argv[1], json.loads(sys.argv[2])
t = open(f, encoding="utf-8").read() if os.path.exists(f) else ""
t = t.lstrip("\ufeff")
o = json.loads(t) if t.strip() else {}
if not isinstance(o, dict): raise SystemExit("not a JSON object")
for x in ops:
    op, path, cur, ok = x[0], x[1], o, True
    for p in path[:-1]:
        nx = cur.get(p)
        if not isinstance(nx, dict):
            if op not in ("set", "setentry", "addhook") and not (op == "hide" and x[3]): ok = False; break
            nx = cur[p] = {}
        cur = nx
    if not ok: continue
    k = path[-1]
    named = lambda e: isinstance(e, dict) and e.get("name") == x[2]
    if op == "set": cur[k] = x[2]
    elif op == "del":
        if len(x) < 3 or (k in cur and cur[k] == x[2]): cur.pop(k, None)
    elif op == "delprefix" and isinstance(cur.get(k), dict):
        for n in [n for n in cur[k] if n.startswith(x[2])]: del cur[k][n]
    elif op == "prune" and isinstance(cur.get(k), dict) and not cur[k]: del cur[k]
    elif op == "setentry":
        if not isinstance(cur.get(k), list): cur[k] = []
        a, e = cur[k], {"name": x[2], "value": x[3], "sensitive": False}
        i = next((i for i, v in enumerate(a) if named(v)), len(a))
        if i == len(a): a.append(e)
        else: a[i] = e
    elif op == "delentry" and isinstance(cur.get(k), list):
        cur[k] = [v for v in cur[k] if not (named(v) and v.get("value") == x[3])]
        if not cur[k]: del cur[k]
    elif op == "addhook":
        if not isinstance(cur.get(k), list): cur[k] = []
        if not any(isinstance(g, dict) and isinstance(g.get("hooks"), list) and any(isinstance(e, dict) and e.get("command") == x[2] for e in g["hooks"]) for g in cur[k]):
            cur[k].append({"hooks": [{"type": "command", "command": x[2]}]})
    elif op == "delhook" and isinstance(cur.get(k), list):
        out = []
        for g in cur[k]:
            if isinstance(g, dict) and isinstance(g.get("hooks"), list):
                kept = [e for e in g["hooks"] if not (isinstance(e, dict) and e.get("command") == x[2])]
                if len(kept) != len(g["hooks"]):
                    if not kept: continue
                    g = dict(g); g["hooks"] = kept
            out.append(g)
        if out: cur[k] = out
        else: del cur[k]
    elif op == "hide":
        h = [e for e in (cur[k] if isinstance(cur.get(k), list) else []) if e not in x[2]]
        h += [e for e in dict.fromkeys(x[3]) if e not in h]
        if h: cur[k] = h
        else: cur.pop(k, None)
open(f, "w", encoding="utf-8").write(json.dumps(o, indent=2, ensure_ascii=False) + "\n")'

JSON_TOOL="${FAIRSHARE_JSON_TOOL:-}"
if [ -z "$JSON_TOOL" ]; then
  if [ "$(uname -s)" = Darwin ] && command -v osascript >/dev/null 2>&1; then JSON_TOOL=jxa
  elif command -v node >/dev/null 2>&1; then JSON_TOOL=node
  elif command -v python3 >/dev/null 2>&1; then JSON_TOOL=python
  else JSON_TOOL=none
  fi
fi

json_edit() { # file ops-json
  case "$JSON_TOOL" in
    jxa) osascript -l JavaScript -e "$JS_EDIT
$JS_JXA" "$1" "$2" >/dev/null ;;
    node) node -e "$JS_EDIT
$JS_NODE" "$1" "$2" ;;
    python) python3 -c "$PY_EDIT" "$1" "$2" ;;
    *) return 3 ;;
  esac
}

# Drops the lines from BEGIN to END, and the one blank line the install put before BEGIN.
AWK_STRIP='
  $0 == b { skip = 1; pend = 0; next }
  $0 == e { skip = 0; next }
  skip { next }
  pend { print ""; pend = 0 }
  $0 == "" { pend = 1; next }
  { print }
  END { if (pend) print "" }'
# The same for Codex's config.toml, but it keeps other programs' lines between BEGIN and END.
# Codex adds new tables before the closing comment, so they end up inside the block. Only the
# fairshare tables go: their header, their keys and the blank lines after them.
AWK_STRIP_CODEX='
  $0 == b { block = 1; own = 0; pend = 0; next }
  $0 == e { if (own) pend = 0; block = 0; own = 0; next }
  block && /^[ \t]*\[/ {
    own = ($0 ~ /^[ \t]*\[model_providers\.fairshare(\]|\.)/)
    if (own) { pend = 0; next }
  }
  own && $0 == "" { pend = 1; next }
  own && $0 !~ /^[ \t]*#/ { pend = 0; next }
  pend { print ""; pend = 0 }
  $0 == "" { pend = 1; next }
  { print }
  END { if (pend) print "" }'

backup() { if [ -f "$1" ]; then cp -p "$1" "$1.fairshare-$STAMP"; fi; }

# Writes through symlinks and keeps the file's permissions.
replace_with() { cat "$2" > "$1"; rm -f "$2"; }

strip_block() {
  [ -f "$1" ] || return 0
  grep -qF "$BEGIN" "$1" || return 0
  awk -v b="$BEGIN" -v e="$END" "$AWK_STRIP" "$1" > "$1.tg.$$" || return 1
  replace_with "$1" "$1.tg.$$"
}

# ---- Installing missing agents ----
run_installer() { # shell url
  inst_sh="$1"; inst_url="$2"
  if ! command -v "$inst_sh" >/dev/null 2>&1; then
    say "  needs $inst_sh to run the installer"
    return 1
  fi
  tmp_inst="$DIR/.install.$$"
  rm -f "$tmp_inst"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --connect-timeout 20 -m 60 -o "$tmp_inst" "$inst_url" || { rm -f "$tmp_inst"; return 1; }
  elif command -v wget >/dev/null 2>&1; then
    tries=""
    wget --help 2>&1 | grep -q -e '--tries' && tries="--tries=1"
    wget -q -T 20 $tries -O "$tmp_inst" "$inst_url" || { rm -f "$tmp_inst"; return 1; }
  else
    say "  needs curl or wget to download the installer"
    return 1
  fi
  rc=0
  "$inst_sh" "$tmp_inst" < /dev/null || rc=$?
  rm -f "$tmp_inst"
  return "$rc"
}

# ---- Claude Code ----
claude_installed() { command -v claude >/dev/null 2>&1 || [ -x "$HOME/.local/bin/claude" ]; }
claude_cli_install() { run_installer bash "$CLAUDE_INSTALL_URL"; }
claude_install() {
  f="$CLAUDE_DIR/settings.json"
  mkdir -p "$CLAUDE_DIR"
  backup "$f"
  json_edit "$f" "[[\"set\",[\"env\",\"ANTHROPIC_BASE_URL\"],\"$BASE\"],[\"set\",[\"env\",\"ANTHROPIC_AUTH_TOKEN\"],\"$KEY\"]]" || return 1
  chmod 600 "$f"
  say "  Claude Code: $f"
}
claude_undo() {
  f="$CLAUDE_DIR/settings.json"
  [ -f "$f" ] || return 0
  grep -q '"ANTHROPIC_AUTH_TOKEN"' "$f" || return 0
  backup "$f"
  ops="[[\"del\",[\"env\",\"ANTHROPIC_BASE_URL\"],\"$BASE\"]"
  [ -n "$KEY" ] && ops="$ops,[\"del\",[\"env\",\"ANTHROPIC_AUTH_TOKEN\"],\"$KEY\"]"
  json_edit "$f" "$ops,[\"prune\",[\"env\"]]]" || return 1
  say "  Claude Code: removed from $f"
}

# ---- Pulls Weight's reporter for rtk and context-mode ----
# fetch <url> <file>: downloads with curl or wget.
fetch() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --connect-timeout 20 -m 60 -o "$2" "$1"
  elif command -v wget >/dev/null 2>&1; then
    tries=""
    wget --help 2>&1 | grep -q -e '--tries' && tries="--tries=1"
    wget -q -T 20 $tries -O "$2" "$1"
  else
    return 1
  fi
}
rtk_install() {
  [ -n "$PW_VERSION" ] || return 0
  # context-mode 2 logs to $CONTEXT_MODE_DATA_DIR or ~/.context-mode, earlier versions to Claude Code's folder.
  command -v rtk >/dev/null 2>&1 || [ -d "${CONTEXT_MODE_DATA_DIR:-$HOME/.context-mode}/projects" ] \
    || [ -d "$CLAUDE_DIR/context-mode/sessions" ] || return 0
  claude_installed || [ -d "$CLAUDE_DIR" ] || return 0
  if ! command -v sqlite3 >/dev/null 2>&1 || [ "$(sqlite3 :memory: 'select json_array(1)' 2>/dev/null)" != "[1]" ]; then
    say "  rtk and context-mode: Pulls Weight can't read their logs here without sqlite3 3.38 or newer, skipped"
    return 0
  fi
  # The reporter from the release of the Pulls Weight version the proxy runs.
  pw_ref=main
  case "$PW_VERSION" in
    *[!0-9.]*|"") ;;
    *.*.*) pw_ref="pullsweight-v$PW_VERSION" ;;
  esac
  pw_url="${FAIRSHARE_PULLSWEIGHT_SCRIPTS:-https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/$pw_ref/pullsweight}/local-report.sh"
  mkdir -p "$PW_DIR"
  chmod 700 "$PW_DIR"
  if ! fetch "$pw_url" "$PW_REPORTER.tmp" || [ "$(head -n 1 "$PW_REPORTER.tmp" 2>/dev/null)" != "#!/bin/sh" ]; then
    rm -f "$PW_REPORTER.tmp"
    say "  rtk and context-mode: could not download the Pulls Weight reporter from $pw_url, skipped"
    return 0
  fi
  mv "$PW_REPORTER.tmp" "$PW_REPORTER"
  chmod 700 "$PW_REPORTER"
  f="$CLAUDE_DIR/settings.json"
  mkdir -p "$CLAUDE_DIR"
  backup "$f"
  json_edit "$f" "[[\"addhook\",[\"hooks\",\"Stop\"],\"$PW_HOOK\"]]" || return 1
  chmod 600 "$f"
  say "  rtk and context-mode: Claude Code sends their counts to Pulls Weight after each turn ($PW_REPORTER)"
}
rtk_undo() {
  f="$CLAUDE_DIR/settings.json"
  if [ -f "$f" ] && grep -qF "pullsweight/local-report.sh" "$f"; then
    backup "$f"
    json_edit "$f" "[[\"delhook\",[\"hooks\",\"Stop\"],\"$PW_HOOK\"],[\"prune\",[\"hooks\"]]]" || return 1
    say "  rtk and context-mode: removed the Pulls Weight reporter from $f"
  fi
  rm -f "$PW_REPORTER" "$PW_DIR/rtk-cursor" "$PW_DIR/ctx-stamp" "$PW_DIR/.ctx-start" "$PW_DIR/.ctx-files" "$PW_DIR/.ctx-rows" \
    "$PW_DIR/.ctx-sql" "$PW_DIR/report.log" "$PW_DIR/report.log.tmp"
  rmdir "$PW_DIR/.rtk-lock" 2>/dev/null || true
  rmdir "$PW_DIR" 2>/dev/null || true
}

# ---- Codex ----
codex_installed() { command -v codex >/dev/null 2>&1 || [ -x "$HOME/.local/bin/codex" ] || { [ -n "${CODEX_INSTALL_DIR:-}" ] && [ -x "$CODEX_INSTALL_DIR/codex" ]; }; }
codex_cli_install() { ( export CODEX_NON_INTERACTIVE=1; run_installer sh "$CODEX_INSTALL_URL" ); }
codex_clean() {
  f="$1"
  [ -f "$f" ] || return 0
  awk -v b="$BEGIN" -v e="$END" '
    $0 == "model_provider = \"fairshare\" # fairshare" { next }
    /^# fairshare-previous: / { sub(/^# fairshare-previous: /, "") }
    '"$AWK_STRIP_CODEX" "$f" > "$f.tg.$$" || return 1
  replace_with "$f" "$f.tg.$$"
}
codex_install() {
  f="$CODEX_DIR/config.toml"
  mkdir -p "$CODEX_DIR"
  backup "$f"
  codex_clean "$f" || return 1
  if [ -f "$f" ] && grep -q '^[[:space:]]*\[model_providers\.fairshare[].]' "$f"; then
    say "  Codex: skipped, $f already has its own [model_providers.fairshare]"
    return 0
  fi
  [ -f "$f" ] || : > "$f"
  awk -v url="$BASE/v1" -v keyfile="$KEYFILE" -v b="$BEGIN" -v e="$END" '
    !done && /^[ \t]*\[/ { print "model_provider = \"fairshare\" # fairshare"; done = 1 }
    !done && /^[ \t]*model_provider[ \t]*=/ { print "# fairshare-previous: " $0; next }
    { print }
    END {
      if (!done) print "model_provider = \"fairshare\" # fairshare"
      print ""
      print b
      print "[model_providers.fairshare]"
      print "name = \"Team proxy\""
      print "base_url = \"" url "\""
      print "wire_api = \"responses\""
      print "supports_websockets = false"
      print ""
      print "[model_providers.fairshare.auth]"
      print "command = \"/bin/cat\""
      print "args = [\"" keyfile "\"]"
      print e
    }' "$f" > "$f.tg.$$" || return 1
  replace_with "$f" "$f.tg.$$"
  say "  Codex: $f"
}
codex_undo() {
  f="$CODEX_DIR/config.toml"
  [ -f "$f" ] || return 0
  grep -qF "$BEGIN" "$f" || grep -q '# fairshare' "$f" || return 0
  backup "$f"
  codex_clean "$f" || return 1
  say "  Codex: removed from $f"
}

# ---- Antigravity CLI (agy) ----
agy_installed() { command -v agy >/dev/null 2>&1 || [ -x "$HOME/.local/bin/agy" ]; }
agy_cli_install() { run_installer bash "$AGY_INSTALL_URL"; }
want_profile() {
  sh_name=$(basename "${SHELL:-sh}")
  case "$1" in
    "$HOME/.zshrc") [ "$sh_name" = zsh ] || [ -f "$1" ] ;;
    "$HOME/.bashrc") [ "$sh_name" = bash ] || [ -f "$1" ] ;;
    "$HOME/.bash_profile") [ "$sh_name" = bash ] && [ -f "$1" ] ;;
    *) return 1 ;;
  esac
}
agy_install() {
  f="$AGY_DIR/settings.json"
  mkdir -p "$AGY_DIR"
  backup "$f"
  ops="[[\"set\",[\"modelProvider\"],\"gemini\"],[\"delprefix\",[\"customModelsConfig\",\"customModels\"],\"team-\"]"
  [ -n "$AGY_MODEL" ] && ops="$ops,[\"set\",[\"model\"],\"$AGY_MODEL\"]"
  for m in $AGY_MODELS; do
    ops="$ops,[\"set\",[\"customModelsConfig\",\"customModels\",\"team-$m\"],{\"modelName\":\"gemini-api://$m\",\"label\":\"$m (team)\"}]"
  done
  json_edit "$f" "$ops,[\"prune\",[\"customModelsConfig\",\"customModels\"]],[\"prune\",[\"customModelsConfig\"]]]" || return 1
  [ -z "$AGY_UNSERVED" ] || say "  agy: the team proxy doesn't serve the configured model $AGY_UNSERVED"
  if [ -n "$AGY_MODEL" ]; then
    say "  agy: $f (model: $AGY_MODEL)"
  else
    say "  agy: $f"
    say "  agy: the team proxy has none of the Gemini models agy knows, so pick one with /model"
  fi
  for p in "$HOME/.zshrc" "$HOME/.bashrc" "$HOME/.bash_profile"; do
    want_profile "$p" || continue
    backup "$p"
    strip_block "$p" || return 1
    {
      printf '\n%s\n' "$BEGIN"
      printf 'export GOOGLE_GEMINI_BASE_URL="%s"\n' "$BASE"
      printf '%s\n' 'if [ -r "$HOME/.config/fairshare/key" ]; then export GEMINI_API_KEY="$(cat "$HOME/.config/fairshare/key")"; fi'
      printf '%s\n' "$END"
    } >> "$p"
    say "  agy: $p (GOOGLE_GEMINI_BASE_URL, GEMINI_API_KEY)"
  done
  case "$(basename "${SHELL:-sh}")" in
    zsh|bash|sh|dash) ;;
    *) say "  agy: add these to your shell's profile by hand:"
       say "    GOOGLE_GEMINI_BASE_URL=$BASE"
       say "    GEMINI_API_KEY=<the contents of $KEYFILE>" ;;
  esac
  gui_env_install
}
# Desktop apps don't read the shell profile. The key stays out of their environment.
gui_env_install() {
  case "$OS" in
    Linux)
      mkdir -p "$(dirname "$ENVD_FILE")"
      printf '%s\nGOOGLE_GEMINI_BASE_URL=%s\n' "$ENVD_MARK" "$BASE" > "$ENVD_FILE"
      say "  agy: $ENVD_FILE (GOOGLE_GEMINI_BASE_URL for desktop apps after you log in again)" ;;
    Darwin)
      mkdir -p "$(dirname "$AGENT_FILE")"
      cat > "$AGENT_FILE" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>$AGENT_LABEL</string>
  <key>ProgramArguments</key>
  <array>
    <string>/bin/launchctl</string>
    <string>setenv</string>
    <string>GOOGLE_GEMINI_BASE_URL</string>
    <string>$BASE</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
</dict>
</plist>
EOF
      if "$LAUNCHCTL" setenv GOOGLE_GEMINI_BASE_URL "$BASE" 2>/dev/null; then
        say "  agy: $AGENT_FILE (GOOGLE_GEMINI_BASE_URL for apps you open from now on)"
      else
        say "  agy: $AGENT_FILE (GOOGLE_GEMINI_BASE_URL for desktop apps after you log in again)"
      fi ;;
  esac
}
gui_env_undo() {
  if [ -f "$ENVD_FILE" ] && grep -qxF "$ENVD_MARK" "$ENVD_FILE"; then
    rm -f "$ENVD_FILE"
    say "  agy: removed $ENVD_FILE"
  fi
  if [ -f "$AGENT_FILE" ]; then
    "$LAUNCHCTL" bootout "gui/$(id -u)/$AGENT_LABEL" 2>/dev/null || true
    if [ "$("$LAUNCHCTL" getenv GOOGLE_GEMINI_BASE_URL 2>/dev/null || true)" = "$BASE" ]; then
      "$LAUNCHCTL" unsetenv GOOGLE_GEMINI_BASE_URL 2>/dev/null || true
    fi
    rm -f "$AGENT_FILE"
    say "  agy: removed $AGENT_FILE"
  fi
}
# agy sends a label such as "Gemini 4 Hydrogen (High)" as its base model ID,
# gemini-4-hydrogen. Prints nothing for a label it can't map.
agy_model_id() {
  case "$1" in
    "Gemini "*" ("*")") printf '%s' "${1% (*}" | tr '[:upper:]' '[:lower:]' | tr ' ' '-' ;;
  esac
}
# Checks AGY_MODEL against the proxy's model list in $MODELS. When it's empty, or the
# proxy doesn't serve it, sets it to the first of AGY_DEFAULTS that the proxy serves.
# A list with no models, as from a proxy with no accounts yet, leaves AGY_MODEL alone.
model_ids() {
  if [ -s "$MODELS" ]; then
    grep -o '"id"[[:space:]]*:[[:space:]]*"[^"]*"' "$MODELS" | sed 's/.*"\([^"]*\)"$/\1/' || true
  fi
}
choose_agy_model() {
  ids=$(model_ids)
  [ -n "$ids" ] || return 0
  if [ -n "$AGY_MODEL" ]; then
    id=$(agy_model_id "$AGY_MODEL")
    [ -n "$id" ] || return 0
    if printf '%s\n' "$ids" | grep -qxF "$id"; then return 0; fi
    AGY_UNSERVED="$AGY_MODEL ($id)"
    AGY_MODEL=""
  fi
  while IFS='|' read -r id label; do
    if printf '%s\n' "$ids" | grep -qxF "$id"; then
      AGY_MODEL="$label"
      return 0
    fi
  done <<EOF
$AGY_DEFAULTS
EOF
}
agy_undo() {
  f="$AGY_DIR/settings.json"
  if [ -f "$f" ] && grep -q '"modelProvider"' "$f"; then
    backup "$f"
    ops="[[\"del\",[\"modelProvider\"],\"gemini\"],[\"delprefix\",[\"customModelsConfig\",\"customModels\"],\"team-\"]"
    [ -n "$AGY_MODEL" ] && ops="$ops,[\"del\",[\"model\"],\"$AGY_MODEL\"]"
    json_edit "$f" "$ops,[\"prune\",[\"customModelsConfig\",\"customModels\"]],[\"prune\",[\"customModelsConfig\"]]]" || return 1
    say "  agy: removed from $f"
  fi
  for p in "$HOME/.zshrc" "$HOME/.bashrc" "$HOME/.bash_profile"; do
    if [ -f "$p" ] && grep -qF "$BEGIN" "$p"; then
      backup "$p"
      strip_block "$p" || return 1
      say "  agy: removed from $p"
    fi
  done
  gui_env_undo
}

# ---- T3 Code ----
# T3 Code's Antigravity picker lists every Gemini model agy offers, and a model the
# proxy doesn't serve fails every request. Sets T3_HIDE to the models from T3 Code's
# saved list and AGY_DEFAULTS that the proxy's model list doesn't have. A list with
# no models hides none.
t3_unserved() {
  ids=$(model_ids)
  [ -n "$ids" ] || return 0
  all=$( { [ -f "$T3_CACHE" ] && grep -o '"slug"[[:space:]]*:[[:space:]]*"gemini-[A-Za-z0-9._-]*"' "$T3_CACHE" | sed 's/.*"\([^"]*\)"$/\1/'
    printf '%s\n' "$AGY_DEFAULTS" | cut -d'|' -f1; } | sort -u)
  for m in $all; do
    printf '%s\n' "$ids" | grep -qxF "$m" || T3_HIDE="${T3_HIDE:+$T3_HIDE }$m"
  done
}
# Prints a space-separated list as a JSON array.
json_list() {
  printf '['; sep=""
  for m in $1; do printf '%s"%s"' "$sep" "$m"; sep=","; done
  printf ']'
}
# Hides T3_HIDE in the picker, and shows again the models the last run hid that the
# proxy serves now. Models hidden in T3 Code's settings stay hidden, unless this
# script hid them too.
t3_hide_ops() {
  printf ',["hide",[%s],%s,%s],["prune",["providerModelPreferences","antigravity"]],["prune",["providerModelPreferences"]]' \
    "$T3_HIDDEN" "$(json_list "$T3_OLD_HIDE")" "$(json_list "$1")"
}
# T3 Code ignores agy's settings and the shell profile. Its Antigravity provider signs in
# with its own method and key, and adds its own environment variables to agy's. T3 Code
# reloads this file while it runs, and moves the key into its secret store.
# T3 Code keeps Antigravity off until "enabled" is true. This leaves "enabled" alone
# unless T3_ON is 1.
t3_install() {
  f="$T3_FILE"
  on=""
  if [ "$T3_ON" = 1 ]; then on=",[\"set\",[$T3_AGY,\"enabled\"],true]"; fi
  backup "$f"
  json_edit "$f" "[[\"set\",[$T3_AGY,\"driver\"],\"antigravity\"]$on,[\"set\",[$T3_AGY,\"config\",\"authMethod\"],\"gemini-api-key\"],[\"set\",[$T3_AGY,\"config\",\"apiKey\"],\"$KEY\"],[\"setentry\",[$T3_AGY,\"environment\"],\"GOOGLE_GEMINI_BASE_URL\",\"$BASE\"]$(t3_hide_ops "$T3_HIDE")]" || return 1
  chmod 600 "$f"
  T3_DONE=1
  say "  T3 Code: $f (Antigravity signs in with the team key)"
  [ "$T3_ON" != 1 ] || say "  T3 Code: turned Antigravity on"
  [ -z "$T3_HIDE" ] || say "  T3 Code: hid the Antigravity models the team proxy doesn't serve: $T3_HIDE"
}
t3_undo() {
  f="$T3_FILE"
  [ -n "$BASE" ] && [ -f "$f" ] || return 0
  grep -q '"gemini-api-key"' "$f" && grep -qF "\"$BASE\"" "$f" || return 0
  off=""
  if [ "$T3_OLD_ON" = 1 ]; then off=",[\"del\",[$T3_AGY,\"enabled\"],true]"; fi
  backup "$f"
  json_edit "$f" "[[\"del\",[$T3_AGY,\"config\",\"authMethod\"],\"gemini-api-key\"],[\"del\",[$T3_AGY,\"config\",\"apiKey\"]],[\"delentry\",[$T3_AGY,\"environment\"],\"GOOGLE_GEMINI_BASE_URL\",\"$BASE\"]$off,[\"prune\",[$T3_AGY,\"config\"]]$(t3_hide_ops "")]" || return 1
  say "  T3 Code: removed from $f"
}

# ---- main ----
[ "$JSON_TOOL" = none ] && die "needs python3 or node to edit JSON settings. Install python3 (for example: sudo apt install python3) and run this again."

if [ "$MODE" = undo ]; then
  KEY=$( [ -f "$KEYFILE" ] && cat "$KEYFILE" || true )
  say "Removing the team proxy setup:"
  claude_undo || say "  Claude Code: could not edit its settings, left as they were"
  rtk_undo || say "  rtk and context-mode: could not edit Claude Code's settings, left as they were"
  codex_undo || say "  Codex: could not edit its config, left as it was"
  agy_undo || say "  agy: could not edit its settings, left as they were"
  t3_undo || say "  T3 Code: could not edit its settings, left as they were"
  rm -f "$KEYFILE" "$STATE"
  rmdir "$DIR" 2>/dev/null || true
  say "Done. Open a new terminal. Backups end in .fairshare-$STAMP"
  exit 0
fi

[ -n "$BASE" ] || die "set FAIRSHARE_URL to the team proxy address"
case "$BASE" in http://*|https://*) ;; *) die "FAIRSHARE_URL must start with https:// or http://" ;; esac
case "$BASE" in *[!A-Za-z0-9:/._-]*) die "FAIRSHARE_URL has unexpected characters" ;; esac
BASE="${BASE%/}"
case "$AGY_MODEL" in *[!A-Za-z0-9\ ._\(\)-]*) die "unexpected characters in the agy model name" ;; esac
case "$AGY_MODELS" in *[!A-Za-z0-9\ ._:-]*) die "unexpected characters in the agy model list" ;; esac

KEY="${FAIRSHARE_KEY:-}"
if [ -z "$KEY" ]; then
  if [ -f "$KEYFILE" ]; then
    KEY=$(cat "$KEYFILE")
  elif [ -r /dev/tty ]; then
    printf 'Team key (input hidden): ' > /dev/tty
    stty -echo < /dev/tty 2>/dev/null || true
    IFS= read -r KEY < /dev/tty || true
    stty echo < /dev/tty 2>/dev/null || true
    printf '\n' > /dev/tty
  fi
fi
[ -n "$KEY" ] || die "no key given; run it with FAIRSHARE_KEY=sk-team-..."
case "$KEY" in *[!A-Za-z0-9._-]*) die "that does not look like a team key" ;; esac

# Any API request checks the key. The model list is the cheapest one, and it
# tells which of agy's Gemini models the proxy has. The X-Pulls-Weight-Report
# probe asks whether the proxy runs Pulls Weight, which answers in the same
# header with its version.
ME="$BASE/v1/models"
MODELS=$(mktemp "${TMPDIR:-/tmp}/fairshare-models.XXXXXX") || die "could not make a temporary file"
HDRS=$(mktemp "${TMPDIR:-/tmp}/fairshare-headers.XXXXXX") || die "could not make a temporary file"
if command -v curl >/dev/null 2>&1; then
  code=$(curl -sS -o "$MODELS" -D "$HDRS" -m 20 -w '%{http_code}' -H "Authorization: Bearer $KEY" -H "X-Pulls-Weight-Report: probe" "$ME" 2>/dev/null || true)
elif command -v wget >/dev/null 2>&1; then
  # GNU wget and BusyBox wget both print "  HTTP/1.1 200 OK" lines with -S. Keep the last.
  # GNU wget tries 20 times by default. BusyBox wget tries once and has no --tries.
  tries=""
  wget --help 2>&1 | grep -q -e '--tries' && tries="--tries=1"
  wget -S -O "$MODELS" -T 20 $tries --header "Authorization: Bearer $KEY" --header "X-Pulls-Weight-Report: probe" "$ME" 2>"$HDRS" || true
  code=$(awk '$1 ~ /^HTTP\// { c = $2 } END { print c }' "$HDRS")
else
  die "needs curl or wget to check the key"
fi
PW_VERSION=$(tr -d '\r' < "$HDRS" | awk 'tolower($1) == "x-pulls-weight-report:" && $2 == "ok" { v = $3 } END { print v }')
case "$code" in
  200) ;;
  401) die "the team proxy did not accept that key" ;;
  *) die "could not reach $BASE (HTTP $code). Check the address, and that this computer can reach the proxy (VPN or tailnet)." ;;
esac
choose_agy_model
# A run without T3_ON keeps the record that an earlier run turned Antigravity on.
T3_NEW_ON=""
if [ "$T3_OLD_ON" = 1 ]; then T3_NEW_ON=1; fi
if [ -d "$(dirname "$T3_FILE")" ]; then
  t3_unserved
  if [ "$T3_ON" = 1 ]; then T3_NEW_ON=1; fi
fi

mkdir -p "$DIR"
chmod 700 "$DIR"
( umask 077; printf '%s' "$KEY" > "$KEYFILE" )
( umask 077; printf 'base=%s\nagy_model=%s\nt3_hidden=%s\nt3_enabled=%s\n' "$BASE" "$AGY_MODEL" "$T3_HIDE" "$T3_NEW_ON" > "$STATE" )

say "Setting up the team proxy at $BASE:"
found=0
installed_any=0
setup_agent() { # label check_fn dir_path cli_install_fn cfg_install_fn fail_msg
  ag_label="$1"; ag_check="$2"; ag_dir="$3"; ag_cli="$4"; ag_cfg="$5"; ag_fail="$6"
  if ! "$ag_check"; then
    if [ "$NO_INSTALL" = 1 ]; then
      if [ -d "$ag_dir" ]; then
        found=1
        "$ag_cfg" || say "  $ag_label: could not edit its $ag_fail"
      else
        say "  $ag_label: not found, skipped"
      fi
      return 0
    fi
    say "  $ag_label: not found, installing..."
    if "$ag_cli" && "$ag_check"; then
      installed_any=1
    else
      say "  $ag_label: install failed, skipped"
      return 0
    fi
  fi
  found=1
  "$ag_cfg" || say "  $ag_label: could not edit its $ag_fail"
}

setup_agent "Claude Code" claude_installed "$CLAUDE_DIR" claude_cli_install claude_install "settings, left as they were"
rtk_install || say "  rtk and context-mode: could not edit Claude Code's settings, left as they were"
setup_agent "Codex" codex_installed "$CODEX_DIR" codex_cli_install codex_install "config, left as it was"
setup_agent "agy" agy_installed "$AGY_DIR" agy_cli_install agy_install "settings, left as they were"
# T3 Code isn't installed here. It's set up only if it has run on this computer.
if [ -d "$(dirname "$T3_FILE")" ]; then
  found=1
  t3_install || say "  T3 Code: could not edit its settings, left as they were"
fi

if [ "$found" != 1 ]; then
  if [ "$NO_INSTALL" = 1 ]; then
    say "  No supported agents found. Install one and run this again."
  else
    say "  No supported agents could be set up. Install one by hand and run this again."
  fi
elif [ "$installed_any" = 1 ]; then
  say "Done. Open a new terminal so the new commands and variables are on your PATH."
else
  say "Done. Open a new terminal so agy picks up the new variables."
fi
if [ "$T3_DONE" = 1 ]; then
  say "In T3 Code, pick ${AGY_MODEL:-a Gemini model the team proxy serves} as the Antigravity model."
  [ "$T3_ON" = 1 ] || say "If Antigravity is off in T3 Code, turn it on in T3 Code's provider settings first."
fi
say "Backups end in .fairshare-$STAMP. To undo: curl -fsSL https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/fairshare/setup.sh | sh -s -- --undo"
