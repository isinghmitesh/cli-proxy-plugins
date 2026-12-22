# Team proxy setup for Claude Code, Codex and the Antigravity CLI (agy) on Windows.
# Works in Windows PowerShell 5.1 and PowerShell 7. Paste into PowerShell:
#
#   & ([scriptblock]::Create((irm <this file's URL>))) -Url https://<proxy> -Key sk-team-...
#   & ([scriptblock]::Create((irm <this file's URL>))) -Undo
#
# The usage page gives each person this line with their key, the proxy address and
# the agy models (-AgyModel, -AgyModels) filled in. It downloads this file from
# GitHub at the tag of the plugin version the proxy runs.
#
# By default, it checks for Claude Code, Codex and agy, installs any missing ones
# using each vendor's official installer (-NoInstall skips installing), and sets
# up whichever are present:
#   Claude Code  %USERPROFILE%\.claude\settings.json: ANTHROPIC_BASE_URL and ANTHROPIC_AUTH_TOKEN under "env".
#   Codex        %USERPROFILE%\.codex\config.toml: a "fairshare" model provider, made the default.
#                Codex reads the key from the FAIRSHARE_KEY environment variable.
#   agy          %USERPROFILE%\.gemini\antigravity-cli\settings.json: modelProvider "gemini", a default
#                model and team models, plus the GOOGLE_GEMINI_BASE_URL and GEMINI_API_KEY variables.
#   T3 Code      %USERPROFILE%\.t3\userdata\settings.json, if T3 Code is set up on this computer: its
#                Antigravity provider signs in with the team key and gets GOOGLE_GEMINI_BASE_URL.
#                T3 Code keeps Antigravity off until it's turned on. -EnableT3Antigravity or
#                FAIRSHARE_ENABLE_T3_ANTIGRAVITY=1 turns it on, and -Undo turns it off again.
# agy's default model is -AgyModel if the proxy's model list has it, else the first one in
# $AgyDefaults below that the list has. agy's own default may not be in the pool.
# Environment variables are set for your Windows user, so new terminals get them. -Undo puts back
# any value they replaced. Each file is copied to <file>.fairshare-<time> before it changes.
# Run it again to change the key. With -NoInstall, the only network request is the key check against the team proxy.
param([string]$Key = "", [switch]$Undo, [string]$Url = "", [string]$AgyModel = "", [string]$AgyModels = "", [switch]$NoInstall, [switch]$EnableT3Antigravity)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

# Arguments win over the FAIRSHARE_* variables, which setup.sh reads too.
$Base = $Url
if (-not $Base -and $env:FAIRSHARE_URL) { $Base = $env:FAIRSHARE_URL }
if (-not $PSBoundParameters.ContainsKey("AgyModel") -and $env:FAIRSHARE_AGY_MODEL) { $AgyModel = $env:FAIRSHARE_AGY_MODEL }
if (-not $PSBoundParameters.ContainsKey("AgyModels") -and $env:FAIRSHARE_AGY_MODELS) { $AgyModels = $env:FAIRSHARE_AGY_MODELS }
$SkipInstall = $NoInstall.IsPresent -or ($env:FAIRSHARE_NO_INSTALL -match '^(?i:1|true|yes)$')
# Older versions of this script stop on an unknown parameter but ignore an unknown
# variable, so a caller that may get an older version sets the variable.
$T3On = $EnableT3Antigravity.IsPresent -or ($env:FAIRSHARE_ENABLE_T3_ANTIGRAVITY -match '^(?i:1|true|yes)$')
$ClaudeInstallUrl = if ($env:FAIRSHARE_CLAUDE_INSTALL_URL) { $env:FAIRSHARE_CLAUDE_INSTALL_URL } else { "https://claude.ai/install.ps1" }
$CodexInstallUrl = if ($env:FAIRSHARE_CODEX_INSTALL_URL) { $env:FAIRSHARE_CODEX_INSTALL_URL } else { "https://chatgpt.com/codex/install.ps1" }
$AgyInstallUrl = if ($env:FAIRSHARE_AGY_INSTALL_URL) { $env:FAIRSHARE_AGY_INSTALL_URL } else { "https://antigravity.google/cli/install.ps1" }
$LocalAppData = $env:LOCALAPPDATA

$H = $env:USERPROFILE
if (-not $H) { $H = $HOME }
$Dir = [IO.Path]::Combine($H, ".config", "fairshare")
$StateFile = [IO.Path]::Combine($Dir, "setup-state")
$Stamp = Get-Date -Format "yyyyMMdd-HHmmss"
$Begin = "# >>> fairshare >>>"
$End = "# <<< fairshare <<<"
$CodexLine = 'model_provider = "fairshare" # fairshare'
$PrevPrefix = "# fairshare-previous: "
$ClaudeDir = [IO.Path]::Combine($H, ".claude")
if ($env:CLAUDE_CONFIG_DIR) { $ClaudeDir = $env:CLAUDE_CONFIG_DIR }
$CodexDir = [IO.Path]::Combine($H, ".codex")
if ($env:CODEX_HOME) { $CodexDir = $env:CODEX_HOME }
$AgyDir = [IO.Path]::Combine($H, ".gemini", "antigravity-cli")
# T3 Code runs agy with its own settings folder, sign-in method and environment.
$T3Home = [IO.Path]::Combine($H, ".t3")
if ($env:T3CODE_HOME) { $T3Home = $env:T3CODE_HOME }
$T3File = [IO.Path]::Combine($T3Home, "userdata", "settings.json")
$T3Agy = @("providerInstances", "antigravity")
# T3 Code's list of the Antigravity models agy offers, saved when it last checked them.
$T3Cache = [IO.Path]::Combine($T3Home, "caches", "antigravity.json")
$T3Hidden = @("providerModelPreferences", "antigravity", "hiddenModels")
$EnvNames = @("FAIRSHARE_KEY", "GOOGLE_GEMINI_BASE_URL", "GEMINI_API_KEY")
# agy model ID and the label agy's settings take for it, best first. Same list as setup.sh.
$AgyDefaults = @(
  @("gemini-4-hydrogen", "Gemini 4 Hydrogen (High)"),
  @("gemini-4-neon", "Gemini 4 Neon (High)"),
  @("gemini-4-carbon", "Gemini 4 Carbon (High)"),
  @("gemini-3.8-flash", "Gemini 3.8 Flash (High)")
)
# Tests point this at a file instead of the Windows user environment.
$EnvFile = $env:FAIRSHARE_USER_ENV_FILE
$Utf8 = New-Object System.Text.UTF8Encoding $false

function Say([string]$s) { Write-Host $s }

# ---- Files ----
function Read-Text([string]$f) {
  if ([IO.File]::Exists($f)) { return [IO.File]::ReadAllText($f) }
  return ""
}
# Writes through symlinks and keeps the file's permissions. No byte order mark.
function Write-Text([string]$f, [string]$t) { [IO.File]::WriteAllText($f, $t, $Utf8) }
function Backup([string]$f) {
  if ([IO.File]::Exists($f)) { [IO.File]::Copy($f, $f + ".fairshare-" + $Stamp, $true) }
}
function Get-Newline([string]$t) {
  if ($t.Contains("`r`n")) { return "`r`n" }
  return "`n"
}
function Split-Lines([string]$t) {
  $list = New-Object System.Collections.Generic.List[string]
  if ($t.Length -gt 0) {
    foreach ($l in $t.Split([char]10)) { $list.Add($l.TrimEnd([char]13)) }
    if ($t[$t.Length - 1] -eq [char]10) { $list.RemoveAt($list.Count - 1) }
  }
  return , $list
}
function Join-Lines($list, [string]$nl) {
  if ($list.Count -eq 0) { return "" }
  return [string]::Join($nl, $list.ToArray()) + $nl
}
# Drops the Begin and End lines, the fairshare tables between them, and the one blank line the
# install put before Begin. Codex adds new tables before the closing comment, so they end up
# inside the block. Those stay.
function Remove-Block([string]$t) {
  $out = New-Object System.Collections.Generic.List[string]
  $block = $false
  $own = $false
  $pend = $false
  foreach ($l in (Split-Lines $t)) {
    if ($l -ceq $Begin) { $block = $true; $own = $false; $pend = $false; continue }
    if ($l -ceq $End) {
      if ($own) { $pend = $false }
      $block = $false; $own = $false
      continue
    }
    if ($block -and $l -cmatch '^[ \t]*\[') {
      $own = $l -cmatch '^[ \t]*\[model_providers\.fairshare[\].]'
      if ($own) { $pend = $false; continue }
    }
    if ($own -and $l -eq "") { $pend = $true; continue }
    if ($own -and $l -cnotmatch '^[ \t]*#') { $pend = $false; continue }
    if ($pend) { $out.Add(""); $pend = $false }
    if ($l -eq "") { $pend = $true; continue }
    $out.Add($l)
  }
  if ($pend) { $out.Add("") }
  return Join-Lines $out (Get-Newline $t)
}

# ---- Environment variables for the Windows user, and for this window ----
function Get-UserEnv([string]$n) {
  if ($EnvFile) {
    if (-not [IO.File]::Exists($EnvFile)) { return $null }
    foreach ($l in [IO.File]::ReadAllLines($EnvFile)) {
      if ($l.StartsWith($n + "=", [StringComparison]::Ordinal)) { return $l.Substring($n.Length + 1) }
    }
    return $null
  }
  return [Environment]::GetEnvironmentVariable($n, [EnvironmentVariableTarget]::User)
}
function Set-UserEnv([string]$n, $v) {
  if ($EnvFile) {
    $keep = New-Object System.Collections.Generic.List[string]
    if ([IO.File]::Exists($EnvFile)) {
      foreach ($l in [IO.File]::ReadAllLines($EnvFile)) {
        if (-not $l.StartsWith($n + "=", [StringComparison]::Ordinal)) { $keep.Add($l) }
      }
    }
    if ($null -ne $v) { $keep.Add($n + "=" + $v) }
    [IO.File]::WriteAllLines($EnvFile, $keep.ToArray())
  } elseif ($null -ne $v) {
    [Environment]::SetEnvironmentVariable($n, [string]$v, [EnvironmentVariableTarget]::User)
  } else {
    [Environment]::SetEnvironmentVariable($n, [NullString]::Value, [EnvironmentVariableTarget]::User)
  }
  if ($null -ne $v) { Set-Item -LiteralPath ("Env:" + $n) -Value ([string]$v) }
  else { Remove-Item -LiteralPath ("Env:" + $n) -ErrorAction SilentlyContinue }
}

# State from the last install, so -Undo removes exactly what was added.
function Read-State {
  $s = @{}
  if ([IO.File]::Exists($StateFile)) {
    foreach ($l in [IO.File]::ReadAllLines($StateFile)) {
      $i = $l.IndexOf("=")
      if ($i -gt 0) { $s[$l.Substring(0, $i)] = $l.Substring($i + 1) }
    }
  }
  return $s
}

# ---- JSON: a small parser and writer, so key order and formatting stay predictable ----
# Objects are ordered and case-sensitive. Numbers keep their original text.
$JsonWs = [regex]'\G[ \t\r\n]*'
$JsonStr = [regex]'\G"((?:[^"\\\u0000-\u001F]|\\["\\/bfnrt]|\\u[0-9a-fA-F]{4})*)"'
$JsonNum = [regex]'\G-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?'
$JsonUnesc = [regex]'\\(?:u([0-9a-fA-F]{4})|(["\\/bfnrt]))'
$JsonUnescEval = [System.Text.RegularExpressions.MatchEvaluator] {
  param($m)
  if ($m.Groups[1].Success) { return [string][char][Convert]::ToInt32($m.Groups[1].Value, 16) }
  $c = $m.Groups[2].Value
  if ($c -ceq "b") { return [string][char]8 }
  if ($c -ceq "f") { return [string][char]12 }
  if ($c -ceq "n") { return [string][char]10 }
  if ($c -ceq "r") { return [string][char]13 }
  if ($c -ceq "t") { return [string][char]9 }
  return $c
}
$JsonEsc = [regex]'["\\\u0000-\u001F]'
$JsonEscEval = [System.Text.RegularExpressions.MatchEvaluator] {
  param($m)
  $c = $m.Value
  if ($c -ceq '"') { return '\"' }
  if ($c -ceq '\') { return '\\' }
  $n = [int][char]$c
  if ($n -eq 8) { return '\b' }
  if ($n -eq 12) { return '\f' }
  if ($n -eq 10) { return '\n' }
  if ($n -eq 13) { return '\r' }
  if ($n -eq 9) { return '\t' }
  return ('\u{0:x4}' -f $n)
}
function New-JsonObject { return , ([System.Collections.Specialized.OrderedDictionary]::new([StringComparer]::Ordinal)) }
function Skip-JsonWs($st) { $st.i += $JsonWs.Match($st.s, $st.i).Length }
function Get-JsonChar($st) {
  if ($st.i -lt $st.s.Length) { return [string]$st.s[$st.i] }
  return ""
}
function Read-JsonValue($st) {
  Skip-JsonWs $st
  $c = Get-JsonChar $st
  if ($c -ceq "{") {
    $st.i += 1
    $o = New-JsonObject
    Skip-JsonWs $st
    if ((Get-JsonChar $st) -ceq "}") { $st.i += 1; return , $o }
    while ($true) {
      Skip-JsonWs $st
      $m = $JsonStr.Match($st.s, $st.i)
      if (-not $m.Success) { throw ("bad JSON: expected a name at character " + $st.i) }
      $st.i += $m.Length
      $k = $JsonUnesc.Replace($m.Groups[1].Value, $JsonUnescEval)
      Skip-JsonWs $st
      if ((Get-JsonChar $st) -cne ":") { throw ("bad JSON: expected : at character " + $st.i) }
      $st.i += 1
      $v = Read-JsonValue $st
      $o[$k] = $v
      Skip-JsonWs $st
      $c = Get-JsonChar $st
      $st.i += 1
      if ($c -ceq ",") { continue }
      if ($c -ceq "}") { return , $o }
      throw ("bad JSON: expected , or } at character " + ($st.i - 1))
    }
  }
  if ($c -ceq "[") {
    $st.i += 1
    $a = New-Object System.Collections.ArrayList
    Skip-JsonWs $st
    if ((Get-JsonChar $st) -ceq "]") { $st.i += 1; return , $a }
    while ($true) {
      $v = Read-JsonValue $st
      [void]$a.Add($v)
      Skip-JsonWs $st
      $c = Get-JsonChar $st
      $st.i += 1
      if ($c -ceq ",") { continue }
      if ($c -ceq "]") { return , $a }
      throw ("bad JSON: expected , or ] at character " + ($st.i - 1))
    }
  }
  if ($c -ceq '"') {
    $m = $JsonStr.Match($st.s, $st.i)
    if (-not $m.Success) { throw ("bad JSON: bad string at character " + $st.i) }
    $st.i += $m.Length
    return $JsonUnesc.Replace($m.Groups[1].Value, $JsonUnescEval)
  }
  foreach ($w in @("true", "false", "null")) {
    if ([string]::CompareOrdinal($st.s, $st.i, $w, 0, $w.Length) -eq 0) {
      $st.i += $w.Length
      if ($w -ceq "true") { return $true }
      if ($w -ceq "false") { return $false }
      return $null
    }
  }
  $m = $JsonNum.Match($st.s, $st.i)
  if ($m.Success -and $m.Length -gt 0) {
    $st.i += $m.Length
    return [pscustomobject]@{ JsonNumber = $m.Value }
  }
  throw ("bad JSON: unexpected character at " + $st.i)
}
function Write-JsonString($sb, [string]$s) {
  [void]$sb.Append('"').Append($JsonEsc.Replace($s, $JsonEscEval)).Append('"')
}
# Same layout as JSON.stringify(value, null, 2).
function Write-JsonValue($sb, $v, [string]$ind) {
  if ($null -eq $v) { [void]$sb.Append("null"); return }
  if ($v -is [bool]) {
    if ($v) { [void]$sb.Append("true") } else { [void]$sb.Append("false") }
    return
  }
  if ($v -is [string]) { Write-JsonString $sb $v; return }
  $in = $ind + "  "
  # get_Count() and get_Keys(): on a dictionary, $v.Count would read a JSON key named "Count".
  if ($v -is [System.Collections.IDictionary]) {
    if ($v.get_Count() -eq 0) { [void]$sb.Append("{}"); return }
    [void]$sb.Append("{")
    $first = $true
    foreach ($k in @($v.get_Keys())) {
      if (-not $first) { [void]$sb.Append(",") }
      $first = $false
      [void]$sb.Append("`n").Append($in)
      Write-JsonString $sb ([string]$k)
      [void]$sb.Append(": ")
      Write-JsonValue $sb $v[$k] $in
    }
    [void]$sb.Append("`n").Append($ind).Append("}")
    return
  }
  if ($v -is [System.Collections.IList]) {
    if ($v.Count -eq 0) { [void]$sb.Append("[]"); return }
    [void]$sb.Append("[")
    for ($j = 0; $j -lt $v.Count; $j++) {
      if ($j -gt 0) { [void]$sb.Append(",") }
      [void]$sb.Append("`n").Append($in)
      Write-JsonValue $sb $v[$j] $in
    }
    [void]$sb.Append("`n").Append($ind).Append("]")
    return
  }
  if ($null -ne $v.PSObject.Properties["JsonNumber"]) { [void]$sb.Append($v.JsonNumber); return }
  if ($v -is [int] -or $v -is [long] -or $v -is [double] -or $v -is [decimal]) {
    [void]$sb.Append(([IFormattable]$v).ToString($null, [Globalization.CultureInfo]::InvariantCulture))
    return
  }
  throw ("cannot write a " + $v.GetType().FullName + " as JSON")
}
function Format-Json($v) {
  $sb = New-Object System.Text.StringBuilder
  Write-JsonValue $sb $v ""
  return $sb.ToString()
}
# ops: lists of (op, path, value). set creates missing objects on the path; del removes a key,
# only if it still holds the value when one is given; delprefix removes keys starting with
# the value from an object; prune removes an object that is empty. setentry (op, path, name,
# value) sets {name, value, sensitive: false} in a list, replacing an entry with that name;
# delentry removes the entries with that name and value, and the list if it ends up empty.
# hide (op, path, drop, add) removes the strings in drop from a list and appends those in add
# that it lacks, creating the path when add has any. It removes the list if it ends up empty.
function Edit-JsonFile([string]$f, $ops) {
  $text = Read-Text $f
  if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
  if ($text.Trim().Length -gt 0) {
    $st = @{ s = $text; i = 0 }
    $o = Read-JsonValue $st
    Skip-JsonWs $st
    if ($st.i -lt $text.Length) { throw ("bad JSON: extra text at character " + $st.i) }
    if (-not ($o -is [System.Collections.IDictionary])) { throw "not a JSON object" }
  } else {
    $o = New-JsonObject
  }
  foreach ($x in $ops) {
    $op = $x[0]
    $path = @($x[1])
    $cur = $o
    $ok = $true
    for ($j = 0; $j -lt $path.Count - 1; $j++) {
      $nx = $null
      if ($cur.Contains($path[$j])) { $nx = $cur[$path[$j]] }
      if (-not ($nx -is [System.Collections.IDictionary])) {
        if ($op -cne "set" -and $op -cne "setentry" -and -not ($op -ceq "hide" -and @($x[3]).Count -gt 0)) { $ok = $false; break }
        $nx = New-JsonObject
        $cur[$path[$j]] = $nx
      }
      $cur = $nx
    }
    if (-not $ok) { continue }
    $k = $path[$path.Count - 1]
    if ($op -ceq "set") { $cur[$k] = $x[2] }
    elseif ($op -ceq "del") {
      if ($cur.Contains($k) -and ($x.Count -lt 3 -or (Format-Json $cur[$k]) -ceq (Format-Json $x[2]))) { $cur.Remove($k) }
    } elseif ($op -ceq "delprefix") {
      $t = $null
      if ($cur.Contains($k)) { $t = $cur[$k] }
      if ($t -is [System.Collections.IDictionary]) {
        foreach ($n in @($t.get_Keys())) { if (([string]$n).StartsWith($x[2], [StringComparison]::Ordinal)) { $t.Remove($n) } }
      }
    } elseif ($op -ceq "prune") {
      if ($cur.Contains($k) -and $cur[$k] -is [System.Collections.IDictionary] -and $cur[$k].get_Count() -eq 0) { $cur.Remove($k) }
    } elseif ($op -ceq "setentry") {
      if (-not ($cur.Contains($k) -and $cur[$k] -is [System.Collections.IList])) { $cur[$k] = New-Object System.Collections.ArrayList }
      $a = $cur[$k]
      $e = New-JsonObject
      $e["name"] = $x[2]
      $e["value"] = $x[3]
      $e["sensitive"] = $false
      $i = 0
      while ($i -lt $a.Count -and -not (Test-JsonEntry $a[$i] $x[2])) { $i++ }
      if ($i -lt $a.Count) { $a[$i] = $e } else { [void]$a.Add($e) }
    } elseif ($op -ceq "delentry") {
      if ($cur.Contains($k) -and $cur[$k] -is [System.Collections.IList]) {
        $a = $cur[$k]
        for ($i = $a.Count - 1; $i -ge 0; $i--) {
          if ((Test-JsonEntry $a[$i] $x[2]) -and $a[$i]["value"] -is [string] -and $a[$i]["value"] -ceq $x[3]) { $a.RemoveAt($i) }
        }
        if ($a.Count -eq 0) { $cur.Remove($k) }
      }
    } elseif ($op -ceq "hide") {
      $h = New-Object System.Collections.ArrayList
      if ($cur.Contains($k) -and $cur[$k] -is [System.Collections.IList]) {
        foreach ($e in $cur[$k]) { if (-not ($e -is [string] -and @($x[2]) -ccontains $e)) { [void]$h.Add($e) } }
      }
      foreach ($e in @($x[3])) { if (-not ($h -ccontains $e)) { [void]$h.Add($e) } }
      if ($h.Count -gt 0) { $cur[$k] = $h } elseif ($cur.Contains($k)) { $cur.Remove($k) }
    }
  }
  Write-Text $f ((Format-Json $o) + "`n")
}
function Test-JsonEntry($e, [string]$name) {
  return ($e -is [System.Collections.IDictionary]) -and $e.Contains("name") -and ($e["name"] -is [string]) -and ($e["name"] -ceq $name)
}
function New-Ops { return , (New-Object System.Collections.ArrayList) }

function Find-Command([string]$n) { return $null -ne (Get-Command $n -ErrorAction SilentlyContinue) }

function Invoke-RemoteInstaller([string]$InstallerUrl, [hashtable]$ExtraEnv = @{}) {
  $tmp = [IO.Path]::Combine([IO.Path]::GetTempPath(), ("fairshare-inst-" + [guid]::NewGuid().ToString("N") + ".ps1"))
  $psExe = [Diagnostics.Process]::GetCurrentProcess().MainModule.FileName
  if (-not $psExe) {
    $psExe = if ($PSVersionTable.PSVersion.Major -ge 6) { "pwsh" } else { "powershell.exe" }
  }
  if ([Environment]::Is64BitOperatingSystem -and -not [Environment]::Is64BitProcess -and $env:SystemRoot) {
    $nativePs = [IO.Path]::Combine($env:SystemRoot, "Sysnative", "WindowsPowerShell", "v1.0", "powershell.exe")
    if ([IO.File]::Exists($nativePs)) { $psExe = $nativePs }
  }
  $saved = @{}
  foreach ($k in $ExtraEnv.Keys) {
    $saved[$k] = [Environment]::GetEnvironmentVariable($k, "Process")
    [Environment]::SetEnvironmentVariable($k, [string]$ExtraEnv[$k], "Process")
  }
  $savedScriptEnv = [Environment]::GetEnvironmentVariable("FAIRSHARE_INSTALLER_SCRIPT", "Process")
  $prevPref = $ErrorActionPreference
  try {
    Invoke-WebRequest -UseBasicParsing -TimeoutSec 30 -Uri $InstallerUrl -OutFile $tmp -ErrorAction Stop
    [Environment]::SetEnvironmentVariable("FAIRSHARE_INSTALLER_SCRIPT", $tmp, "Process")
    $ErrorActionPreference = "Continue"
    $global:LASTEXITCODE = 0
    & $psExe -NoProfile -NonInteractive -Command 'try { [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor 3072 } catch {}; & ([scriptblock]::Create([IO.File]::ReadAllText($env:FAIRSHARE_INSTALLER_SCRIPT, [Text.Encoding]::UTF8)))' | Out-Host
    $ok = ($LASTEXITCODE -eq 0)
    $global:LASTEXITCODE = 0
    return $ok
  } catch {
    Say ("    " + $_.Exception.Message)
    return $false
  } finally {
    $ErrorActionPreference = $prevPref
    [Environment]::SetEnvironmentVariable("FAIRSHARE_INSTALLER_SCRIPT", $savedScriptEnv, "Process")
    foreach ($k in $ExtraEnv.Keys) {
      [Environment]::SetEnvironmentVariable($k, $saved[$k], "Process")
    }
    if ([IO.File]::Exists($tmp)) { [IO.File]::Delete($tmp) }
  }
}

# ---- Claude Code ----
function Test-ClaudeInstalled {
  return (Find-Command "claude") -or [IO.File]::Exists([IO.Path]::Combine($H, ".local", "bin", "claude.exe"))
}
function Install-ClaudeCli { return Invoke-RemoteInstaller $ClaudeInstallUrl }
function Install-Claude {
  $f = [IO.Path]::Combine($ClaudeDir, "settings.json")
  [void][IO.Directory]::CreateDirectory($ClaudeDir)
  $ops = New-Ops
  [void]$ops.Add(@("set", @("env", "ANTHROPIC_BASE_URL"), $Base))
  [void]$ops.Add(@("set", @("env", "ANTHROPIC_AUTH_TOKEN"), $Key))
  Backup $f
  Edit-JsonFile $f $ops
  Say ("  Claude Code: " + $f)
}
function Undo-Claude([string]$oldKey) {
  $f = [IO.Path]::Combine($ClaudeDir, "settings.json")
  if (-not (Read-Text $f).Contains('"ANTHROPIC_AUTH_TOKEN"')) { return }
  $ops = New-Ops
  [void]$ops.Add(@("del", @("env", "ANTHROPIC_BASE_URL"), $Base))
  if ($oldKey) { [void]$ops.Add(@("del", @("env", "ANTHROPIC_AUTH_TOKEN"), $oldKey)) }
  [void]$ops.Add(@("prune", @("env")))
  Backup $f
  Edit-JsonFile $f $ops
  Say ("  Claude Code: removed from " + $f)
}

# ---- Codex ----
function Test-CodexInstalled {
  return (Find-Command "codex") -or
    ([bool]$env:CODEX_INSTALL_DIR -and [IO.File]::Exists([IO.Path]::Combine($env:CODEX_INSTALL_DIR, "codex.exe"))) -or
    ([bool]$LocalAppData -and [IO.File]::Exists([IO.Path]::Combine($LocalAppData, "Programs", "OpenAI", "Codex", "bin", "codex.exe"))) -or
    [IO.File]::Exists([IO.Path]::Combine($H, ".local", "bin", "codex.exe"))
}
function Install-CodexCli { return Invoke-RemoteInstaller $CodexInstallUrl @{ CODEX_NON_INTERACTIVE = "1" } }
function Clear-Codex([string]$t) {
  $out = New-Object System.Collections.Generic.List[string]
  foreach ($l in (Split-Lines $t)) {
    if ($l -ceq $CodexLine) { continue }
    if ($l.StartsWith($PrevPrefix, [StringComparison]::Ordinal)) { $l = $l.Substring($PrevPrefix.Length) }
    $out.Add($l)
  }
  return Remove-Block (Join-Lines $out (Get-Newline $t))
}
function Install-Codex {
  $f = [IO.Path]::Combine($CodexDir, "config.toml")
  [void][IO.Directory]::CreateDirectory($CodexDir)
  $orig = Read-Text $f
  $nl = Get-Newline $orig
  $t = Clear-Codex $orig
  Backup $f
  if ([regex]::IsMatch($t, '(?m)^[ \t]*\[model_providers\.fairshare[\].]')) {
    if ($t -cne $orig) { Write-Text $f $t }
    Say ("  Codex: skipped, " + $f + " already has its own [model_providers.fairshare]")
    return
  }
  $out = New-Object System.Collections.Generic.List[string]
  $done = $false
  foreach ($l in (Split-Lines $t)) {
    if (-not $done -and $l -cmatch '^[ \t]*\[') { $out.Add($CodexLine); $done = $true }
    if (-not $done -and $l -cmatch '^[ \t]*model_provider[ \t]*=') { $out.Add($PrevPrefix + $l); continue }
    $out.Add($l)
  }
  if (-not $done) { $out.Add($CodexLine) }
  foreach ($l in @("", $Begin, "[model_providers.fairshare]", 'name = "Team proxy"', ('base_url = "' + $Base + '/v1"'),
      'env_key = "FAIRSHARE_KEY"', 'wire_api = "responses"', "supports_websockets = false", $End)) { $out.Add($l) }
  Write-Text $f (Join-Lines $out $nl)
  Say ("  Codex: " + $f)
}
function Undo-Codex {
  $f = [IO.Path]::Combine($CodexDir, "config.toml")
  $orig = Read-Text $f
  if (-not ($orig.Contains($Begin) -or $orig.Contains("# fairshare"))) { return }
  Backup $f
  Write-Text $f (Clear-Codex $orig)
  Say ("  Codex: removed from " + $f)
}

# ---- Antigravity CLI (agy) ----
function Test-AgyInstalled {
  return (Find-Command "agy") -or
    ([bool]$LocalAppData -and [IO.File]::Exists([IO.Path]::Combine($LocalAppData, "agy", "bin", "agy.exe"))) -or
    [IO.File]::Exists([IO.Path]::Combine($H, ".local", "bin", "agy.exe"))
}
function Install-AgyCli { return Invoke-RemoteInstaller $AgyInstallUrl }
# agy sends a label such as "Gemini 4 Hydrogen (High)" as its base model ID,
# gemini-4-hydrogen. Returns "" for a label it can't map.
function Get-AgyModelId([string]$label) {
  $m = [regex]::Match($label, '^(Gemini .*) \(.*\)$')
  if (-not $m.Success) { return "" }
  return $m.Groups[1].Value.ToLowerInvariant().Replace(" ", "-")
}
# Returns $current if the proxy's model list has it. When $current is empty, or the
# proxy doesn't serve it, returns the first of $AgyDefaults that the proxy serves, or "".
# A list with no models, as from a proxy with no accounts yet, returns $current.
function Select-AgyModel([string]$json, [string]$current) {
  $ids = New-Object 'System.Collections.Generic.HashSet[string]' ([StringComparer]::Ordinal)
  foreach ($m in [regex]::Matches($json, '"id"\s*:\s*"([^"]*)"')) { [void]$ids.Add($m.Groups[1].Value) }
  if ($ids.Count -eq 0) { return $current }
  if ($current) {
    $id = Get-AgyModelId $current
    if (-not $id -or $ids.Contains($id)) { return $current }
    $script:agyUnserved = $current + " (" + $id + ")"
  }
  foreach ($p in $AgyDefaults) { if ($ids.Contains($p[0])) { return $p[1] } }
  return ""
}
function Install-Agy {
  $f = [IO.Path]::Combine($AgyDir, "settings.json")
  [void][IO.Directory]::CreateDirectory($AgyDir)
  $ops = New-Ops
  [void]$ops.Add(@("set", @("modelProvider"), "gemini"))
  [void]$ops.Add(@("delprefix", @("customModelsConfig", "customModels"), "team-"))
  if ($AgyModel) { [void]$ops.Add(@("set", @("model"), $AgyModel)) }
  foreach ($m in ($AgyModels -split " ")) {
    if (-not $m) { continue }
    $e = New-JsonObject
    $e["modelName"] = "gemini-api://" + $m
    $e["label"] = $m + " (team)"
    [void]$ops.Add(@("set", @("customModelsConfig", "customModels", ("team-" + $m)), $e))
  }
  [void]$ops.Add(@("prune", @("customModelsConfig", "customModels")))
  [void]$ops.Add(@("prune", @("customModelsConfig")))
  Backup $f
  Edit-JsonFile $f $ops
  if ($script:agyUnserved) { Say ("  agy: the team proxy doesn't serve the configured model " + $script:agyUnserved) }
  if ($AgyModel) {
    Say ("  agy: " + $f + " (model: " + $AgyModel + ")")
  } else {
    Say ("  agy: " + $f)
    Say "  agy: the team proxy has none of the Gemini models agy knows, so pick one with /model"
  }
  Set-TeamEnv "GOOGLE_GEMINI_BASE_URL" $Base
  Set-TeamEnv "GEMINI_API_KEY" $Key
  Say "  agy: GOOGLE_GEMINI_BASE_URL and GEMINI_API_KEY set for your Windows user"
}
function Undo-Agy {
  $f = [IO.Path]::Combine($AgyDir, "settings.json")
  if (-not (Read-Text $f).Contains('"modelProvider"')) { return }
  $ops = New-Ops
  [void]$ops.Add(@("del", @("modelProvider"), "gemini"))
  [void]$ops.Add(@("delprefix", @("customModelsConfig", "customModels"), "team-"))
  if ($AgyModel) { [void]$ops.Add(@("del", @("model"), $AgyModel)) }
  [void]$ops.Add(@("prune", @("customModelsConfig", "customModels")))
  [void]$ops.Add(@("prune", @("customModelsConfig")))
  Backup $f
  Edit-JsonFile $f $ops
  Say ("  agy: removed from " + $f)
}

# ---- T3 Code ----
# T3 Code's Antigravity picker lists every Gemini model agy offers, and a model the
# proxy doesn't serve fails every request. Returns the models from T3 Code's saved
# list and $AgyDefaults that the proxy's model list doesn't have. A list with no
# models hides none.
function Get-T3Unserved([string]$json) {
  $ids = New-Object 'System.Collections.Generic.HashSet[string]' ([StringComparer]::Ordinal)
  foreach ($m in [regex]::Matches($json, '"id"\s*:\s*"([^"]*)"')) { [void]$ids.Add($m.Groups[1].Value) }
  if ($ids.Count -eq 0) { return @() }
  $all = New-Object 'System.Collections.Generic.SortedSet[string]' ([StringComparer]::Ordinal)
  foreach ($m in [regex]::Matches((Read-Text $T3Cache), '"slug"\s*:\s*"(gemini-[A-Za-z0-9._-]*)"')) { [void]$all.Add($m.Groups[1].Value) }
  foreach ($p in $AgyDefaults) { [void]$all.Add($p[0]) }
  return @($all | Where-Object { -not $ids.Contains($_) })
}
# Hides $add in the picker, and shows again the models the last run hid that the
# proxy serves now. Models hidden in T3 Code's settings stay hidden, unless this
# script hid them too.
function Add-T3HideOps($ops, $add) {
  $drop = @($script:t3OldHide -split " " | Where-Object { $_ })
  [void]$ops.Add(@("hide", $T3Hidden, $drop, @($add)))
  [void]$ops.Add(@("prune", @("providerModelPreferences", "antigravity")))
  [void]$ops.Add(@("prune", @("providerModelPreferences")))
}
# T3 Code ignores agy's settings and the user variables. Its Antigravity provider signs in
# with its own method and key, and adds its own environment variables to agy's. T3 Code
# reloads this file while it runs, and moves the key into its secret store.
# T3 Code keeps Antigravity off until "enabled" is true. This leaves "enabled" alone
# unless $T3On is set.
function Install-T3 {
  $ops = New-Ops
  [void]$ops.Add(@("set", ($T3Agy + "driver"), "antigravity"))
  if ($T3On) { [void]$ops.Add(@("set", ($T3Agy + "enabled"), $true)) }
  [void]$ops.Add(@("set", ($T3Agy + @("config", "authMethod")), "gemini-api-key"))
  [void]$ops.Add(@("set", ($T3Agy + @("config", "apiKey")), $Key))
  [void]$ops.Add(@("setentry", ($T3Agy + "environment"), "GOOGLE_GEMINI_BASE_URL", $Base))
  Add-T3HideOps $ops $script:t3Hide
  Backup $T3File
  Edit-JsonFile $T3File $ops
  $script:t3Done = $true
  Say ("  T3 Code: " + $T3File + " (Antigravity signs in with the team key)")
  if ($T3On) { Say "  T3 Code: turned Antigravity on" }
  if ($script:t3Hide.Count -gt 0) { Say ("  T3 Code: hid the Antigravity models the team proxy doesn't serve: " + ($script:t3Hide -join " ")) }
}
function Undo-T3 {
  $t = Read-Text $T3File
  if (-not $Base -or -not $t.Contains('"gemini-api-key"') -or -not $t.Contains('"' + $Base + '"')) { return }
  $ops = New-Ops
  [void]$ops.Add(@("del", ($T3Agy + @("config", "authMethod")), "gemini-api-key"))
  [void]$ops.Add(@("del", ($T3Agy + @("config", "apiKey"))))
  [void]$ops.Add(@("delentry", ($T3Agy + "environment"), "GOOGLE_GEMINI_BASE_URL", $Base))
  if ($script:t3OldOn -ceq "1") { [void]$ops.Add(@("del", ($T3Agy + "enabled"), $true)) }
  [void]$ops.Add(@("prune", ($T3Agy + "config")))
  Add-T3HideOps $ops @()
  Backup $T3File
  Edit-JsonFile $T3File $ops
  Say ("  T3 Code: removed from " + $T3File)
}

# Sets a user variable and remembers it in the state, with the value it replaced.
function Set-TeamEnv([string]$n, [string]$v) {
  $cur = Get-UserEnv $n
  $was = $State["set." + $n]
  if (-not $State.Contains("prev." + $n) -and $cur -and ($null -eq $was -or $cur -cne $was)) { $State["prev." + $n] = $cur }
  $State["set." + $n] = $v
  Save-State
  Set-UserEnv $n $v
}
function Save-State {
  $lines = New-Object System.Collections.Generic.List[string]
  foreach ($k in @($State.Keys)) { $lines.Add($k + "=" + $State[$k]) }
  [void][IO.Directory]::CreateDirectory($Dir)
  [IO.File]::WriteAllLines($StateFile, $lines.ToArray())
}

function Setup-Agent([string]$Label, [scriptblock]$Check, [string]$ConfigDir, [scriptblock]$InstallCli, [scriptblock]$Configure, [string]$Noun, [string]$Pronoun) {
  if (-not (& $Check)) {
    if ($SkipInstall) {
      if (-not [IO.Directory]::Exists($ConfigDir)) {
        Say ("  " + $Label + ": not found, skipped")
        return
      }
    } else {
      Say ("  " + $Label + ": not found, installing...")
      if ((& $InstallCli) -and (& $Check)) {
        $script:installedAny = $true
      } else {
        Say ("  " + $Label + ": install failed, skipped")
        return
      }
    }
  }
  $script:found = $true
  try { & $Configure } catch {
    $verb = if ($Pronoun -ceq "it") { "was" } else { "were" }
    Say ("  " + $Label + ": could not edit its " + $Noun + " (" + $_.Exception.Message + "), left as " + $Pronoun + " " + $verb)
  }
}

function Invoke-Setup {
  if ($PSVersionTable.PSVersion.Major -ge 6 -and -not $IsWindows -and -not $EnvFile) {
    throw "this script is for Windows. On a Mac or Linux, use setup.sh instead."
  }
  $old = Read-State
  $script:t3OldHide = [string]$old["t3_hidden"]
  # "1" when a run of this script turned Antigravity on in T3 Code, so -Undo turns it off.
  $script:t3OldOn = [string]$old["t3_enabled"]
  $script:t3Hide = @()
  if ($Undo) {
    if ($old["base"]) { $Base = $old["base"] }
    if ($null -ne $old["agy_model"]) { $AgyModel = $old["agy_model"] }
    $oldKey = $old["set.FAIRSHARE_KEY"]
    Say "Removing the team proxy setup:"
    try { Undo-Claude $oldKey } catch { Say ("  Claude Code: could not edit its settings (" + $_.Exception.Message + "), left as they were") }
    try { Undo-Codex } catch { Say ("  Codex: could not edit its config (" + $_.Exception.Message + "), left as it was") }
    try { Undo-Agy } catch { Say ("  agy: could not edit its settings (" + $_.Exception.Message + "), left as they were") }
    try { Undo-T3 } catch { Say ("  T3 Code: could not edit its settings (" + $_.Exception.Message + "), left as they were") }
    foreach ($n in $EnvNames) {
      $was = $old["set." + $n]
      if ($null -eq $was -or (Get-UserEnv $n) -cne $was) { continue }
      if ($old.ContainsKey("prev." + $n)) {
        Set-UserEnv $n $old["prev." + $n]
        Say ("  " + $n + ": put back your previous value")
      } else {
        Set-UserEnv $n $null
        Say ("  " + $n + ": removed")
      }
    }
    if ([IO.File]::Exists($StateFile)) { [IO.File]::Delete($StateFile) }
    if ([IO.Directory]::Exists($Dir) -and @([IO.Directory]::GetFileSystemEntries($Dir)).Count -eq 0) { [IO.Directory]::Delete($Dir) }
    Say ("Done. Close and reopen your terminal app. Backups end in .fairshare-" + $Stamp)
    return
  }

  if (-not $Base) { throw "set FAIRSHARE_URL to the team proxy address" }
  if ($Base -notmatch '^https?://[A-Za-z0-9:/._-]+$') { throw "FAIRSHARE_URL must be an https:// or http:// address" }
  $Base = $Base.TrimEnd("/")
  if ($AgyModel -notmatch '^[A-Za-z0-9 ._()-]*$') { throw "unexpected characters in the agy model name" }
  if ($AgyModels -notmatch '^[A-Za-z0-9 ._:-]*$') { throw "unexpected characters in the agy model list" }

  if (-not $Key) { $Key = $env:FAIRSHARE_KEY }
  if (-not $Key) { $Key = Get-UserEnv "FAIRSHARE_KEY" }
  if (-not $Key) {
    $ss = Read-Host -AsSecureString "Team key (input hidden)"
    $Key = (New-Object System.Net.NetworkCredential("", $ss)).Password
  }
  if (-not $Key) { throw "no key given. Run it with -Key sk-team-..." }
  $Key = $Key.Trim()
  if ($Key -notmatch '^[A-Za-z0-9._-]+$') { throw "that does not look like a team key" }

  $code = 0
  $modelList = ""
  # Windows PowerShell 5.1 may not offer TLS 1.2 by default. PowerShell 7 ignores this.
  try { [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12 } catch { }
  # Any API request checks the key. The model list is the cheapest one, and it
  # tells which of agy's Gemini models the proxy has.
  try {
    $r = Invoke-WebRequest -UseBasicParsing -TimeoutSec 20 -Uri ($Base + "/v1/models") -Headers @{ Authorization = ("Bearer " + $Key) }
    $code = [int]$r.StatusCode
    $modelList = [string]$r.Content
  } catch {
    $resp = $_.Exception.Response
    if ($null -ne $resp) { $code = [int]$resp.StatusCode }
  }
  if ($code -eq 401) { throw "the team proxy did not accept that key" }
  if ($code -ne 200) { throw ("could not reach " + $Base + " (HTTP " + $code + "). Check the address, and that this computer can reach the proxy (VPN or tailnet).") }
  $script:agyUnserved = ""
  $AgyModel = Select-AgyModel $modelList $AgyModel

  # A run without $T3On keeps the record that an earlier run turned Antigravity on.
  $t3NewOn = if ($script:t3OldOn -ceq "1") { "1" } else { "" }
  if ([IO.Directory]::Exists([IO.Path]::GetDirectoryName($T3File))) {
    $script:t3Hide = @(Get-T3Unserved $modelList)
    if ($T3On) { $t3NewOn = "1" }
  }

  $State = [ordered]@{ base = $Base; agy_model = $AgyModel; t3_hidden = ($script:t3Hide -join " "); t3_enabled = $t3NewOn }
  foreach ($n in $EnvNames) {
    foreach ($k in @(("prev." + $n), ("set." + $n))) { if ($old.ContainsKey($k)) { $State[$k] = $old[$k] } }
  }
  Set-TeamEnv "FAIRSHARE_KEY" $Key

  Say ("Setting up the team proxy at " + $Base + ":")
  $script:found = $false
  $script:installedAny = $false
  $script:t3Done = $false
  Setup-Agent "Claude Code" { Test-ClaudeInstalled } $ClaudeDir { Install-ClaudeCli } { Install-Claude } "settings" "they"
  Setup-Agent "Codex" { Test-CodexInstalled } $CodexDir { Install-CodexCli } { Install-Codex } "config" "it"
  Setup-Agent "agy" { Test-AgyInstalled } $AgyDir { Install-AgyCli } { Install-Agy } "settings" "they"
  # T3 Code isn't installed here. It's set up only if it has run on this computer.
  if ([IO.Directory]::Exists([IO.Path]::GetDirectoryName($T3File))) {
    $script:found = $true
    try { Install-T3 } catch { Say ("  T3 Code: could not edit its settings (" + $_.Exception.Message + "), left as they were") }
  }
  if (-not $script:found) {
    if ($SkipInstall) { Say "  No supported agents found. Install one and run this again." }
    else { Say "  No supported agents could be set up. Install one by hand and run this again." }
  } elseif ($script:installedAny) {
    Say "Done. Close and reopen your terminal app, and restart editors such as VS Code, so they get the new tools and variables."
  } else {
    Say "Done. This window is ready. Close and reopen your terminal app, and restart editors such as VS Code, so they get the new variables."
  }
  if ($script:t3Done) {
    $pick = if ($AgyModel) { $AgyModel } else { "a Gemini model the team proxy serves" }
    Say ("In T3 Code, pick " + $pick + " as the Antigravity model.")
    if (-not $T3On) { Say "If Antigravity is off in T3 Code, turn it on in T3 Code's provider settings first." }
  }
  Say ("Backups end in .fairshare-" + $Stamp + ". To undo:")
  Say "  & ([scriptblock]::Create((irm https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/fairshare/setup.ps1))) -Undo"
}

try {
  Invoke-Setup
} catch {
  Write-Host ("fairshare setup: " + $_.Exception.Message) -ForegroundColor Red
  $global:LASTEXITCODE = 1
}
