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
  env -i PATH="$T/bin:$PATH" HOME="$h" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$URL" FAIRSHARE_AGY_MODEL="$AM" FAIRSHARE_AGY_MODELS="$AMS" \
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
T3F=.t3/userdata/settings.json
same "$A/$T3F" "$B/$T3F" "T3 Code settings match the Mac script"
node -e '
  const [f, url, key] = process.argv.slice(1);
  const o = JSON.parse(require("fs").readFileSync(f)), a = o.providerInstances.antigravity;
  const env = a.environment.filter(e => e && e.name === "GOOGLE_GEMINI_BASE_URL");
  const ok = a.config.authMethod === "gemini-api-key" && a.config.apiKey === key && a.config.binaryPath === "/opt/agy" &&
    a.enabled === true && env.length === 1 && env[0].value === url && env[0].sensitive === false &&
    a.environment[0].name === "HTTPS_PROXY" && a.environment[1] === "odd" &&
    o.providerInstances.codex.environment[0].value === "keep" && o.theme === "dark";
  process.exit(ok ? 0 : 1)' "$A/$T3F" "$URL" "$KEY" && ok "T3 Code Antigravity signs in with the key and gets the base URL" || { bad "T3 Code settings"; cat "$A/$T3F"; }
grep -q 'In T3 Code, pick Gemini 4 Hydrogen (High) as the Antigravity model.' "$T/ps-install.txt" && ok "setup.ps1 names the T3 Code model" || bad "setup.ps1 T3 Code hint"
grep -qx "GOOGLE_GEMINI_BASE_URL=$URL" "$A/.config/environment.d/fairshare.conf" && ok "Linux desktop apps get GOOGLE_GEMINI_BASE_URL" || { bad "environment.d"; cat "$A/.config/environment.d/fairshare.conf"; }
! grep -q 'GEMINI_API_KEY' "$A/.config/environment.d/fairshare.conf" && ok "the key stays out of environment.d" || bad "key in environment.d"

echo "== second install changes nothing"
mkdir -p "$T/snap"; for f in .claude/settings.json .codex/config.toml .gemini/antigravity-cli/settings.json $T3F; do cp "$B/$f" "$T/snap/$(echo $f | tr / _)"; done
cp "$T/userenv" "$T/snap/userenv"; cp "$B/.config/fairshare/setup-state" "$T/snap/state"
runps "$B" >/dev/null   # no -Key: uses the saved FAIRSHARE_KEY
for f in .claude/settings.json .codex/config.toml .gemini/antigravity-cli/settings.json $T3F; do same "$T/snap/$(echo $f | tr / _)" "$B/$f" "rerun keeps $f"; done
cp "$A/$T3F" "$T/a-t3"; runsh "$A" >/dev/null
same "$T/a-t3" "$A/$T3F" "setup.sh rerun keeps $T3F"
same "$T/snap/userenv" "$T/userenv" "rerun keeps user variables"
same "$T/snap/state" "$B/.config/fairshare/setup-state" "rerun keeps state, including the previous GEMINI_API_KEY"

echo "== undo"
runsh "$A" --undo >/dev/null
runps "$B" -Undo | tee "$T/ps-undo.txt"
same "$A/.claude/settings.json" "$B/.claude/settings.json" "claude undo matches the Mac script"
same "$A/.gemini/antigravity-cli/settings.json" "$B/.gemini/antigravity-cli/settings.json" "agy undo matches the Mac script"
same "$O/.codex/config.toml" "$B/.codex/config.toml" "codex undo restores the file byte for byte"
same "$A/$T3F" "$B/$T3F" "T3 Code undo matches the Mac script"
node -e '
  const fs = require("fs"), a = JSON.parse(fs.readFileSync(process.argv[1])), b = JSON.parse(fs.readFileSync(process.argv[2]));
  delete a.providerInstances.antigravity.config.apiKey;
  process.exit(JSON.stringify(a) === JSON.stringify(b) ? 0 : 1)' "$O/$T3F" "$B/$T3F" && ok "T3 Code undo equals the original, without the key" || { bad "T3 Code undo content"; cat "$B/$T3F"; }
[ ! -e "$A/.config/environment.d/fairshare.conf" ] && ok "undo removes the environment.d file" || bad "environment.d left after undo"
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

echo "== tables that Codex added inside the fairshare block"
# Codex writes new tables before the closing comment, which puts them inside the block.
cat > "$T/foreign" <<'EOF'

# my own server
[mcp_servers.my_own_server]
command = "my-server"
args = ["--fast"]

[mcp_servers.pubmed]
url = "https://example.com/mcp"
EOF
add_foreign() { # config.toml
  awk -v add="$T/foreign" '$0 == "# <<< fairshare <<<" { while ((getline l < add) > 0) print l } { print }' "$1" > "$T/foreign-new" && cat "$T/foreign-new" > "$1"
}
foreign_case() { # name, runner, undo option, key arguments
  who="$1"; run="$2"; undo="$3"; shift 3
  F="$T/foreign-$run"; sh "$P/setuptest/fixture.sh" "$F"; c="$F/.codex/config.toml"
  cat "$c" "$T/foreign" > "$T/foreign-want"
  "$run" "$F" "$@" >/dev/null; add_foreign "$c"; cp "$c" "$T/foreign-inside"
  "$run" "$F" "$undo" >/dev/null
  same "$T/foreign-want" "$c" "$who undo keeps tables inside the block"
  cat "$T/foreign-inside" > "$c"
  "$run" "$F" "$@" >/dev/null; cp "$c" "$T/foreign-rerun"
  [ "$(grep -c '^\[model_providers\.fairshare\]$' "$c")" = 1 ] && [ "$(grep -c '^# >>> fairshare >>>$' "$c")" = 1 ] &&
    [ "$(tail -n 1 "$c")" = "# <<< fairshare <<<" ] && ok "$who rerun writes one fairshare block" || { bad "$who rerun block"; cat "$c"; }
  "$run" "$F" "$@" >/dev/null
  same "$T/foreign-rerun" "$c" "$who second rerun changes nothing"
  "$run" "$F" "$undo" >/dev/null
  same "$T/foreign-want" "$c" "$who rerun keeps tables inside the block"
}
foreign_case setup.sh runsh --undo
foreign_case setup.ps1 runps -Undo -Key "$KEY"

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
  // Model lists for the agy default model checks, as the core lists them.
  const lists = {
    "/models-a/v1/models": ["gpt-6.1-sol", "gemini-3.8-flash", "gemini-4-carbon-high", "gemini-4-carbon"],
    "/models-none/v1/models": ["claude-opus-5-5", "gemini-4-carbon-high", "models/gemini-4-neon"],
    "/models-b/v1/models": ["gemini-4-neon", "gemini-4-hydrogen-high", "gemini-4-hydrogen"],
  };
  const s = http.createServer((q, res) => {
    fs.appendFileSync(hitsFile, q.url + "\n");
    // A proxy that runs Pulls Weight answers the probe on the key check.
    if (q.url === "/pw/v1/models") {
      const h = { "Content-Type": "application/json" };
      if (q.headers["x-pulls-weight-report"] === "probe") h["X-Pulls-Weight-Report"] = "ok 0.0.0-dev";
      res.writeHead(200, h);
      res.end(JSON.stringify({ object: "list", data: [] }));
    } else if (q.url === "/pwscripts/local-report.sh") {
      res.writeHead(200, { "Content-Type": "text/plain; charset=utf-8" });
      res.end("#!/bin/sh\nexit 0\n");
    } else if (lists[q.url]) {
      res.writeHead(200, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ object: "list", data: lists[q.url].map(id => ({ id, object: "model", owned_by: "x" })) }));
    } else if (scripts[q.url]) {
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
cat "$P/setup.sh" | env -i PATH="$CLEANPATH" HOME="$I1" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" \
  FAIRSHARE_JSON_TOOL=node FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/claude.sh" \
  FAIRSHARE_CODEX_INSTALL_URL="$MURL/codex.sh" FAIRSHARE_AGY_INSTALL_URL="$MURL/agy.sh" sh > "$T/sh-inst.txt" 2>&1
! grep -qx '/claude.sh' "$T/hits.log" && grep -qx '/codex.sh' "$T/hits.log" && grep -qx '/agy.sh' "$T/hits.log" && ok "setup.sh skipped existing claude and installed missing codex/agy" || { bad "setup.sh hits"; cat "$T/hits.log"; }
[ -x "$I1/.local/bin/codex" ] && [ -x "$I1/.local/bin/agy" ] && [ -f "$I1/.claude/settings.json" ] && [ -f "$I1/.codex/config.toml" ] && [ -f "$I1/.gemini/antigravity-cli/settings.json" ] && ok "setup.sh piped install configured all 3 agents" || { bad "setup.sh piped install configs"; cat "$T/sh-inst.txt"; }
grep -q 'Done. Open a new terminal so the new commands and variables are on your PATH.' "$T/sh-inst.txt" && ok "setup.sh new-terminal message on install" || { bad "setup.sh done msg"; cat "$T/sh-inst.txt"; }

I2="$T/inst-sh-fail"; mkdir -p "$I2"
env -i PATH="$CLEANPATH" HOME="$I2" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" \
  FAIRSHARE_JSON_TOOL=node FAIRSHARE_CLAUDE_INSTALL_URL="$MURL/fail.sh" \
  FAIRSHARE_CODEX_INSTALL_URL="$MURL/codex.sh" FAIRSHARE_AGY_INSTALL_URL="$MURL/fail.sh" sh "$P/setup.sh" > "$T/sh-fail.txt" 2>&1
rc=$?
[ "$rc" = 0 ] && grep -q 'Claude Code: install failed, skipped' "$T/sh-fail.txt" && grep -q 'agy: install failed, skipped' "$T/sh-fail.txt" && [ ! -e "$I2/.claude/settings.json" ] && [ -f "$I2/.codex/config.toml" ] && ok "setup.sh continued when some installers failed" || { bad "setup.sh partial failure rc=$rc"; cat "$T/sh-fail.txt"; }

I3="$T/inst-sh-no"; mkdir -p "$I3/.claude"
: > "$T/hits.log"
env -i PATH="$CLEANPATH" HOME="$I3" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" \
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

echo "== agy default model from the proxy's model list"
AGYF=.gemini/antigravity-cli/settings.json
defsh() { # home list [configured agy model]
  env -i PATH="$T/bin:$PATH" HOME="$1" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$MURL/$2" FAIRSHARE_KEY="$KEY" \
    FAIRSHARE_AGY_MODEL="${3:-}" FAIRSHARE_JSON_TOOL=node sh "$P/setup.sh" 2>&1
}
defps() { # home list [configured agy model]
  env -i PATH="$T/bin:$PATH" HOME="$1" USERPROFILE="$1" TERM=dumb FAIRSHARE_USER_ENV_FILE="$1.userenv" FAIRSHARE_URL="$MURL/$2" \
    FAIRSHARE_AGY_MODEL="${3:-}" \
    "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key '$KEY'" 2>&1
}
for d in d1 d2 d3 d4; do sh "$P/setuptest/fixture.sh" "$T/$d"; done
defsh "$T/d1" models-a > "$T/d1.txt"
defps "$T/d2" models-a > "$T/d2.txt"
grep -q '"model": "Gemini 4 Carbon (High)"' "$T/d1/$AGYF" && ok "setup.sh picks the first agy model the proxy has" || { bad "setup.sh default model"; cat "$T/d1.txt"; cat "$T/d1/$AGYF"; }
same "$T/d1/$AGYF" "$T/d2/$AGYF" "setup.ps1 picks the same agy model"
grep -qx 'agy_model=Gemini 4 Carbon (High)' "$T/d1/.config/fairshare/setup-state" && grep -qx 'agy_model=Gemini 4 Carbon (High)' "$T/d2/.config/fairshare/setup-state" && ok "the picked model is saved for undo" || bad "picked model not in state"
defsh "$T/d3" models-none > "$T/d3.txt"
defps "$T/d4" models-none > "$T/d4.txt"
grep -q '"model": "Gemini 3 Pro"' "$T/d3/$AGYF" && grep -q 'none of the Gemini models agy knows' "$T/d3.txt" && grep -q 'none of the Gemini models agy knows' "$T/d4.txt" && ok "no matching model keeps agy's own and says so" || { bad "no matching model"; cat "$T/d3.txt" "$T/d4.txt"; }
same "$T/d3/$AGYF" "$T/d4/$AGYF" "both scripts agree when no model matches"
env -i PATH="$T/bin:$PATH" HOME="$T/d1" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_JSON_TOOL=node sh "$P/setup.sh" --undo >/dev/null 2>&1
! grep -q '"model"' "$T/d1/$AGYF" && ok "undo removes the picked model" || { bad "picked model left after undo"; cat "$T/d1/$AGYF"; }

echo "== a configured agy model is checked against the proxy's model list"
for d in d5 d6 d7 d8 d9 d10; do sh "$P/setuptest/fixture.sh" "$T/$d"; done
defsh "$T/d5" models-a "Gemini 4 Hydrogen (High)" > "$T/d5.txt"
defps "$T/d6" models-a "Gemini 4 Hydrogen (High)" > "$T/d6.txt"
grep -q '"model": "Gemini 4 Carbon (High)"' "$T/d5/$AGYF" && ok "a configured model the proxy doesn't serve falls back to one it does" || { bad "unserved fallback"; cat "$T/d5.txt" "$T/d5/$AGYF"; }
same "$T/d5/$AGYF" "$T/d6/$AGYF" "setup.ps1 falls back to the same model"
msg="agy: the team proxy doesn't serve the configured model Gemini 4 Hydrogen (High) (gemini-4-hydrogen)"
grep -qF "$msg" "$T/d5.txt" && grep -qF "$msg" "$T/d6.txt" && ok "both scripts say the configured model isn't served" || { bad "unserved message"; cat "$T/d5.txt" "$T/d6.txt"; }
grep -qx 'agy_model=Gemini 4 Carbon (High)' "$T/d5/.config/fairshare/setup-state" && ok "the fallback model is saved for undo" || bad "fallback not in state"
defsh "$T/d7" models-a "Gemini 3.8 Flash (Low)" > "$T/d7.txt"
defps "$T/d8" models-a "Gemini 3.8 Flash (Low)" > "$T/d8.txt"
grep -q '"model": "Gemini 3.8 Flash (Low)"' "$T/d7/$AGYF" && ! grep -q "agy: the team proxy doesn't serve" "$T/d7.txt" && ok "a configured model the proxy serves is kept" || { bad "served model replaced"; cat "$T/d7.txt" "$T/d7/$AGYF"; }
same "$T/d7/$AGYF" "$T/d8/$AGYF" "setup.ps1 keeps the same served model"
defsh "$T/d9" models-a "Orchestrator" > "$T/d9.txt"
defps "$T/d10" models-a "Orchestrator" > "$T/d10.txt"
grep -q '"model": "Orchestrator"' "$T/d9/$AGYF" && ! grep -q "agy: the team proxy doesn't serve" "$T/d9.txt" && ok "a label with no model ID is kept as configured" || { bad "unmapped label"; cat "$T/d9.txt" "$T/d9/$AGYF"; }
same "$T/d9/$AGYF" "$T/d10/$AGYF" "setup.ps1 keeps the same unmapped label"

echo "== Mac: a launchd agent gives desktop apps the base URL"
M="$T/mac"; sh "$P/setuptest/fixture.sh" "$M"
cat > "$T/fake-launchctl" <<'EOF'
#!/bin/sh
echo "$*" >> "$LC_LOG"
case "$1" in
  getenv) [ -f "$LC_VAL" ] && cat "$LC_VAL" ;;
  setenv) printf '%s\n' "$3" > "$LC_VAL" ;;
  unsetenv) rm -f "$LC_VAL" ;;
esac
exit 0
EOF
chmod +x "$T/fake-launchctl"
macsh() {
  env -i PATH="$T/bin:$PATH" HOME="$M" SHELL=/bin/zsh FAIRSHARE_OS=Darwin FAIRSHARE_LAUNCHCTL="$T/fake-launchctl" \
    LC_LOG="$T/lc.log" LC_VAL="$T/lc.val" FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" FAIRSHARE_AGY_MODEL="$AM" \
    FAIRSHARE_JSON_TOOL=node sh "$P/setup.sh" "$@" 2>&1
}
macsh > "$T/mac.txt"
PL="$M/Library/LaunchAgents/fairshare.env.plist"
grep -q "<string>$URL</string>" "$PL" && grep -q '<string>GOOGLE_GEMINI_BASE_URL</string>' "$PL" && ok "launchd agent written" || { bad "launchd agent"; cat "$T/mac.txt"; }
[ "$(cat "$T/lc.val" 2>/dev/null)" = "$URL" ] && ok "launchctl setenv ran for this session" || { bad "launchctl setenv"; cat "$T/lc.log"; }
[ ! -e "$M/.config/environment.d/fairshare.conf" ] && ok "no environment.d file on a Mac" || bad "environment.d on a Mac"
grep -q 'In T3 Code, pick Gemini 4 Hydrogen (High) as the Antigravity model.' "$T/mac.txt" && ok "T3 Code next step names the model" || { bad "T3 Code hint"; cat "$T/mac.txt"; }
macsh --undo > "$T/mac-undo.txt"
[ ! -e "$PL" ] && [ ! -e "$T/lc.val" ] && grep -q '^unsetenv GOOGLE_GEMINI_BASE_URL$' "$T/lc.log" && ok "undo removes the agent and the variable" || { bad "launchd undo"; cat "$T/lc.log" "$T/mac-undo.txt"; }

echo "== T3 Code is set up only where it has run, and stays off unless asked"
for d in t1 t2 t3 t4; do mkdir -p "$T/$d"; done
mkdir -p "$T/t3/.t3/userdata" "$T/t4/.t3/userdata"
t3sh() { env -i PATH="$T/bin:$PATH" HOME="$1" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" FAIRSHARE_JSON_TOOL=node sh "$P/setup.sh" "${2:-}" 2>&1; }
t3ps() { env -i PATH="$T/bin:$PATH" HOME="$1" USERPROFILE="$1" TERM=dumb FAIRSHARE_USER_ENV_FILE="$1.userenv" FAIRSHARE_URL="$URL" \
  "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key '$KEY'" 2>&1; }
t3sh "$T/t1" > "$T/t1.txt"; t3ps "$T/t2" > "$T/t2.txt"
[ ! -e "$T/t1/.t3" ] && [ ! -e "$T/t2/.t3" ] && ! grep -q 'T3 Code' "$T/t1.txt" "$T/t2.txt" && ok "no T3 Code folder: nothing written or said" || { bad "T3 Code without its folder"; cat "$T/t1.txt" "$T/t2.txt"; }
t3sh "$T/t3" > "$T/t3.txt"; t3ps "$T/t4" > "$T/t4.txt"
same "$T/t3/$T3F" "$T/t4/$T3F" "both scripts create the same T3 Code settings"
node -e '
  const a = JSON.parse(require("fs").readFileSync(process.argv[1])).providerInstances.antigravity;
  process.exit(a.driver === "antigravity" && !("enabled" in a) && a.config.authMethod === "gemini-api-key" && a.environment.length === 1 ? 0 : 1)' "$T/t3/$T3F" \
  && ok "a new Antigravity entry signs in with the key and stays off" || { bad "new T3 Code entry"; cat "$T/t3/$T3F"; }
[ "$(ls -l "$T/t3/$T3F" | cut -c1-10)" = "-rw-------" ] && ok "setup.sh makes T3 Code settings mode 600" || { bad "T3 Code settings mode"; ls -l "$T/t3/$T3F"; }
t3sh "$T/t3" --undo >/dev/null
[ "$(tr -d ' \n' < "$T/t3/$T3F")" = '{"providerInstances":{"antigravity":{"driver":"antigravity"}}}' ] && ok "undo leaves only the driver" || { bad "T3 Code undo of a new entry"; cat "$T/t3/$T3F"; }
HINT="If Antigravity is off in T3 Code, turn it on in T3 Code's provider settings first."
grep -qxF "$HINT" "$T/t3.txt" && grep -qxF "$HINT" "$T/t4.txt" && ok "without the switch, both scripts say how to turn Antigravity on" || { bad "turn-on hint"; cat "$T/t3.txt" "$T/t4.txt"; }

echo "== T3 Code turns Antigravity on when asked, and undo turns it off"
# $2: FAIRSHARE_ENABLE_T3_ANTIGRAVITY, empty for none. $3: an option.
onsh() { env -i PATH="$T/bin:$PATH" HOME="$1" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$URL" FAIRSHARE_KEY="$KEY" FAIRSHARE_JSON_TOOL=node \
  ${2:+FAIRSHARE_ENABLE_T3_ANTIGRAVITY=$2} sh "$P/setup.sh" ${3:+"$3"} 2>&1; }
onps() { env -i PATH="$T/bin:$PATH" HOME="$1" USERPROFILE="$1" TERM=dumb FAIRSHARE_USER_ENV_FILE="$1.userenv" FAIRSHARE_URL="$URL" \
  ${2:+FAIRSHARE_ENABLE_T3_ANTIGRAVITY=$2} "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key '$KEY' $3" 2>&1; }
t3on() { node -e 'const a = JSON.parse(require("fs").readFileSync(process.argv[1])).providerInstances.antigravity; console.log(String(a.enabled) + " " + Object.keys(a).join(","))' "$1/$T3F"; }
t3state() { sed -n 's/^t3_enabled=//p' "$1/.config/fairshare/setup-state"; }
for d in e1 e2 e3 e4; do mkdir -p "$T/$d/.t3/userdata"; done
onsh "$T/e1" 1 > "$T/e1.txt"; onps "$T/e2" 1 > "$T/e2.txt"
same "$T/e1/$T3F" "$T/e2/$T3F" "both scripts turn Antigravity on the same way"
[ "$(t3on "$T/e1")" = 'true driver,enabled,config,environment' ] && ok "FAIRSHARE_ENABLE_T3_ANTIGRAVITY=1 sets enabled, next to the driver" || { bad "enabled"; t3on "$T/e1"; cat "$T/e1.txt"; }
grep -qx '  T3 Code: turned Antigravity on' "$T/e1.txt" && grep -qx '  T3 Code: turned Antigravity on' "$T/e2.txt" && ! grep -q 'If Antigravity is off' "$T/e1.txt" "$T/e2.txt" \
  && ok "both scripts say they turned it on, with no hint to do it by hand" || { bad "turned-on message"; cat "$T/e1.txt" "$T/e2.txt"; }
[ "$(t3state "$T/e1")" = 1 ] && [ "$(t3state "$T/e2")" = 1 ] && ok "both scripts remember that they turned it on" || { bad "t3_enabled state"; cat "$T/e1/.config/fairshare/setup-state" "$T/e2/.config/fairshare/setup-state"; }
onsh "$T/e1" "" > /dev/null; onps "$T/e2" "" > /dev/null
same "$T/e1/$T3F" "$T/e2/$T3F" "both scripts agree on a rerun without the switch"
[ "$(t3on "$T/e1")" = 'true driver,enabled,config,environment' ] && [ "$(t3state "$T/e1")" = 1 ] && [ "$(t3state "$T/e2")" = 1 ] \
  && ok "a rerun without the switch leaves it on and keeps the record" || { bad "rerun without the switch"; t3on "$T/e1"; t3state "$T/e1"; t3state "$T/e2"; }
onsh "$T/e1" "" --undo > /dev/null; onps "$T/e2" "" -Undo > /dev/null
same "$T/e1/$T3F" "$T/e2/$T3F" "both scripts turn it off the same way"
[ "$(tr -d ' \n' < "$T/e1/$T3F")" = '{"providerInstances":{"antigravity":{"driver":"antigravity"}}}' ] && ok "undo turns Antigravity off again" || { bad "undo of enabled"; cat "$T/e1/$T3F"; }
onsh "$T/e3" "" --enable-t3-antigravity > /dev/null; onps "$T/e4" "" -EnableT3Antigravity > /dev/null
same "$T/e3/$T3F" "$T/e4/$T3F" "the option and the parameter do the same"
[ "$(t3on "$T/e3" | cut -d' ' -f1)" = true ] && ok "--enable-t3-antigravity and -EnableT3Antigravity turn it on" || { bad "option"; t3on "$T/e3"; }
for d in e5 e6; do mkdir -p "$T/$d/.t3/userdata"; printf '{"providerInstances":{"antigravity":{"driver":"antigravity","enabled":false}}}\n' > "$T/$d/$T3F"; done
onsh "$T/e5" "" > /dev/null; onps "$T/e6" "" > /dev/null
onsh "$T/e5" "" --undo > /dev/null; onps "$T/e6" "" -Undo > /dev/null
[ "$(t3on "$T/e5" | cut -d' ' -f1)" = false ] && [ "$(t3on "$T/e6" | cut -d' ' -f1)" = false ] && ok "without the switch, enabled is left alone, through undo too" || { bad "enabled without the switch"; t3on "$T/e5"; t3on "$T/e6"; }

echo "== T3 Code hides the Antigravity models the proxy doesn't serve"
hidesh() { env -i PATH="$T/bin:$PATH" HOME="$1" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$MURL/$2" FAIRSHARE_KEY="$KEY" FAIRSHARE_JSON_TOOL=node sh "$P/setup.sh" ${3:+"$3"} 2>&1; }
hideps() { env -i PATH="$T/bin:$PATH" HOME="$1" USERPROFILE="$1" TERM=dumb FAIRSHARE_USER_ENV_FILE="$1.userenv" FAIRSHARE_URL="$MURL/$2" \
  "$PW" -NoProfile -NonInteractive -Command "& ([scriptblock]::Create([IO.File]::ReadAllText('$P/setup.ps1'))) -Key '$KEY' $3" 2>&1; }
hidden() { node -e 'const p = JSON.parse(require("fs").readFileSync(process.argv[1])).providerModelPreferences; console.log(JSON.stringify(p && p.antigravity))' "$1/$T3F"; }
for d in h1 h2; do
  sh "$P/setuptest/fixture.sh" "$T/$d"; mkdir -p "$T/$d/.t3/caches"
  printf '{"models":[{"slug":"gemini-4-neon"},{"slug":"gemini-4-carbon"},{"slug":"gemini-4-hydrogen"},{"slug":"gemini-3.1-pro"},{"slug":"team-x","isCustom":true}]}\n' > "$T/$d/.t3/caches/antigravity.json"
  node -e 'const fs = require("fs"), f = process.argv[1], o = JSON.parse(fs.readFileSync(f));
    o.providerModelPreferences = { antigravity: { hiddenModels: ["gemini-3.1-pro", "my-model"], modelOrder: ["gemini-4-carbon"] } };
    fs.writeFileSync(f, JSON.stringify(o, null, 2) + "\n")' "$T/$d/$T3F"
done
hidesh "$T/h1" models-a > "$T/h1.txt"; hideps "$T/h2" models-a > "$T/h2.txt"
same "$T/h1/$T3F" "$T/h2/$T3F" "both scripts hide the same T3 Code models"
[ "$(hidden "$T/h1")" = '{"hiddenModels":["gemini-3.1-pro","my-model","gemini-4-hydrogen","gemini-4-neon"],"modelOrder":["gemini-4-carbon"]}' ] \
  && ok "unserved models from T3 Code's list and agy's defaults are hidden, yours kept" || { bad "T3 Code hidden models"; hidden "$T/h1"; cat "$T/h1.txt"; }
grep -qx 't3_hidden=gemini-3.1-pro gemini-4-hydrogen gemini-4-neon' "$T/h1/.config/fairshare/setup-state" && grep -qx 't3_hidden=gemini-3.1-pro gemini-4-hydrogen gemini-4-neon' "$T/h2/.config/fairshare/setup-state" \
  && ok "the hidden models are saved for the next run" || { bad "t3_hidden state"; cat "$T/h1/.config/fairshare/setup-state" "$T/h2/.config/fairshare/setup-state"; }
grep -q "T3 Code: hid the Antigravity models the team proxy doesn't serve: gemini-3.1-pro gemini-4-hydrogen gemini-4-neon" "$T/h1.txt" && grep -q "T3 Code: hid the Antigravity models the team proxy doesn't serve: gemini-3.1-pro gemini-4-hydrogen gemini-4-neon" "$T/h2.txt" \
  && ok "both scripts list the hidden models" || { bad "hidden models message"; cat "$T/h1.txt" "$T/h2.txt"; }
hidesh "$T/h1" models-b > "$T/h1b.txt"; hideps "$T/h2" models-b > "$T/h2b.txt"
same "$T/h1/$T3F" "$T/h2/$T3F" "both scripts agree after the pool changes"
[ "$(hidden "$T/h1")" = '{"hiddenModels":["my-model","gemini-3.1-pro","gemini-3.8-flash","gemini-4-carbon"],"modelOrder":["gemini-4-carbon"]}' ] \
  && ok "a rerun shows models the proxy now serves and hides ones it dropped" || { bad "T3 Code rerun"; hidden "$T/h1"; }
hidesh "$T/h1" models-b --undo > /dev/null; hideps "$T/h2" models-b -Undo > /dev/null
same "$T/h1/$T3F" "$T/h2/$T3F" "both scripts undo the same way"
[ "$(hidden "$T/h1")" = '{"hiddenModels":["my-model"],"modelOrder":["gemini-4-carbon"]}' ] && ok "undo shows the models setup hid" || { bad "T3 Code hide undo"; hidden "$T/h1"; }
sh "$P/setuptest/fixture.sh" "$T/h3"; mkdir -p "$T/h3/.t3/caches"; cp "$T/h1/.t3/caches/antigravity.json" "$T/h3/.t3/caches/"
hidesh "$T/h3" models-b > /dev/null; hidesh "$T/h3" models-b --undo > /dev/null
[ "$(hidden "$T/h3")" = 'undefined' ] && ok "undo removes the preferences it made" || { bad "T3 Code prune"; hidden "$T/h3"; }

echo "== Pulls Weight's reporter for rtk and context-mode (setup.sh only)"
# A fake rtk and a sqlite3 with JSON functions, on the PATH only here.
mkdir -p "$T/rtkbin"
printf '#!/bin/sh\nexit 0\n' > "$T/rtkbin/rtk"
printf '#!/bin/sh\necho "[1]"\n' > "$T/rtkbin/sqlite3"
chmod +x "$T/rtkbin/rtk" "$T/rtkbin/sqlite3"
rtksh() { # home path-prefix proxy-path json-tool [--undo]
  env -i PATH="$2$T/bin:$PATH" HOME="$1" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$MURL/$3" FAIRSHARE_KEY="$KEY" FAIRSHARE_NO_INSTALL=1 \
    FAIRSHARE_JSON_TOOL="$4" FAIRSHARE_PULLSWEIGHT_SCRIPTS="$MURL/pwscripts" sh "$P/setup.sh" ${5:+"$5"} 2>&1
}
stop_hooks() { node -e 'const o = JSON.parse(require("fs").readFileSync(process.argv[1])); console.log(JSON.stringify((o.hooks || {}).Stop || null))' "$1/.claude/settings.json"; }
for tool in node python; do
  R="$T/rtk-$tool"; sh "$P/setuptest/fixture.sh" "$R"
  node -e 'const fs = require("fs"), f = process.argv[1], o = JSON.parse(fs.readFileSync(f));
    o.hooks = { Stop: [{ hooks: [{ type: "command", command: "say done" }] }], PreToolUse: [{ matcher: "Bash", hooks: [{ type: "command", command: "rtk hook claude" }] }] };
    fs.writeFileSync(f, JSON.stringify(o, null, 2) + "\n")' "$R/.claude/settings.json"
  rtksh "$R" "$T/rtkbin:" pw "$tool" > "$T/rtk-$tool.txt"
  rtksh "$R" "$T/rtkbin:" pw "$tool" > /dev/null
  want='[{"hooks":[{"type":"command","command":"say done"}]},{"hooks":[{"type":"command","command":"sh \"'"$R"'/.config/pullsweight/local-report.sh\""}]}]'
  [ "$(stop_hooks "$R")" = "$want" ] && grep -q "rtk and context-mode: Claude Code sends their counts to Pulls Weight" "$T/rtk-$tool.txt" \
    && ok "$tool: the Stop hook is added once, next to yours" || { bad "$tool: rtk Stop hook"; stop_hooks "$R"; cat "$T/rtk-$tool.txt"; }
  [ "$(ls -l "$R/.config/pullsweight/local-report.sh" | cut -c1-10)" = "-rwx------" ] && ok "$tool: the reporter is saved, mode 700" || bad "$tool: reporter file"
  # What the reporter leaves after a run, which undo removes too.
  printf 'decisions=1\ncommands=1\n' > "$R/.config/pullsweight/rtk-cursor"
  printf '1\n' > "$R/.config/pullsweight/ctx-stamp"
  printf 'local-report: sent 1 reports\n' > "$R/.config/pullsweight/report.log"
  rtksh "$R" "$T/rtkbin:" pw "$tool" --undo > "$T/rtk-$tool-undo.txt"
  [ "$(stop_hooks "$R")" = '[{"hooks":[{"type":"command","command":"say done"}]}]' ] && [ ! -e "$R/.config/pullsweight" ] \
    && node -e 'process.exit(JSON.parse(require("fs").readFileSync(process.argv[1])).hooks.PreToolUse[0].hooks[0].command === "rtk hook claude" ? 0 : 1)' "$R/.claude/settings.json" \
    && ok "$tool: undo removes only the reporter" || { bad "$tool: rtk undo"; stop_hooks "$R"; ls -la "$R/.config"; cat "$T/rtk-$tool-undo.txt"; }
done
R="$T/rtk-none"; sh "$P/setuptest/fixture.sh" "$R"
# Only the system folders, so an rtk installed on the test machine isn't found.
env -i PATH="$T/bin:/usr/bin:/bin" HOME="$R" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$MURL/pw" FAIRSHARE_KEY="$KEY" FAIRSHARE_NO_INSTALL=1 \
  FAIRSHARE_JSON_TOOL=python FAIRSHARE_PULLSWEIGHT_SCRIPTS="$MURL/pwscripts" sh "$P/setup.sh" > "$T/rtk-none.txt" 2>&1
[ "$(stop_hooks "$R")" = null ] && ! grep -q '^  rtk and context-mode:' "$T/rtk-none.txt" && ok "no rtk on this computer: no hook" || { bad "hook without rtk"; cat "$T/rtk-none.txt"; }
# context-mode 2 without rtk: its logs are in ~/.context-mode/projects.
mkdir -p "$T/sqlbin"; cp "$T/rtkbin/sqlite3" "$T/sqlbin/sqlite3"
R="$T/rtk-ctx2"; sh "$P/setuptest/fixture.sh" "$R"; mkdir -p "$R/.context-mode/projects/0123456789abcdef"
env -i PATH="$T/sqlbin:$T/bin:/usr/bin:/bin" HOME="$R" SHELL=/bin/zsh FAIRSHARE_OS=Linux FAIRSHARE_URL="$MURL/pw" FAIRSHARE_KEY="$KEY" FAIRSHARE_NO_INSTALL=1 \
  FAIRSHARE_JSON_TOOL=python FAIRSHARE_PULLSWEIGHT_SCRIPTS="$MURL/pwscripts" sh "$P/setup.sh" > "$T/rtk-ctx2.txt" 2>&1
[ "$(stop_hooks "$R")" = '[{"hooks":[{"type":"command","command":"sh \"'"$R"'/.config/pullsweight/local-report.sh\""}]}]' ] \
  && ok "context-mode 2 without rtk: the Stop hook is added" || { bad "hook for context-mode 2"; stop_hooks "$R"; cat "$T/rtk-ctx2.txt"; }
R="$T/rtk-nopw"; sh "$P/setuptest/fixture.sh" "$R"
rtksh "$R" "$T/rtkbin:" models-a node > "$T/rtk-nopw.txt"
[ "$(stop_hooks "$R")" = null ] && [ ! -e "$R/.config/pullsweight" ] && ok "a proxy without Pulls Weight: no hook" || { bad "hook without Pulls Weight"; cat "$T/rtk-nopw.txt"; }

echo "RESULT pass=$pass fail=$fail"
if [ "$fail" = 0 ]; then rm -rf "$T"; else echo "files kept in $T"; exit 1; fi
