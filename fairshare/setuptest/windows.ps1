# Runs setup.ps1 the way a teammate does on real Windows: downloaded with irm
# and run as a scriptblock, once in Windows PowerShell 5.1 and once in
# PowerShell 7. It sets real user environment variables in the registry, so run
# it only on a throwaway machine such as a CI runner.
#
#   FAIRSHARE_URL and FAIRSHARE_KEY must point at a running core with the plugin,
#   and FAIRSHARE_SCRIPTS at an address that serves setup.ps1 as GitHub does.
#   scripts/smoke.sh sets all three:
#   bash scripts/smoke.sh <core> <library> windows amd64 pwsh -NoProfile -File setuptest/windows.ps1
$ErrorActionPreference = 'Stop'
$url = $env:FAIRSHARE_URL
$key = $env:FAIRSHARE_KEY
$scripts = $env:FAIRSHARE_SCRIPTS
if (-not $url -or -not $key -or -not $scripts) { throw 'Set FAIRSHARE_URL, FAIRSHARE_KEY and FAIRSHARE_SCRIPTS.' }
if ([Environment]::OSVersion.Platform -ne 'Win32NT') { throw 'This test only runs on Windows.' }

$script:fail = 0
function Check([bool]$ok, [string]$what, [string]$detail = '') {
  if ($ok) { Write-Output "PASS $what" } else { Write-Output "FAIL $what $detail"; $script:fail++ }
}
function UserVar([string]$n) { return [Environment]::GetEnvironmentVariable($n, 'User') }
function Canon([string]$path) { return (Get-Content -Raw -LiteralPath $path | ConvertFrom-Json | ConvertTo-Json -Depth 30 -Compress) }

$claudeJson = "{`r`n  `"env`": {`"FOO`": `"bar`"},`r`n  `"permissions`": {`"allow`": [`"Bash(dir:*)`"]}`r`n}`r`n"
$codexToml = "model = `"gpt-6.1-sol`"`r`nmodel_provider = `"openai`"`r`n`r`n[profiles.fast]`r`nmodel = `"gpt-6.1-luna`"`r`n"
$agyJson = "{`r`n  `"theme`": `"dark`",`r`n  `"model`": `"Gemini 3 Pro`"`r`n}`r`n"
$utf8 = New-Object System.Text.UTF8Encoding($false)
$download = "& ([scriptblock]::Create((irm '${scripts}setup.ps1')))"

function New-StubExe([string]$path) {
  [void][IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($path))
  [IO.File]::WriteAllText($path, 'stub', $utf8)
}

foreach ($shell in @('powershell.exe', 'pwsh.exe')) {
  $ver = & $shell -NoProfile -Command '$PSVersionTable.PSVersion.ToString()'
  Write-Output "== $shell $ver"
  $h = Join-Path ([IO.Path]::GetTempPath()) ('fs-win-' + [guid]::NewGuid().ToString('N'))
  foreach ($d in @('.claude', '.codex', '.gemini\antigravity-cli', '.t3\userdata')) { [void](New-Item -ItemType Directory -Force -Path (Join-Path $h $d)) }
  $claude = Join-Path $h '.claude\settings.json'
  $codex = Join-Path $h '.codex\config.toml'
  $agy = Join-Path $h '.gemini\antigravity-cli\settings.json'
  $t3 = Join-Path $h '.t3\userdata\settings.json'
  [IO.File]::WriteAllText($claude, $claudeJson, $utf8)
  [IO.File]::WriteAllText($codex, $codexToml, $utf8)
  [IO.File]::WriteAllText($agy, $agyJson, $utf8)
  [Environment]::SetEnvironmentVariable('GEMINI_API_KEY', 'my-own-google-key', 'User')

  # The child shell sees this folder as the user's home and local app data.
  $savedProfile = $env:USERPROFILE
  $savedLocalAppData = $env:LOCALAPPDATA
  $savedClaudeUrl = $env:FAIRSHARE_CLAUDE_INSTALL_URL
  $savedCodexUrl = $env:FAIRSHARE_CODEX_INSTALL_URL
  $savedAgyUrl = $env:FAIRSHARE_AGY_INSTALL_URL
  $savedT3On = $env:FAIRSHARE_ENABLE_T3_ANTIGRAVITY
  $env:USERPROFILE = $h
  $env:LOCALAPPDATA = Join-Path $h 'AppData\Local'
  $env:FAIRSHARE_CLAUDE_INSTALL_URL = 'http://127.0.0.1:9/bad'
  $env:FAIRSHARE_CODEX_INSTALL_URL = 'http://127.0.0.1:9/bad'
  $env:FAIRSHARE_AGY_INSTALL_URL = 'http://127.0.0.1:9/bad'
  # The BacAlt installer turns Antigravity on with the variable, not the parameter.
  $env:FAIRSHARE_ENABLE_T3_ANTIGRAVITY = '1'
  New-StubExe (Join-Path $h '.local\bin\claude.exe')
  New-StubExe (Join-Path $env:LOCALAPPDATA 'Programs\OpenAI\Codex\bin\codex.exe')
  New-StubExe (Join-Path $env:LOCALAPPDATA 'agy\bin\agy.exe')
  foreach ($n in @('CLAUDE_CONFIG_DIR', 'CODEX_HOME', 'FAIRSHARE_KEY')) { Remove-Item "Env:$n" -ErrorAction SilentlyContinue }
  try {
    $out = (& $shell -NoProfile -NonInteractive -Command "$download -Url '$url' -Key '$key' -AgyModel 'Gemini 4 Hydrogen (High)'" 2>&1 | Out-String)
    Check ($out -match 'Claude Code' -and $out -notmatch 'could not' -and $out -notmatch 'install failed') "install runs" $out
    $c = Get-Content -Raw -LiteralPath $claude | ConvertFrom-Json
    Check ($c.env.ANTHROPIC_BASE_URL -eq $url -and $c.env.ANTHROPIC_AUTH_TOKEN -eq $key -and $c.env.FOO -eq 'bar') "Claude Code settings point at the proxy"
    $t = [IO.File]::ReadAllText($codex)
    Check ($t.Contains('# >>> fairshare >>>') -and $t.Contains('env_key = "FAIRSHARE_KEY"')) "Codex config has the fairshare provider"
    $crlf = ([regex]::Matches($t, "`r`n")).Count
    $lf = ([regex]::Matches($t, "`n")).Count
    Check ($crlf -eq $lf) "Codex config keeps CRLF line endings" "crlf=$crlf lf=$lf"
    $a = Get-Content -Raw -LiteralPath $agy | ConvertFrom-Json
    Check ($a.theme -eq 'dark') "agy settings keep their other values"
    Check ($a.model -eq 'Gemini 4 Hydrogen (High)') "agy gets the default model from -AgyModel"
    Check ((UserVar 'FAIRSHARE_KEY') -eq $key) "FAIRSHARE_KEY is a user variable"
    Check ((UserVar 'GEMINI_API_KEY') -eq $key -and (UserVar 'GOOGLE_GEMINI_BASE_URL') -eq $url) "agy variables are set"
    $ag = (Get-Content -Raw -LiteralPath $t3 | ConvertFrom-Json).providerInstances.antigravity
    Check ($ag.enabled -eq $true -and $ag.config.authMethod -eq 'gemini-api-key' -and $out -match 'turned Antigravity on') "FAIRSHARE_ENABLE_T3_ANTIGRAVITY turns Antigravity on in T3 Code" $out

    $out = (& $shell -NoProfile -NonInteractive -Command "$download -Undo" 2>&1 | Out-String)
    Check ($out -notmatch 'could not') "undo runs" $out
    $ag = (Get-Content -Raw -LiteralPath $t3 | ConvertFrom-Json).providerInstances.antigravity
    Check ($null -eq $ag.enabled -and $null -eq $ag.config) "undo turns Antigravity off in T3 Code again"
    Check ([IO.File]::ReadAllText($codex) -ceq $codexToml) "undo restores the Codex config byte for byte"
    $orig = Join-Path $h 'orig.json'
    [IO.File]::WriteAllText($orig, $claudeJson, $utf8)
    Check ((Canon $claude) -ceq (Canon $orig)) "undo restores the Claude Code settings"
    Check ($null -eq (UserVar 'FAIRSHARE_KEY') -and $null -eq (UserVar 'GOOGLE_GEMINI_BASE_URL')) "undo removes the variables it added"
    Check ((UserVar 'GEMINI_API_KEY') -eq 'my-own-google-key') "undo puts back the earlier GEMINI_API_KEY"
    Check (-not (Test-Path -LiteralPath (Join-Path $h '.config\fairshare'))) "undo removes its state folder"

    $out = (& $shell -NoProfile -NonInteractive -Command "$download -Url '$url' -Key 'sk-team-0000wrong'" 2>&1 | Out-String)
    Check ($out -match 'did not accept that key' -and $null -eq (UserVar 'FAIRSHARE_KEY')) "a wrong key is refused and changes nothing"

    # Codex writes new tables before the closing comment, which puts them inside the block.
    $foreign = "`r`n# my own server`r`n[mcp_servers.my_own_server]`r`ncommand = `"my-server`"`r`n`r`n[mcp_servers.pubmed]`r`nurl = `"https://example.com/mcp`"`r`n"
    $endLine = "# <<< fairshare <<<`r`n"
    $install = "$download -Url '$url' -Key '$key' -AgyModel 'Gemini 4 Hydrogen (High)'"
    [void](& $shell -NoProfile -NonInteractive -Command $install 2>&1 | Out-String)
    $inside = [IO.File]::ReadAllText($codex).Replace($endLine, $foreign + $endLine)
    [IO.File]::WriteAllText($codex, $inside, $utf8)
    $out = (& $shell -NoProfile -NonInteractive -Command $install 2>&1 | Out-String)
    $t = [IO.File]::ReadAllText($codex)
    Check ($inside.Contains($foreign) -and $t.Contains($foreign + "`r`n# >>> fairshare >>>`r`n") -and $t.EndsWith($endLine)) "rerun keeps tables that Codex added inside the block" $t
    Check (([regex]::Matches($t, '\[model_providers\.fairshare\]')).Count -eq 1) "rerun writes one fairshare provider" $t
    [IO.File]::WriteAllText($codex, $inside, $utf8)
    $out = (& $shell -NoProfile -NonInteractive -Command "$download -Undo" 2>&1 | Out-String)
    Check ([IO.File]::ReadAllText($codex) -ceq ($codexToml + $foreign)) "undo keeps tables that Codex added inside the block" $out
  } finally {
    $env:USERPROFILE = $savedProfile
    $env:LOCALAPPDATA = $savedLocalAppData
    $env:FAIRSHARE_CLAUDE_INSTALL_URL = $savedClaudeUrl
    $env:FAIRSHARE_CODEX_INSTALL_URL = $savedCodexUrl
    $env:FAIRSHARE_AGY_INSTALL_URL = $savedAgyUrl
    $env:FAIRSHARE_ENABLE_T3_ANTIGRAVITY = $savedT3On
    foreach ($n in @('FAIRSHARE_KEY', 'GOOGLE_GEMINI_BASE_URL', 'GEMINI_API_KEY')) { [Environment]::SetEnvironmentVariable($n, $null, 'User') }
    Remove-Item -Recurse -Force -LiteralPath $h -ErrorAction SilentlyContinue
  }
}

# The usage page's Windows line, pasted into Command Prompt. It starts Windows
# PowerShell itself, so this also covers pasting it into PowerShell.
Write-Output "== the usage page's line in Command Prompt"
$h = Join-Path ([IO.Path]::GetTempPath()) ('fs-win-' + [guid]::NewGuid().ToString('N'))
[void](New-Item -ItemType Directory -Force -Path (Join-Path $h '.claude'))
$claude = Join-Path $h '.claude\settings.json'
$page = 'powershell -NoProfile -Command "[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor 3072; & ([scriptblock]::Create((irm ' + $scripts + 'setup.ps1))) ARG"'
$bat = Join-Path $h 'line.cmd'
$savedProfile = $env:USERPROFILE
$savedLocalAppData = $env:LOCALAPPDATA
$savedClaudeUrl = $env:FAIRSHARE_CLAUDE_INSTALL_URL
$savedCodexUrl = $env:FAIRSHARE_CODEX_INSTALL_URL
$savedAgyUrl = $env:FAIRSHARE_AGY_INSTALL_URL
$env:USERPROFILE = $h
$env:LOCALAPPDATA = Join-Path $h 'AppData\Local'
$env:FAIRSHARE_CLAUDE_INSTALL_URL = 'http://127.0.0.1:9/bad'
$env:FAIRSHARE_CODEX_INSTALL_URL = 'http://127.0.0.1:9/bad'
$env:FAIRSHARE_AGY_INSTALL_URL = 'http://127.0.0.1:9/bad'
New-StubExe (Join-Path $h '.local\bin\claude.exe')
New-StubExe (Join-Path $env:LOCALAPPDATA 'Programs\OpenAI\Codex\bin\codex.exe')
New-StubExe (Join-Path $env:LOCALAPPDATA 'agy\bin\agy.exe')
foreach ($n in @('CLAUDE_CONFIG_DIR', 'CODEX_HOME', 'FAIRSHARE_KEY')) { Remove-Item "Env:$n" -ErrorAction SilentlyContinue }
try {
  [IO.File]::WriteAllText($bat, '@' + $page.Replace('ARG', "-Url $url -Key $key -AgyModel 'Gemini 4 Hydrogen (High)' -AgyModels 'claude-opus-5-5 gpt-6.1-sol'") + "`r`n", $utf8)
  $out = (cmd.exe /d /c $bat 2>&1 | Out-String)
  $c = Get-Content -Raw -LiteralPath $claude | ConvertFrom-Json
  Check ($c.env.ANTHROPIC_BASE_URL -eq $url -and $c.env.ANTHROPIC_AUTH_TOKEN -eq $key) "install from Command Prompt" $out
  [IO.File]::WriteAllText($bat, '@' + $page.Replace('ARG', '-Undo') + "`r`n", $utf8)
  $out = (cmd.exe /d /c $bat 2>&1 | Out-String)
  $c = Get-Content -Raw -LiteralPath $claude | ConvertFrom-Json
  Check ($null -eq $c.env.ANTHROPIC_AUTH_TOKEN -and $null -eq (UserVar 'FAIRSHARE_KEY')) "undo from Command Prompt" $out
} finally {
  $env:USERPROFILE = $savedProfile
  $env:LOCALAPPDATA = $savedLocalAppData
  $env:FAIRSHARE_CLAUDE_INSTALL_URL = $savedClaudeUrl
  $env:FAIRSHARE_CODEX_INSTALL_URL = $savedCodexUrl
  $env:FAIRSHARE_AGY_INSTALL_URL = $savedAgyUrl
  foreach ($n in @('FAIRSHARE_KEY', 'GOOGLE_GEMINI_BASE_URL', 'GEMINI_API_KEY')) { [Environment]::SetEnvironmentVariable($n, $null, 'User') }
  Remove-Item -Recurse -Force -LiteralPath $h -ErrorAction SilentlyContinue
}

Write-Output "== install or skip missing agents"
$srvDir = Join-Path ([IO.Path]::GetTempPath()) ('fs-srv-' + [guid]::NewGuid().ToString('N'))
[void][IO.Directory]::CreateDirectory($srvDir)
$hitsFile = Join-Path $srvDir 'hits.log'
$portFile = Join-Path $srvDir 'srv.port'
$srvJs = Join-Path $srvDir 'srv.js'
[IO.File]::WriteAllText($srvJs, @'
const fs = require('fs'), http = require('http');
const [hitsFile, portFile] = process.argv.slice(2);
const scripts = {
  '/claude.ps1': [
    'if (-not [Environment]::Is64BitProcess) { exit 7 }',
    '$b = Join-Path $env:USERPROFILE ".local\\bin"',
    '[void][IO.Directory]::CreateDirectory($b)',
    '[IO.File]::WriteAllText((Join-Path $b "claude.exe"), "stub")',
  ].join('\r\n') + '\r\n',
  '/codex.ps1': [
    'Set-StrictMode -Version Latest',
    'if ($env:CODEX_NON_INTERACTIVE -ne "1") { exit 8 }',
    'Write-Output "noisy stdout from codex installer"',
    '$b = Join-Path $env:LOCALAPPDATA "Programs\\OpenAI\\Codex\\bin"',
    '[void][IO.Directory]::CreateDirectory($b)',
    '[IO.File]::WriteAllText((Join-Path $b "codex.exe"), "stub")',
  ].join('\r\n') + '\r\n',
  '/agy.ps1': [
    '$b = Join-Path $env:LOCALAPPDATA "agy\\bin"',
    '[void][IO.Directory]::CreateDirectory($b)',
    '[IO.File]::WriteAllText((Join-Path $b "agy.exe"), "stub")',
  ].join('\r\n') + '\r\n',
  '/exit1.ps1': 'Write-Error "mock ps error" -ErrorAction Continue\r\nexit 1\r\n',
  '/throw.ps1': 'Set-StrictMode -Version Latest\r\nthrow "mock ps throw"\r\n',
};
const s = http.createServer((q, res) => {
  fs.appendFileSync(hitsFile, q.url + '\n');
  if (scripts[q.url]) {
    res.writeHead(200, { 'Content-Type': 'text/plain; charset=utf-8' });
    res.end(scripts[q.url]);
  } else {
    res.writeHead(404); res.end();
  }
});
s.listen(0, '127.0.0.1', () => fs.writeFileSync(portFile, String(s.address().port)));
'@, $utf8)
$srvProc = Start-Process -FilePath 'node' -ArgumentList @($srvJs, $hitsFile, $portFile) -PassThru -NoNewWindow
try {
  for ($i = 0; $i -lt 50 -and -not [IO.File]::Exists($portFile); $i++) { Start-Sleep -Milliseconds 100 }
  if (-not [IO.File]::Exists($portFile)) { throw 'mock HTTP server failed to start' }
  $murl = 'http://127.0.0.1:' + ([IO.File]::ReadAllText($portFile)).Trim()

  # Keep only Windows system and PowerShell folders on PATH so any preinstalled agents are hidden.
  $savedPath = $env:PATH
  $pathDirs = @((Join-Path $env:SystemRoot 'System32'))
  foreach ($exe in @('powershell.exe', 'pwsh.exe')) {
    $cmd = Get-Command $exe -ErrorAction SilentlyContinue
    if ($cmd) { $pathDirs += [IO.Path]::GetDirectoryName($cmd.Source) }
  }
  $env:PATH = [string]::Join(';', ($pathDirs | Select-Object -Unique))

  try {
    foreach ($shell in @('powershell.exe', 'pwsh.exe')) {
      Write-Output "== install-or-skip ($shell)"
      $savedProfile = $env:USERPROFILE
      $savedLocalAppData = $env:LOCALAPPDATA
      $savedClaudeUrl = $env:FAIRSHARE_CLAUDE_INSTALL_URL
      $savedCodexUrl = $env:FAIRSHARE_CODEX_INSTALL_URL
      $savedAgyUrl = $env:FAIRSHARE_AGY_INSTALL_URL

      # 1. Existing claude binary is skipped; empty .codex dir and missing agy are installed & configured.
      $h1 = Join-Path $srvDir ('h1-' + $shell.Replace('.', '_'))
      [void](New-Item -ItemType Directory -Force -Path (Join-Path $h1 '.codex'))
      New-StubExe (Join-Path $h1 '.local\bin\claude.exe')
      [IO.File]::WriteAllText($hitsFile, '', $utf8)
      $env:USERPROFILE = $h1
      $env:LOCALAPPDATA = Join-Path $h1 'AppData\Local'
      $env:FAIRSHARE_CLAUDE_INSTALL_URL = "$murl/claude.ps1"
      $env:FAIRSHARE_CODEX_INSTALL_URL = "$murl/codex.ps1"
      $env:FAIRSHARE_AGY_INSTALL_URL = "$murl/agy.ps1"
      foreach ($n in @('CLAUDE_CONFIG_DIR', 'CODEX_HOME', 'FAIRSHARE_KEY')) { Remove-Item "Env:$n" -ErrorAction SilentlyContinue }
      try {
        $out = (& $shell -NoProfile -NonInteractive -Command "$download -Url '$url' -Key '$key'" 2>&1 | Out-String)
        $rc = $LASTEXITCODE
        $hits = [IO.File]::ReadAllLines($hitsFile)
        Check ($rc -eq 0 -and ($hits -notcontains '/claude.ps1') -and ($hits -contains '/codex.ps1') -and ($hits -contains '/agy.ps1')) "$shell skipped existing claude and installed codex/agy" "$out hits=$($hits -join ',')"
        Check ([IO.File]::Exists((Join-Path $h1 '.claude\settings.json')) -and [IO.File]::Exists((Join-Path $h1 '.codex\config.toml')) -and [IO.File]::Exists((Join-Path $h1 '.gemini\antigravity-cli\settings.json'))) "$shell configured all 3 agents"
        Check ($out -match 'so they get the new tools and variables' -and $out -notmatch 'This window is ready') "$shell reports new-terminal prompt when installing" $out

        [IO.File]::WriteAllText($hitsFile, '', $utf8)
        $out = (& $shell -NoProfile -NonInteractive -Command "$download -Undo" 2>&1 | Out-String)
        Check (([IO.File]::ReadAllLines($hitsFile)).Count -eq 0 -and $null -eq (UserVar 'FAIRSHARE_KEY')) "$shell -Undo never invokes installers" $out

        # 2. exit 1 and throw failures skip failed agents without aborting working agents.
        $h2 = Join-Path $srvDir ('h2-' + $shell.Replace('.', '_'))
        [void][IO.Directory]::CreateDirectory($h2)
        $env:USERPROFILE = $h2
        $env:LOCALAPPDATA = Join-Path $h2 'AppData\Local'
        $env:FAIRSHARE_CLAUDE_INSTALL_URL = "$murl/exit1.ps1"
        $env:FAIRSHARE_CODEX_INSTALL_URL = "$murl/throw.ps1"
        $env:FAIRSHARE_AGY_INSTALL_URL = "$murl/agy.ps1"
        $out = (& $shell -NoProfile -NonInteractive -Command "$download -Url '$url' -Key '$key'" 2>&1 | Out-String)
        $rc = $LASTEXITCODE
        Check ($rc -eq 0 -and $out -match 'Claude Code: install failed, skipped' -and $out -match 'Codex: install failed, skipped') "$shell skipped exit1/throw installer failures" $out
        Check (-not [IO.File]::Exists((Join-Path $h2 '.claude\settings.json')) -and -not [IO.File]::Exists((Join-Path $h2 '.codex\config.toml')) -and [IO.File]::Exists((Join-Path $h2 '.gemini\antigravity-cli\settings.json'))) "$shell configured agy despite other installer failures"

        # 3. -NoInstall skips installing and falls back to existing config folders.
        $h3 = Join-Path $srvDir ('h3-' + $shell.Replace('.', '_'))
        [void](New-Item -ItemType Directory -Force -Path (Join-Path $h3 '.claude'))
        [IO.File]::WriteAllText($hitsFile, '', $utf8)
        $env:USERPROFILE = $h3
        $env:LOCALAPPDATA = Join-Path $h3 'AppData\Local'
        $env:FAIRSHARE_CLAUDE_INSTALL_URL = "$murl/claude.ps1"
        $env:FAIRSHARE_CODEX_INSTALL_URL = "$murl/codex.ps1"
        $env:FAIRSHARE_AGY_INSTALL_URL = "$murl/agy.ps1"
        $out = (& $shell -NoProfile -NonInteractive -Command "$download -Url '$url' -Key '$key' -NoInstall" 2>&1 | Out-String)
        Check (([IO.File]::ReadAllLines($hitsFile)).Count -eq 0 -and [IO.File]::Exists((Join-Path $h3 '.claude\settings.json')) -and $out -match 'Codex: not found, skipped' -and $out -match 'agy: not found, skipped') "$shell -NoInstall hit zero installers" $out
      } finally {
        $env:USERPROFILE = $savedProfile
        $env:LOCALAPPDATA = $savedLocalAppData
        $env:FAIRSHARE_CLAUDE_INSTALL_URL = $savedClaudeUrl
        $env:FAIRSHARE_CODEX_INSTALL_URL = $savedCodexUrl
        $env:FAIRSHARE_AGY_INSTALL_URL = $savedAgyUrl
        foreach ($n in @('FAIRSHARE_KEY', 'GOOGLE_GEMINI_BASE_URL', 'GEMINI_API_KEY')) { [Environment]::SetEnvironmentVariable($n, $null, 'User') }
      }
    }
  } finally {
    $env:PATH = $savedPath
  }
} finally {
  if ($srvProc -and -not $srvProc.HasExited) { $srvProc.Kill() }
  Remove-Item -Recurse -Force -LiteralPath $srvDir -ErrorAction SilentlyContinue
}

Write-Output "RESULT fail=$script:fail"
if ($script:fail) { exit 1 }
