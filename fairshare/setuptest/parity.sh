#!/bin/sh
# Runs setup.sh (node JSON) and setup.ps1 (pwsh) on identical fixture homes and compares.
# FAIRSHARE_URL=https://<proxy> FAIRSHARE_KEY=sk-team-... [PWSH=/path/to/pwsh] sh setuptest/parity.sh
P=$(cd "$(dirname "$0")/.." && pwd)
PW="${PWSH:-pwsh}"
URL="${FAIRSHARE_URL:?set FAIRSHARE_URL to the proxy}"
KEY="${FAIRSHARE_KEY:?set FAIRSHARE_KEY to a working team key}"
AM="Gemini 4 Hydrogen (High)"
AMS="claude-opus-5-5 claude-sonnet-5-5 gpt-6.1-sol"
T=$(mktemp -d)
A="$T/a"; B="$T/b"; O="$T/orig"
for d in "$A" "$B" "$O"; do sh "$P/setuptest/fixture.sh" "$d"; done
printf 'GEMINI_API_KEY=my-own-google-key\n' > "$T/userenv"
mkdir -p "$T/bin"
for cmd in claude codex agy; do
  printf '#!/bin/sh\nexit 0\n' > "$T/bin/$cmd"
  chmod +x "$T/bin/$cmd"
done
SRV_PID=""
trap '[ -n "$SRV_PID" ] && kill "$SRV_PID" 2>/dev/null || true' EXIT
pass=0; fail=0
ok() { pass=$((pass+1)); echo "PASS $*"; }
bad() { fail=$((fail+1)); echo "FAIL $*"; }
same() { if cmp -s "$1" "$2"; then ok "$3"; else bad "$3"; diff "$1" "$2" | head -20; fi; }

runps() { # home args...
  h="$1"; shift
  env -i PATH="$T/bin:$PATH" HOME="$h" USERPROFILE="$h" TERM=dumb FAIRSHARE_USER_ENV_FILE="$T/userenv" \
    FAIRSHARE_URL="$URL" FAIRSHARE_AGY_MODEL="$AM" FAIRSHARE_AGY_MODELS="$AMS" \
    FAIRSHARE_CLAUDE_INSTALL_URL=http://127.0.0.1:9/bad FAIRSHARE_CODEX_INSTALL_URL=http://127.0.0.1:9/bad FAIRSHARE_AGY_INSTALL_URL=http://127.0.0.1:9/bad \
    "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) $*" 2>&1
}
runsh() { # home args...
  h="$1"; shift
  env -i PATH="$T/bin:$PATH" HOME="$h" SHELL=/bin/zsh FAIRSHARE_URL="$URL" FAIRSHARE_AGY_MODEL="$AM" FAIRSHARE_AGY_MODELS="$AMS" \
    FAIRSHARE_CLAUDE_INSTALL_URL=http://127.0.0.1:9/bad FAIRSHARE_CODEX_INSTALL_URL=http://127.0.0.1:9/bad FAIRSHARE_AGY_INSTALL_URL=http://127.0.0.1:9/bad \
    FAIRSHARE_JSON_TOOL=node FAIRSHARE_KEY="$KEY" sh "$P/setup.sh" "$@" 2>&1
}

echo "== install"
runsh "$A" >/dev/null
runps "$B" -Key "$KEY" | tee "$T/ps-install.txt"
same "$A/.claude/settings.json" "$B/.claude/settings.json" "claude settings match the Mac script"
same "$A/.gemini/antigravity-cli/settings.json" "$B/.gemini/antigravity-cli/settings.json" "agy settings match the Mac script"
sed -e '/^\[model_providers.fairshare.auth\]$/,/^args = /d' "$A/.codex/config.toml" | grep -v '^$' > "$T/a-codex"
grep -v '^env_key = ' "$B/.codex/config.toml" | grep -v '^$' > "$T/b-codex"
same "$T/a-codex" "$T/b-codex" "codex config matches apart from how the key is read"
grep -q '^env_key = "FAIRSHARE_KEY"$' "$B/.codex/config.toml" && ok "codex reads FAIRSHARE_KEY" || bad "codex env_key"
grep -qx "FAIRSHARE_KEY=$KEY" "$T/userenv" && grep -qx "GEMINI_API_KEY=$KEY" "$T/userenv" && grep -qx "GOOGLE_GEMINI_BASE_URL=$URL" "$T/userenv" && ok "user variables set" || { bad "user variables"; cat "$T/userenv"; }
grep -q '^prev.GEMINI_API_KEY=my-own-google-key$' "$B/.config/fairshare/setup-state" && ok "previous GEMINI_API_KEY remembered" || bad "prev not remembered"

echo "== second install changes nothing"
mkdir -p "$T/snap"; for f in .claude/settings.json .codex/config.toml .gemini/antigravity-cli/settings.json; do cp "$B/$f" "$T/snap/$(echo $f | tr / _)"; done
cp "$T/userenv" "$T/snap/userenv"; cp "$B/.config/fairshare/setup-state" "$T/snap/state"
runps "$B" >/dev/null   # no -Key: uses the saved FAIRSHARE_KEY
for f in .claude/settings.json .codex/config.toml .gemini/antigravity-cli/settings.json; do same "$T/snap/$(echo $f | tr / _)" "$B/$f" "rerun keeps $f"; done
same "$T/snap/userenv" "$T/userenv" "rerun keeps user variables"
same "$T/snap/state" "$B/.config/fairshare/setup-state" "rerun keeps state, including the previous GEMINI_API_KEY"

echo "== undo"
runsh "$A" --undo >/dev/null
runps "$B" -Undo | tee "$T/ps-undo.txt"
same "$A/.claude/settings.json" "$B/.claude/settings.json" "claude undo matches the Mac script"
same "$A/.gemini/antigravity-cli/settings.json" "$B/.gemini/antigravity-cli/settings.json" "agy undo matches the Mac script"
same "$O/.codex/config.toml" "$B/.codex/config.toml" "codex undo restores the file byte for byte"
node -e 'const fs=require("fs");const a=JSON.parse(fs.readFileSync(process.argv[1]));const b=JSON.parse(fs.readFileSync(process.argv[2]));process.exit(JSON.stringify(a)===JSON.stringify(b)?0:1)' "$O/.claude/settings.json" "$B/.claude/settings.json" && ok "claude undo equals the original" || bad "claude undo content"
[ "$(cat "$T/userenv")" = "GEMINI_API_KEY=my-own-google-key" ] && ok "undo put back GEMINI_API_KEY and removed the rest" || { bad "undo env"; cat "$T/userenv"; }
[ ! -e "$B/.config/fairshare" ] && ok "fairshare folder removed" || { bad "folder left"; ls -la "$B/.config/fairshare"; }
ls "$B/.claude/" | grep -q 'settings.json.fairshare-' && ok "backups made" || bad "no backups"

echo "== CRLF codex config"
C="$T/crlf"; sh "$P/setuptest/fixture.sh" "$C"; printf 'model = "x"\r\nmodel_provider = "openai"\r\n\r\n[profiles.a]\r\nmodel = "y"\r\n' > "$C/.codex/config.toml"; cp "$C/.codex/config.toml" "$T/crlf-orig"
runps "$C" -Key "$KEY" >/dev/null
[ "$(grep -c $'\r$' "$C/.codex/config.toml")" = "$(wc -l < "$C/.codex/config.toml" | tr -d ' ')" ] && ok "CRLF kept on every line" || { bad "mixed line endings"; cat -A "$C/.codex/config.toml" 2>/dev/null || od -c "$C/.codex/config.toml" | head; }
runps "$C" -Undo >/dev/null
same "$T/crlf-orig" "$C/.codex/config.toml" "CRLF codex undo restores byte for byte"

echo "== numbers keep their text, broken JSON is left alone"
N="$T/num"; sh "$P/setuptest/fixture.sh" "$N"
printf '{"big": 29384756102938475610, "tiny": 1e-7, "dec": 1.50}\n' > "$N/.claude/settings.json"
printf '{"theme": "dark",, }\n' > "$N/.gemini/antigravity-cli/settings.json"; cp "$N/.gemini/antigravity-cli/settings.json" "$T/broken-orig"
runps "$N" -Key "$KEY" | tee "$T/ps-num.txt" | grep -E 'agy|Claude'
grep -q '"big": 29384756102938475610' "$N/.claude/settings.json" && grep -q '"tiny": 1e-7' "$N/.claude/settings.json" && grep -q '"dec": 1.50' "$N/.claude/settings.json" && ok "numbers kept as written" || { bad "numbers"; cat "$N/.claude/settings.json"; }
same "$T/broken-orig" "$N/.gemini/antigravity-cli/settings.json" "broken agy settings left untouched"
grep -q 'GEMINI_API_KEY' "$T/userenv" && grep -qx "GEMINI_API_KEY=my-own-google-key" "$T/userenv" && ok "agy variables not set when its settings failed" || { bad "agy env after failure"; cat "$T/userenv"; }
runps "$N" -Undo >/dev/null

echo "== key problems"
W="$T/wrong"; sh "$P/setuptest/fixture.sh" "$W"; mkdir -p "$T/w-orig"; cp -R "$W/." "$T/w-orig/"
runps "$W" -Key sk-team-0000wrong | tee "$T/ps-wrong.txt"
grep -q 'did not accept that key' "$T/ps-wrong.txt" && ok "wrong key refused" || bad "wrong key message"
diff -r "$T/w-orig" "$W" -x .local -x .cache -x .config -x .dotnet >/dev/null && [ ! -e "$W/.config/fairshare" ] && ok "wrong key changed nothing" || bad "wrong key changed files"
env -i PATH="$PATH" HOME="$W" USERPROFILE="$W" TERM=dumb FAIRSHARE_USER_ENV_FILE="$T/userenv-x" FAIRSHARE_URL=http://127.0.0.1:9 \
  "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key $KEY" 2>&1 | tee "$T/ps-unreach.txt"
grep -q 'that this computer can reach the proxy' "$T/ps-unreach.txt" && ok "unreachable proxy explained" || bad "unreachable message"
runps "$W" "-Key 'sk-team-x;calc'" | grep -q 'does not look like a team key' && ok "odd characters in the key refused" || bad "key validation"
env -i PATH="$PATH" HOME="$W" TERM=dumb FAIRSHARE_URL="$URL" "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key $KEY" 2>&1 | grep -q 'On a Mac or Linux, use setup.sh' && ok "refuses to run outside Windows" || bad "non-Windows guard"

echo "== install or skip missing agents"
CLEANPATH=""
oldifs="$IFS"; IFS=:
for dir in $PATH; do
  [ -n "$dir" ] && [ -d "$dir" ] || continue
  if [ -e "$dir/claude" ] || [ -e "$dir/codex" ] || [ -e "$dir/agy" ]; then
    mkdir -p "$T/cleanbin"
    for item in "$dir"/*; do
      [ -e "$item" ] || continue
      base=$(basename "$item")
      case "$base" in claude|codex|agy) continue ;; esac
      [ -e "$T/cleanbin/$base" ] || ln -s "$item" "$T/cleanbin/$base" 2>/dev/null || true
    done
    case ":$CLEANPATH:" in *":$T/cleanbin:"*) ;; *) CLEANPATH="${CLEANPATH:+$CLEANPATH:}$T/cleanbin" ;; esac
  else
    CLEANPATH="${CLEANPATH:+$CLEANPATH:}$dir"
  fi
done
IFS="$oldifs"

node -e '
  const fs = require("fs"), http = require("http");
  const hitsFile = process.argv[1], portFile = process.argv[2];
  const scripts = {
    "/claude.sh": [
      "#!/bin/bash",
      "[ -n \"${BASH_VERSION:-}\" ] || exit 9",
      "mkdir -p \"$HOME/.local/bin\"",
      "printf \"#!/bin/sh\\nexit 0\\n\" > \"$HOME/.local/bin/claude\"",
      "chmod +x \"$HOME/.local/bin/claude\"",
    ].join("\n") + "\n",
    "/codex.sh": [
      "#!/bin/sh",
      "[ \"${CODEX_NON_INTERACTIVE:-}\" = \"1\" ] || exit 8",
      "IFS= read -r _ignored || true",
      "mkdir -p \"$HOME/.local/bin\"",
      "printf \"#!/bin/sh\\nexit 0\\n\" > \"$HOME/.local/bin/codex\"",
      "chmod +x \"$HOME/.local/bin/codex\"",
    ].join("\n") + "\n",
    "/agy.sh": [
      "#!/bin/bash",
      "[ -n \"${BASH_VERSION:-}\" ] || exit 9",
      "mkdir -p \"$HOME/.local/bin\"",
      "printf \"#!/bin/sh\\nexit 0\\n\" > \"$HOME/.local/bin/agy\"",
      "chmod +x \"$HOME/.local/bin/agy\"",
    ].join("\n") + "\n",
    "/fail.sh": "#!/bin/sh\necho mock installer failure >&2\nexit 1\n",
    "/claude.ps1": [
      "$b = Join-Path $env:USERPROFILE \".local\\bin\"",
      "[void][IO.Directory]::CreateDirectory($b)",
      "[IO.File]::WriteAllText((Join-Path $b \"claude.exe\"), \"stub\")",
    ].join("\n") + "\n",
    "/codex.ps1": [
      "Set-StrictMode -Version Latest",
      "if ($env:CODEX_NON_INTERACTIVE -ne \"1\") { exit 8 }",
      "Write-Output \"noisy stdout from codex installer\"",
      "$b = if ($env:LOCALAPPDATA) { Join-Path $env:LOCALAPPDATA \"Programs\\OpenAI\\Codex\\bin\" } else { Join-Path $env:USERPROFILE \".local\\bin\" }",
      "[void][IO.Directory]::CreateDirectory($b)",
      "[IO.File]::WriteAllText((Join-Path $b \"codex.exe\"), \"stub\")",
    ].join("\n") + "\n",
    "/agy.ps1": [
      "$b = if ($env:LOCALAPPDATA) { Join-Path $env:LOCALAPPDATA \"agy\\bin\" } else { Join-Path $env:USERPROFILE \".local\\bin\" }",
      "[void][IO.Directory]::CreateDirectory($b)",
      "[IO.File]::WriteAllText((Join-Path $b \"agy.exe\"), \"stub\")",
    ].join("\n") + "\n",
    "/fail.ps1": "Write-Error \"mock ps error\" -ErrorAction Continue\nexit 1\n",
    "/throw.ps1": "Set-StrictMode -Version Latest\nthrow \"mock ps throw\"\n",
  };
  const s = http.createServer((q, res) => {
    fs.appendFileSync(hitsFile, q.url + "\n");
    if (scripts[q.url]) {
      res.writeHead(200, { "Content-Type": "text/plain; charset=utf-8" });
      res.end(scripts[q.url]);
    } else {
      res.writeHead(404); res.end();
    }
  });
  s.listen(0, "127.0.0.1", () => fs.writeFileSync(portFile, String(s.address().port)));
  process.on("SIGTERM", () => s.close(() => process.exit(0)));
' "$T/hits.log" "$T/srv.port" &
SRV_PID=$!
for _ in $(seq 1 40); do [ -s "$T/srv.port" ] && break; sleep 0.1; done
MURL="http://127.0.0.1:$(cat "$T/srv.port")"

I1="$T/inst-sh"; mkdir -p "$I1/.local/bin" "$I1/.codex"
printf '#!/bin/sh\nexit 0\n' > "$I1/.local/bin/claude"; chmod +x "$I1/.local/bin/claude"
: > "$T/hits.log"
cat "$P/setup.sh" | env -i PATH="$CLEANPATH" HOME="$I1" SHELL=/bin/zsh FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" \
  FAIRSHARE_JSON_TOOL=node FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/claude.sh" \
  FAIRSHARE_CODEX_INSTALL_URL="$MURL/codex.sh" FAIRSHARE_AGY_INSTALL_URL="$MURL/agy.sh" sh > "$T/sh-inst.txt" 2>&1
! grep -qx '/claude.sh' "$T/hits.log" && grep -qx '/codex.sh' "$T/hits.log" && grep -qx '/agy.sh' "$T/hits.log" && ok "setup.sh skipped existing claude and installed missing codex/agy" || { bad "setup.sh hits"; cat "$T/hits.log"; }
[ -x "$I1/.local/bin/codex" ] && [ -x "$I1/.local/bin/agy" ] && [ -f "$I1/.claude/settings.json" ] && [ -f "$I1/.codex/config.toml" ] && [ -f "$I1/.gemini/antigravity-cli/settings.json" ] && ok "setup.sh piped install configured all 3 agents" || { bad "setup.sh piped install configs"; cat "$T/sh-inst.txt"; }
grep -q 'Done. Open a new terminal so the new commands and variables are on your PATH.' "$T/sh-inst.txt" && ok "setup.sh new-terminal message on install" || { bad "setup.sh done msg"; cat "$T/sh-inst.txt"; }

I2="$T/inst-sh-fail"; mkdir -p "$I2"
env -i PATH="$CLEANPATH" HOME="$I2" SHELL=/bin/zsh FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" \
  FAIRSHARE_JSON_TOOL=node FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/fail.sh" \
  FAIRSHARE_CODEX_INSTALL_URL="$MURL/codex.sh" FAIRSHARE_AGY_INSTALL_URL="$MURL/fail.sh" sh "$P/setup.sh" > "$T/sh-fail.txt" 2>&1
rc=$?
[ "$rc" = 0 ] && grep -q 'Claude Code: install failed, skipped' "$T/sh-fail.txt" && grep -q 'agy: install failed, skipped' "$T/sh-fail.txt" && [ ! -e "$I2/.claude/settings.json" ] && [ -f "$I2/.codex/config.toml" ] && ok "setup.sh continued when some installers failed" || { bad "setup.sh partial failure rc=$rc"; cat "$T/sh-fail.txt"; }

I3="$T/inst-sh-no"; mkdir -p "$I3/.claude"
: > "$T/hits.log"
env -i PATH="$CLEANPATH" HOME="$I3" SHELL=/bin/zsh FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" \
  FAIRSHARE_JSON_TOOL=node FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/claude.sh" \
  FAIRSHARE_CODEX_INSTALL_URL="$MURL/codex.sh" FAIRSHARE_AGY_INSTALL_URL="$MURL/agy.sh" sh "$P/setup.sh" --no-install > "$T/sh-no.txt" 2>&1
[ ! -s "$T/hits.log" ] && [ -f "$I3/.claude/settings.json" ] && grep -q 'Codex: not found, skipped' "$T/sh-no.txt" && grep -q 'agy: not found, skipped' "$T/sh-no.txt" && ok "setup.sh --no-install hit zero installers and configured existing config dir" || { bad "setup.sh --no-install"; cat "$T/hits.log"; cat "$T/sh-no.txt"; }

I4="$T/inst-ps"; mkdir -p "$I4/.local/bin" "$I4/.codex"
printf 'stub' > "$I4/.local/bin/claude.exe"
: > "$T/hits.log"
env -i PATH="$CLEANPATH" HOME="$I4" USERPROFILE="$I4" LOCALAPPDATA="$I4/AppData/Local" TERM=dumb \
  FAIRSHARE_USER_ENV_FILE="$T/userenv-inst" FAIRSHARE_URL="$URL" FAIRSHARE_AGY_MODEL="$AM" FAIRSHARE_AGY_MODELS="$AMS" \
  FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/claude.ps1" FAIRSHARE_CODEX_INSTALL_URL="$MURL/codex.ps1" FAIRSHARE_AGY_INSTALL_URL="$MURL/agy.ps1" \
  "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key '$KEY'" > "$T/ps-inst.txt" 2>&1
! grep -qx '/claude.ps1' "$T/hits.log" && grep -qx '/codex.ps1' "$T/hits.log" && grep -qx '/agy.ps1' "$T/hits.log" && ok "setup.ps1 skipped existing claude and installed missing codex/agy" || { bad "setup.ps1 hits"; cat "$T/hits.log"; cat "$T/ps-inst.txt"; }
[ -f "$I4/.claude/settings.json" ] && [ -f "$I4/.codex/config.toml" ] && [ -f "$I4/.gemini/antigravity-cli/settings.json" ] && ok "setup.ps1 configured all 3 agents after installs" || { bad "setup.ps1 install configs"; cat "$T/ps-inst.txt"; }
grep -q 'so they get the new tools and variables' "$T/ps-inst.txt" && ! grep -q 'This window is ready' "$T/ps-inst.txt" && ok "setup.ps1 child output did not break setup and reports new-terminal message" || { bad "setup.ps1 output check"; cat "$T/ps-inst.txt"; }

I5="$T/inst-ps-fail"; mkdir -p "$I5"
env -i PATH="$CLEANPATH" HOME="$I5" USERPROFILE="$I5" LOCALAPPDATA="$I5/AppData/Local" TERM=dumb \
  FAIRSHARE_USER_ENV_FILE="$T/userenv-fail" FAIRSHARE_URL="$URL" \
  FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/fail.ps1" FAIRSHARE_CODEX_INSTALL_URL="$MURL/throw.ps1" FAIRSHARE_AGY_INSTALL_URL="$MURL/agy.ps1" \
  "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key '$KEY'" > "$T/ps-fail.txt" 2>&1
grep -q 'Claude Code: install failed, skipped' "$T/ps-fail.txt" && grep -q 'Codex: install failed, skipped' "$T/ps-fail.txt" && [ ! -e "$I5/.claude/settings.json" ] && [ ! -e "$I5/.codex/config.toml" ] && [ -f "$I5/.gemini/antigravity-cli/settings.json" ] && ok "setup.ps1 isolated exit 1 and throw failures while configuring agy" || { bad "setup.ps1 partial failure"; cat "$T/ps-fail.txt"; }

I6="$T/inst-ps-no"; mkdir -p "$I6/.claude"
: > "$T/hits.log"
env -i PATH="$CLEANPATH" HOME="$I6" USERPROFILE="$I6" LOCALAPPDATA="$I6/AppData/Local" TERM=dumb \
  FAIRSHARE_USER_ENV_FILE="$T/userenv-no" FAIRSHARE_URL="$URL" \
  FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/claude.ps1" FAIRSHARE_CODEX_INSTALL_URL="$MURL/codex.ps1" FAIRSHARE_AGY_INSTALL_URL="$MURL/agy.ps1" \
  "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key '$KEY' -NoInstall" > "$T/ps-no.txt" 2>&1
[ ! -s "$T/hits.log" ] && [ -f "$I6/.claude/settings.json" ] && grep -q 'Codex: not found, skipped' "$T/ps-no.txt" && grep -q 'agy: not found, skipped' "$T/ps-no.txt" && ok "setup.ps1 -NoInstall hit zero installers and configured existing config dir" || { bad "setup.ps1 -NoInstall"; cat "$T/hits.log"; cat "$T/ps-no.txt"; }

echo "RESULT pass=$pass fail=$fail"
if [ "$fail" = 0 ]; then rm -rf "$T"; else echo "files kept in $T"; exit 1; fi
