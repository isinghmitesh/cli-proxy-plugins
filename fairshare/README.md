# Fair Share

Fair Share is a [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) plugin for teams that pool their Claude, Codex and Gemini subscriptions behind one proxy. It gives each teammate their own API key, with limits on how much of the pool that person can use. It runs inside the core, so there is no separate server. It works with the plain core and with EasyCLIProxyAPI, which runs the same core.

Each person has a name and a key. The plugin enforces these limits per person:

- Dollar limits over the last 5 hours and the last 7 days, priced at API list prices from your config, EasyCLIProxyAPI's price table or models.dev. Someone at a limit gets a 429 error that says how long the wait is, such as "Usage frees up in 4h 10m, Fri 25 Dec 02:42 IST."
- A cap on requests running at once.
- A cap on requests started per minute.
- An allowed-models list, written as globs such as `claude-*`.
- A Fable switch and separate Fable dollar limits, so one person can't use up the team's Fable quota. See [Fable](#fable).
- A disabled switch, which keeps the person in the config but refuses their key.

A request over a limit gets an error in the client's own format (Anthropic, OpenAI or Gemini). Budget errors carry `Retry-After` and `X-Should-Retry: false`. Token counting requests are never blocked. Keys listed in the core's own `access.api-keys` are never limited. Fair Share records their requests without a person, so they count in the team's totals and toward no one's limit.

It also serves a usage page where each person sees their spend, admins manage people, and new teammates get one command that points Claude Code, Codex and the Antigravity CLI at the proxy.

## Install

Fair Share runs on Linux (amd64, arm64), macOS on Apple silicon and Windows (amd64, arm64). There is no build for Intel Macs, because there the core crashes on its first call into the plugin. This happened with core 8.1.29 on an Intel Mac runner and with 8.1.31 under Rosetta. The likely cause is that Go keeps a fixed thread-local slot on Intel macOS, which the core and the plugin, both Go programs, would share. Other Go plugins fail there too: the core refuses jshandler 1.2.0's Intel Mac build at its load check. Each release is built on its own platform and tested by loading it into a real CLIProxyAPI core. It needs a core with plugin support. It has been tested with CLIProxyAPI 8.1.25, 8.1.29 and 8.1.31. The Linux builds of the core marked `no-plugin` can't load it.

### From the plugin store

1. Open the core's `config.yaml`. In EasyCLIProxyAPI on a Mac it is `~/Library/Application Support/com.cpa.gui/cpa-core/config.yaml`. On other systems it sits in the `cpa-core` folder of the app's data folder.
2. Turn plugins on and add this repository's registry:

   ```yaml
   plugins:
     enabled: true
     store-sources:
       - "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/registry.json"
   ```

   The core reloads `config.yaml` when it changes.
3. Open the plugin store in the Management Center, find Fair Share and install it. Or install it through the management API:

   ```sh
   curl -X POST http://127.0.0.1:8317/v0/management/plugin-store/fairshare/install \
     -H "Authorization: Bearer <management key>"
   ```

The core downloads the zip for its own platform from the release that `registry.json` lists and checks it against the SHA-256 listed there. It saves the library as `plugins/<os>/<arch>/fairshare-v<version>.<ext>` and enables the plugin. To update after a new release, install it again from the store. On Windows, turn the plugin off first, because the core can't replace a library that is loaded there.

### By hand

1. Download `fairshare_<version>_<os>_<arch>.zip` for your platform and `checksums.txt` from the newest `fairshare-v*` release on the [releases page](https://github.com/isinghmitesh/cli-proxy-plugins/releases). Check the zip with `sha256sum`, `shasum -a 256` or `Get-FileHash`.
2. Unzip `fairshare.so`, `fairshare.dylib` or `fairshare.dll` into the core's `plugins/<os>/<arch>/` folder, for example `plugins/linux/amd64/` or `plugins/windows/amd64/`.
3. In `config.yaml`, set `plugins.enabled: true` and `plugins.configs.fairshare.enabled: true`.

Use one route or the other on a machine, not both. Otherwise the core finds two copies of the plugin.

To remove Fair Share, turn it off in the Management Center or set `plugins.configs.fairshare.enabled: false`, then delete the library. The config block and the usage database stay.

## Managing people

Open the usage page at `/v0/resource/plugins/fairshare/usage` on the proxy, for example `https://proxy.example.com/v0/resource/plugins/fairshare/usage`. The Management Center lists it under Plugins as "Fair Share", with the Fair Share mark. The EasyCLIProxyAPI app lists it too and shows the mark on the plugin's card, but its sidebar shows the same icon for every plugin.

- **Teammates** paste their own key and see their usage against their limits. The page gets their usage from the proxy's model list (`GET /v1/models`), which the core answers only for a key it accepts.
- **Admins** tick "Admin" and paste the management key. "+ Add person" asks for a name, generates a key and shows it with a Copy button. "API key" under a person's name shows that person's key again, for example when they set up another computer. If their key is turned off, the dialog says it won't work until it is on again. "Edit" in a person's row opens a dialog with that person's 5-hour and 7-day dollar limits, max running requests, requests per minute, Fable switch and Fable limits. The dialog can also turn their key off or remove them. "Defaults" opens the same kind of dialog for everyone's defaults.

To go straight to one person's 5-hour, 7-day or Fable limit, click the limit in their row, for example "of $200". The dialog opens with that box selected. Type the amount, then press Save or Enter. Each box shows the team default under it. An empty box puts the person back on the team default, so later changes to the defaults apply to them again. A number gives them their own limit, even one equal to today's default, and 0 means no limit. Cancel, Escape or the close button discards the changes. A click outside the dialog closes it only if nothing was changed. A wrong value is marked under its box, and a failed save keeps the dialog open with what you typed. Removing someone asks for confirmation inside the dialog. If you remove someone and add the name again, that person starts anew, with an empty budget. They don't see the requests from before, and admins still do. The page doesn't refresh while the dialog is open.

Inside the EasyCLIProxyAPI app, the page gets the management key from the app and signs in as admin by itself. In the web Management Center it signs in by itself if you logged in to the panel with "Remember password" on. Without that option the panel keeps the key in memory only and passes nothing to plugin pages, so the page asks for the management key. The panel shows plugin pages in a frame and floats its own buttons over the frame's top corners. Inside a frame, the page leaves 80px at the top for those buttons.

The page opens at now, with a chart of the last 24 hours, one bar for each hour by the clock. For the whole team the big number is the sum of the time shown, and what counts toward everyone's limits stands below it. For one person the big numbers are what counts toward their 5-hour and 7-day limits. The bars are stacked by person, with the requests under them. The bar that isn't over yet is lighter. Hover, tap or use the arrow keys to read a bar and who is in it. Drag across the chart to zoom in. In the people list, admins see a running total for each person on the same dollar scale. Every time on the page shows its full date and time zone on hover, focus or tap, and countdowns go on between reads.

### Refused requests

"Blocked 3x, 4h 10m" beside a limit says how often that dollar limit stopped someone in the last 7 days, and for how long. Agents try again by themselves, so the page counts blocked times, not requests. A time runs from the first refused request until the limit has room again. A refusal less than 15 minutes after that still belongs to it, but only the minutes when the limit was full add to how long. The time also ends when you raise the limit. Hover, tap or focus the number for the requests refused and the last times with their dates.

"Refused 2x" is for everything that isn't a dollar limit: too many requests per minute, too many running, a model the person may not use, Fable turned off, or a disabled key. These are counted apart, because they say nothing about the budget.

The charts mark the same times. A red line above the bars is a time that a dollar limit blocked someone, and a grey one is any other refusal. In the burn-up a person's line is red where the limit shown blocked them. A time in the past has its own numbers, in the total and on each person's card. Teammates see their own only.

Version 0.21.0 is the first that records this. For a time before it, the page says that refused requests weren't recorded yet. If you go back to an older version for a while, that time looks like one without refusals. The plugin doesn't record changes of a limit either.

### Going back in time

The buttons at the top pick how much time shows: 4 hours, 5 hours, a day, a week or a month. The arrows beside them go back and forward by that much, or by one day with Shift held. Shift with the left or right arrow key does the same anywhere on the page. Click the name of the time to pick a date, which becomes the last day shown. "Back to now" returns to the present. The page can go back to the first recorded request. Days, weeks and months are whole days in your time zone. The page always opens at now. It remembers the length you picked, the person, the limit and the unit in the browser's `localStorage`, also after the tab is closed. Signing out removes the person's name.

A time in the past fills the whole page:

- The total, how it compares with the same length of time before it, and what caching saved. The comparison is missing when that earlier time wasn't recorded in full.
- The chart, and the split by person and by model. People you removed keep their names.
- The burn-up, with what the 5-hour or 7-day limit counted at each moment, against today's limits. The cards give each person's highest use and when it was. They say who reached which limit and when, in the view of either limit, and those people come first. In the table each row has the highest use since the row above, for the 7-day limit by the full hour.
- For a month that was recorded in full, admins see how many times over it would have paid for the subscriptions.

The people list and the model prices are about now, so they don't show in the past. Time before the first record is hatched. Teammates have the same control over their own history, and never see anyone else's.

Dollars on the page are what the use would cost at the providers' pay-per-token API prices. The team pays for subscriptions instead, so they aren't money paid. "Caching saved" is what prompt caching took off that price. The page hides it when writing to the cache cost more than reading from it saved.

Under the chart, admins see the same time split by person and by model. "Keys not on the list" are requests by keys that aren't on the people list. People you removed keep their names there. What counts toward the limits leaves both out and names them apart on a line of their own. One person's view shows the split by model only.

"Toward the 7-day limit" and "Last 7 days" are different sums. The limit counts the last 168 hours. "Last 7 days" is today and the 6 days before it by the calendar.

To compare what the team pays with what it uses, set `subscriptions_per_month`, or fill in "Subscriptions ($ a month)" under "Defaults". The page shows how many times over the last 30 days of use would have paid for the subscriptions. That number needs 30 days in which the plugin recorded every key, so until then the panel shows the use so far and the date it counts from.

Current pace is the dollar cost of requests completed in the last 60 minutes, or $0/hr after 15 minutes without spend. The page estimates when each person will reach their 5-hour limit in local time if they keep spending at that rate. The estimate accounts for older requests leaving the rolling window. The status next to a name gives the first limit that person will reach, 5-hour or 7-day, with the time, such as "5h limit around 13:12". It says "OK" when they are on pace to reach neither and are below 80% of both. One hour of activity tells little about nights and days off, so the 7-day projection in the burn-up chart uses the last 24 hours instead.

"4h" and "5h" have a bar for every 10 minutes. Admins can switch "Whole team" to a name, and the whole page shows that person's usage, also in the past. The charts in the people list stay on 24 hours.

The burn-up chart draws one line per person against their own limit, like Best Before's weekly chart. Amber starts at 80% and red at the limit. Fair Share's limits roll, so no line ends at a reset:

- "7d" adds up the spend that the 7-day limit counts now, from zero 7 days ago. The dotted line is an even pace that would spend exactly the limit. After "Now", the dashed line is the rolling 7-day total at the pace of the last 24 hours, with old spend dropping out as it passes 7 days.
- "5h" shows what the 5-hour limit counted at each moment of the last 24 hours, then the next 5 hours at the pace of the last hour.

A dashed line that reaches the limit stops there with a red dot, and the person's card gives the time. For someone already at a limit, the dashed line shows what comes back while they use nothing, and their card says how much is free soon. Past percentages use today's limit, even if the limit was different then. "%" compares people with different limits and leaves out anyone without one. "$" shows everyone, and is the only view when nobody has a limit. Eight people have a color of their own, in the order of the config. After that the colors start again, lighter and with square markers. The lines have names, or initials on phones.

Hover, tap or use the arrow keys to read every line at one moment. Click or press Enter to pin it. Drag across the chart to zoom in, and double-click or press "Reset zoom" to go back. The cards under the chart start with whoever reaches a limit first. On phones they scroll sideways. Click one to bring that person's line forward. "Table" shows the same numbers as text. Teammates see their own line only.

Each person's spending bars are green below 80% of a limit, amber from 80%, and red at the limit. The list fits phones down to 320px wide. The page follows the Management Center's theme. The plugin version shows next to the name at the top of the page.

The page reads usage by itself every 10 minutes. The timer at the top counts down to the next read, and "Updated 14:32" says when the numbers were read. Signing in, "Refresh" and saving a change read at once and start the 10 minutes again. A read that fails is tried again after a minute, and the last numbers stay on the page. The timer says "Refresh due" while a read has to wait:

- The dialog is open.
- Someone uses a chart or an explanation. They are done when they point somewhere else, or after a minute without moving the mouse or pressing a key there.
- The tab is hidden. The page reads when you show it again.

A time in the past is read once, when you go there. The page keeps the last 24 of them until you leave it or save a change.

If the page got the management key from the app or the panel, it keeps the last answer in the browser's local storage, next to that key. Switch to another page and come back within the 10 minutes, and it shows those numbers without reading them again. Older numbers show until the new ones arrive. The stored answer has names, account IDs, limits and use, but no keys. The plugin's config does have keys, so the page never stores it and reads it again each time it opens. "Sign out" on the page removes the stored answer. Logging out of the Management Center doesn't: the page removes it when it next opens and finds no key. A key you typed stays in the tab's session storage until you close the tab or sign out, and its numbers are never stored.

Set `public_url` to the address teammates use to reach the proxy. The usage page doesn't show it. A team installer can read it with a person's key, as described under [Setting up a teammate's agents](#setting-up-a-teammates-agents).

If a reverse proxy in front of the core only lets some paths through, also allow `/v0/resource/plugins/fairshare/usage`. Teammates' usage comes from `/v1/models`, which agents use anyway.

## Fable

Fable models cost the most per token, so Fair Share can limit them on their own. A model counts as Fable if its name contains `claude-fable`, for example `claude-fable-5-2` or `claude-fable-5-2-thinking`. The plugin checks both the model the client asked for and the model the core routes to.

- `fable` turns Fable on or off. It is on unless the config says `false`. A person refused Fable gets a 403 error with the code `fairshare_fable_off`, and their other models still work.
- `fable_limit_5h` and `fable_limit_7d` cap each person's Fable spend in dollars over the last 5 hours and 7 days. A person at a Fable limit gets a 429 error with the code `fairshare_fable_budget_exceeded` for Fable requests only. Other models still work.
- Fable spend also counts toward `limit_5h` and `limit_7d`.

Each setting has a team default and a per-person override, like the other limits. In the usage page, "Defaults" sets the team's Fable switch and Fable limits, and "Edit" sets one person's. The "Fable allowed" box in a person's dialog starts at the team default. Changing it gives the person their own setting. Changing it back to the team default removes their own setting, so they follow later changes to the default again.

To turn Fable on for some people only, untick "Fable allowed" in Defaults, then tick it in each of their dialogs. To give everyone a Fable budget, set the Fable limits in Defaults.

A person's row shows Fable spend under each dollar meter when Fable is on and has a limit or any spend. The bar turns amber from 80% and red at the limit. Under the person's name, "Fable off", "Fable near limit" or "Fable at limit until 14:20" says where they stand. The heading counts the people at a Fable limit. Teammates see their own Fable spend and limits on their page.

## Setting up a teammate's agents

The usage page gives an admin each person's key to send, and no commands. The person enters the key in your team's own installer, or runs one of the commands below with the key and the proxy address filled in. The commands download [setup.sh](setup.sh) or [setup.ps1](setup.ps1) from this repository. Use the tag of the plugin version the proxy runs, for example `fairshare-v0.7.0`. The version shows next to the name at the top of the usage page.

A team installer can look up the rest itself. The `const SCRIPTS = "..."` line in the usage page's source is the address of the scripts for the running version, and `GET /v1/models` with `X-Fairshare-Usage: 1` and the person's key returns `public_url`, `agy_model` and `agy_models` under `setup`. The plugin doesn't serve the scripts itself. Its resource routes need no key, and the plugin store allows only static pages there. The teammate's machine needs to reach `raw.githubusercontent.com`.

On a Mac or Linux, a teammate runs:

```sh
curl -fsSL https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/fairshare-v<version>/fairshare/setup.sh | FAIRSHARE_URL=https://<proxy> FAIRSHARE_KEY=sk-team-... FAIRSHARE_AGY_MODEL='Gemini 4 Hydrogen (High)' FAIRSHARE_AGY_MODELS='claude-opus-5-5' sh
curl -fsSL https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/fairshare/setup.sh | sh -s -- --undo
```

The two `AGY` variables are left out when `agy_model` and `agy_models` are empty. On a Linux machine without curl, `wget -qO- <same URL> | <same variables> sh` does the same. The script checks the key with curl, or with wget when curl is missing.

By default, both [setup.sh](setup.sh) and [setup.ps1](setup.ps1) check whether Claude Code (`claude`), Codex (`codex`) and Antigravity CLI (`agy`) are already installed (`PATH` and standard per-user install locations). Already-installed CLIs are skipped, missing CLIs are installed using each vendor's official installer, and all present agents are configured. To skip installing missing CLIs (configuring only existing installs or config folders), replace `sh` with `sh -s -- --no-install` (`setup.sh`), add `-NoInstall` before the closing quote (`setup.ps1`), or set `FAIRSHARE_NO_INSTALL=1`. If one installer fails, that agent is skipped and setup continues for the rest. `--undo` / `-Undo` removes the proxy configuration and leaves installed agent CLIs alone.

[setup.sh](setup.sh) checks the key against the proxy's `/v1/models`, saves it in `~/.config/fairshare/key` (mode 600), installs missing CLIs (Claude Code from `claude.ai/install.sh` via `bash`, Codex from `chatgpt.com/codex/install.sh` with `CODEX_NON_INTERACTIVE=1`, `agy` from `antigravity.google/cli/install.sh` via `bash`), and configures each agent:

| Agent | What changes |
| --- | --- |
| Claude Code | `~/.claude/settings.json`: `env.ANTHROPIC_BASE_URL` and `env.ANTHROPIC_AUTH_TOKEN`. The file is set to mode 600. |
| Codex | `~/.codex/config.toml`: a `fairshare` model provider that reads the key file, made the default. A previous `model_provider` line is kept as a comment and restored on undo. Codex adds new tables inside the marked block, and a rerun or undo keeps them. |
| Antigravity CLI (`agy`) | `~/.gemini/antigravity-cli/settings.json`: `modelProvider: "gemini"`, a default `model`, and one custom model per `agy_models` entry. `~/.zshrc` or `~/.bashrc` gets `GOOGLE_GEMINI_BASE_URL` and a `GEMINI_API_KEY` read from the key file. Desktop apps don't read those files, so they get `GOOGLE_GEMINI_BASE_URL` (not the key) from `~/.config/environment.d/fairshare.conf` on Linux, after the next login, or from the launchd agent `~/Library/LaunchAgents/fairshare.env.plist` on a Mac, which runs `launchctl setenv` at each login and once during setup. |
| T3 Code | `~/.t3/userdata/settings.json` (or `$T3CODE_HOME/userdata/settings.json`), only if that folder exists: under `providerInstances.antigravity`, `config.authMethod: "gemini-api-key"`, `config.apiKey` set to the key, and a `GOOGLE_GEMINI_BASE_URL` entry in `environment`. Under `providerModelPreferences.antigravity.hiddenModels`, the Gemini models the proxy doesn't serve. With the switch described below, `enabled: true` as well. The file is set to mode 600. |
| rtk and context-mode | Only if the proxy also runs [Pulls Weight](../pullsweight), Claude Code is set up, `rtk` or context-mode is here (context-mode 2 in `~/.context-mode`, earlier versions in `~/.claude/context-mode`), and `sqlite3` 3.38 or newer is installed: `~/.config/pullsweight/local-report.sh`, downloaded from the release of the Pulls Weight version the proxy runs, and a Claude Code Stop hook in `~/.claude/settings.json` that runs it after each turn. It sends what rtk rewrote and what context-mode kept out of context on this computer to Pulls Weight, and writes what each run sent to `~/.config/pullsweight/report.log`. Other Stop hooks stay. |

It copies each file to `<file>.fairshare-<time>` before changing it and leaves everything else in the file alone. Running it again gives the same result. Undo removes only what it added. Installing missing Claude or `agy` CLIs needs `bash` (and Codex's standalone installer needs `tar`); with `--no-install`, the only network requests are the key check and, for the Pulls Weight reporter, its download. The key check also sends an `X-Pulls-Weight-Report: probe` header, which Pulls Weight answers with its version. It edits JSON with `osascript` on macOS, or with `node` or `python3`. Every Mac has `osascript`. A Linux machine with neither `node` nor `python3` gets an error that asks for `python3`, and nothing changes.

On Windows, a teammate pastes this into PowerShell, Command Prompt or Git Bash. It starts Windows PowerShell 5.1, which every Windows 10 and 11 machine has, so it needs nothing installed:

```powershell
powershell -NoProfile -Command "[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor 3072; & ([scriptblock]::Create((irm https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/fairshare-v<version>/fairshare/setup.ps1))) -Url https://<proxy> -Key sk-team-... -AgyModel 'Gemini 4 Hydrogen (High)' -AgyModels 'claude-opus-5-5'"
powershell -NoProfile -Command "[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor 3072; & ([scriptblock]::Create((irm https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/fairshare/setup.ps1))) -Undo"
```

The first part turns on TLS 1.2 (3072), which Windows PowerShell 5.1 may leave off for https downloads. The line has no `$`, `%` or inner double quotes, so neither shell changes it. The `agy` values in single quotes have no quotes of their own, because the plugin's config rejects them. Execution policy doesn't apply, because no script file runs. Inside PowerShell 5.1 or 7 the part after `-Command` also works on its own.

[setup.ps1](setup.ps1) checks `PATH` and standard per-user install locations (`%USERPROFILE%\.local\bin\claude.exe`, `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe`, `%LOCALAPPDATA%\agy\bin\agy.exe`), runs any missing vendor `.ps1` installers (`claude.ai/install.ps1`, `chatgpt.com/codex/install.ps1` with `CODEX_NON_INTERACTIVE=1`, `antigravity.google/cli/install.ps1`) in isolated 64-bit PowerShell child processes, and makes the same changes in `%USERPROFILE%\.claude`, `%USERPROFILE%\.codex`, `%USERPROFILE%\.gemini\antigravity-cli` and `%USERPROFILE%\.t3\userdata`, with three differences:

- The key and the `agy` variables are Windows user environment variables: `FAIRSHARE_KEY`, `GEMINI_API_KEY` and `GOOGLE_GEMINI_BASE_URL`. New terminals get them after the terminal app restarts.
- Codex reads the key from `FAIRSHARE_KEY` (`env_key`), not from a key file.
- If `GEMINI_API_KEY` or `GOOGLE_GEMINI_BASE_URL` already had a value, the script saves it in `%USERPROFILE%\.config\fairshare\setup-state`, and undo puts it back.
- It doesn't install Pulls Weight's reporter for rtk and context-mode, which runs on Mac and Linux only.

It has its own small JSON reader and writer, so it needs nothing installed. For the same input it writes the same bytes as `setup.sh`. It keeps the line endings of `config.toml`.

Neither script restores a JSON value it replaced. Undo removes `model` in `agy`'s settings and `ANTHROPIC_BASE_URL` in Claude's, even if they held something before. It also removes `enabled` in T3 Code's Antigravity provider if a run with the switch below set it, even if Antigravity was on before.

`agy` needs a default model that the pool has. Its own default, `gemini-3.1-pro-preview`, may not be in the pool, and the proxy then answers every request with "unknown provider for model". `agy_model` sets the default to a label from `agy`'s `/model` list, such as `Gemini 4 Hydrogen (High)`. The scripts read the proxy's model list during the key check. `agy` sends a label as its base model ID, `gemini-4-hydrogen` for that one, so the scripts check that the list has it. Pools differ between proxies, and a model the pool doesn't serve fails every request. If `agy_model` is empty, or the list doesn't have its model, they use the first of `Gemini 4 Hydrogen (High)`, `Gemini 4 Neon (High)`, `Gemini 4 Carbon (High)` and `Gemini 3.8 Flash (High)` that it has, and say the configured model isn't served. A label that isn't `Gemini <name> (<level>)`, and any label when the list is empty, is kept as configured. If no default is there either, `agy` keeps its own default and the script says to pick one with `/model`. `agy` only takes labels in `model`, not model IDs or `gemini-api://` addresses. `agy_models` adds pool models such as `claude-opus-5-5` to `agy`, labelled "claude-opus-5-5 (team)". The proxy translates the requests.

T3 Code runs `agy` with its own settings folder, so it ignores `~/.gemini/antigravity-cli/settings.json`. It also removes `GEMINI_API_KEY` from `agy`'s environment, and picks the sign-in method itself, Google sign-in by default. So both scripts also set up T3 Code's Antigravity provider, if T3 Code has run on the computer. They set its sign-in method to "Gemini API key", its API key to the team key, and add `GOOGLE_GEMINI_BASE_URL` to the environment variables T3 Code passes to `agy`. T3 Code reloads the file while it runs, so it needs no restart, and it moves the key into its own secret store, leaving `"••••••"` in the file. The scripts don't pick T3 Code's Antigravity model. They print the model to pick.

T3 Code keeps Antigravity off until `enabled` is `true` in its provider entry, while Claude Code and Codex are on by default. By default the scripts leave `enabled` alone and print how to turn Antigravity on. To turn it on as well, add `--enable-t3-antigravity` (`setup.sh`) or `-EnableT3Antigravity` (`setup.ps1`), or set `FAIRSHARE_ENABLE_T3_ANTIGRAVITY=1`. An installer that wraps these scripts should set the variable, because versions before 0.14.0 exit on an option they don't know but ignore a variable. The scripts save in `setup-state` that they turned it on, and a later run without the switch keeps that record. Undo then removes `enabled`, so T3 Code turns Antigravity off again.

T3 Code's Antigravity picker lists every Gemini model `agy` offers, and a model the pool doesn't have fails every request with "unknown provider for model". So the scripts hide those models in the picker. They take T3 Code's last list of `agy`'s models from `~/.t3/caches/antigravity.json`, add the four models in the `agy_model` fallback list, and hide each one that the proxy's model list doesn't have. If T3 Code hasn't listed `agy`'s models yet, only the fallback models can be hidden, so run the script again after T3 Code has shown the Antigravity picker once. The scripts save the models they hid in `~/.config/fairshare/setup-state`. A later run shows the ones the pool now serves again, and models hidden by hand in T3 Code stay hidden, unless the scripts hid them too. A proxy whose list has no models, as one with no accounts yet, hides none.

Undo removes the sign-in method, the key, the variable and the models the scripts hid, and `enabled` if the scripts set it. T3 Code then goes back to Google sign-in.

## Configuration

The usage page saves through the core's config API (`/v8/management/config/plugins/configs/fairshare`), and the core reloads the plugin within a second or two. You can also edit `plugins.configs.fairshare` in `config.yaml`:

```yaml
plugins:
  configs:
    fairshare:
      enabled: true
      data_file: ~/.config/fairshare/usage.db     # the default
      public_url: https://proxy.example.com
      agy_model: Gemini 4 Hydrogen (High)            # agy's default model, by label
      agy_models: [claude-opus-5-5, gpt-6.1-sol]      # extra pool models offered in agy
      limit_5h: 40          # dollars per person in any 5 hours, 0 = no limit
      limit_7d: 400         # dollars per person in any 7 days, 0 = no limit
      max_concurrent: 0     # requests running at once, 0 = no limit
      rpm: 0                # requests started per minute, 0 = no limit
      subscriptions_per_month: 0 # dollars a month for all subscriptions together, 0 = not set
      fable: true           # Fable models allowed, the default
      fable_limit_5h: 10    # Fable dollars per person in any 5 hours, 0 = no limit
      fable_limit_7d: 60    # Fable dollars per person in any 7 days, 0 = no limit
      users:
        - name: alice
          key: sk-team-...
        - name: bob
          key: sk-team-...
          limit_7d: 800     # overrides the default for bob only
          models: ["claude-*"]
          max_concurrent: 2
          disabled: false
        - name: carol
          key: sk-team-...
          fable: false      # no Fable for carol
        - name: dave
          key: sk-team-...
          fable_limit_7d: 120 # a bigger Fable budget for dave
      prices:               # optional, wins over every other price source
        - {match: "claude-opus*", input: 5, output: 25, cache_read: 0.5, cache_write: 6.25}
      price_sync: true      # download prices from models.dev, the default
      app_prices_db: ""     # EasyCLIProxyAPI's usage.db, "" = the app's usual place, off = skip
```

Keys must be at least 20 characters and unique. `data_file` and `app_prices_db` take an absolute path or one starting with `~/`. On Windows, `~/` is `%USERPROFILE%`. The core rejects a bad config and keeps the previous one active.

`subscriptions_per_month` is what the team pays for all its subscriptions together, in dollars a month. It limits nothing. Only the management response has it, so teammates can't read it.

## Model prices

Limits count dollars at API list prices, in US dollars per million tokens of input, output, cache reads and cache writes. Each model takes its price from the first of these that has it:

1. `prices` in the plugin's config.
2. EasyCLIProxyAPI's own price table, the `model_prices` table in the app's `usage.db`. The plugin opens it read-only when it starts and rereads it every 5 minutes. A row can set some prices and leave the rest to the next source.
3. [models.dev](https://models.dev)'s public price list. The plugin downloads it each time it starts, so after every EasyCLIProxyAPI update, and again once a day. A request for a model with no price brings the next download forward, at most once an hour. The download sends no usage data. The plugin keeps the last download in `models-dev-prices.json` next to `data_file`, so prices survive a restart without a network.
4. The plugin's built-in table, which ends with a catch-all of $1 input and $5 output per million tokens.

Only the model makers' own prices count from models.dev: Anthropic, OpenAI, Google, xAI, DeepSeek, MiniMax, Moonshot AI, Z.ai and Mistral. Resellers listed there charge their own prices. Names match without case. A name also matches without a `provider/` prefix, and without effort suffixes such as `-high` or `-thinking`, so `gemini-4-hydrogen-high` takes the price of `gemini-4-hydrogen`. models.dev's long-context tiers are not used. A missing cache price counts as the input price.

Thinking tokens count at the output price. Claude's cache writes that last an hour cost twice the input price, and those that last 5 minutes take the `cache_write` price. A price with `cache_write: 0` makes both kinds free.

**Since version 0.20.0, Gemini's thinking tokens and Claude's one-hour cache writes count at what they really cost.** Gemini reports thinking apart from the output, and earlier versions didn't count it. They also charged one-hour cache writes at the 5-minute price. So people who use Gemini, or Claude with one-hour caching, reach the same dollar limits sooner than before. Raise their limits if you want them to have as much use as they had. Requests from before the update keep their cost.

EasyCLIProxyAPI keeps `usage.db` in `~/Library/Application Support/com.cpa.gui/usage-records/` on a Mac, `%APPDATA%\com.cpa.gui\usage-records\` on Windows and `~/.local/share/com.cpa.gui/usage-records/` on Linux. To read it the plugin loads the SQLite library that comes with the system: `/usr/lib/libsqlite3.dylib`, `libsqlite3.so.0` or `winsqlite3.dll`. Without the app or the library, prices come from the other sources.

A price applies to requests from then on. Past requests keep the cost they were charged. The admin page lists the models used in the last 7 days, by any key, with their prices and sources, and flags any model on the catch-all price. The list starts closed. Click "Model prices" to open it, and the page remembers your choice in that browser. While it's closed, the heading still names any problem: a model without a price, a failed download or an unreadable app table.

## Endpoints

| Path | Auth | Returns |
| --- | --- | --- |
| `/v0/resource/plugins/fairshare/usage` | none, the page asks for a key | The usage page, the same bytes for every request |
| `GET /v1/models` with `X-Fairshare-Usage: 1` | the person's key, checked by the core | That person's usage as JSON, plus `setup`: `public_url`, `agy_model` and `agy_models` for a team installer. The response has `X-Fairshare-Usage: 1`. Without the request header, or for a key that isn't a Fair Share key, the core's own model list. |
| `GET /v1/models` with `X-Fairshare-Usage: from=<s>&to=<s>` | the person's key, checked by the core | That person's [history](#history) for a window of time |
| `/v0/management/fairshare/history?from=<s>&to=<s>` | management key | Everyone's [history](#history) for a window of time |
| `/v0/management/fairshare/usage` | management key | Everyone's usage, `prices` (the price sources' state and each model used in the last 7 days with its price and source) and the [team-wide fields](#team-wide-fields) |

The usage page is the plugin's only route under `/v0/resource/plugins/`. The core serves those routes without a key, so the CLIProxyAPI plugin store allows only static pages there.

Both usage endpoints include a `series` array in each person's report. It has 31 buckets, oldest first. Each bucket contains `cost` in US dollars before rounding to cents and `requests` as a count. Each bucket spans `bucket_seconds` (600 seconds), excludes its start and includes its end. Buckets sit on 10-minute boundaries of Unix time. The last one ends at `series_end_ms` in Unix milliseconds, the next boundary after the moment of the request, so it is still filling. The series counts the same requests as `spend_5h`. That 5-hour window needs 31 buckets, so the oldest one is partial. Reports in one admin response share the same end time.

Each report also includes `as_of_ms`, the report time in Unix milliseconds, and `costs_15m`, an array of 97 dollar amounts before rounding to cents, oldest first. `requests_15m` holds the request counts for the same 97 buckets. Both count events after `as_of_ms - 86400000` through `as_of_ms` inclusive. Each bucket excludes its start and includes its end. The last bucket ends at the first UTC quarter hour at or after the report time. The first and last buckets together cover 15 minutes. On a quarter hour the first bucket is empty. The page groups both arrays by the viewer's local clock hours, including in time zones such as UTC+5:30 and UTC+5:45. `costs_1h` splits the last 7 days the same way into 169 buckets that end on UTC hours, and adds up to the 7-day spend. `rolling_5h` has 97 dollar amounts, the spend in the 5 hours before the end of each of those quarter hours. Its last value is the current 5-hour spend.

Each report includes `dollars_per_hour`, the current pace in US dollars before rounding to cents. It sums costs after `as_of_ms - 3600000` through `as_of_ms` inclusive. The rate is zero if no paid request finished in the last 15 minutes, if the person is disabled or if either dollar limit blocks them.

Each report includes `fable`, whether the person may use Fable, with `fable_spend_5h`, `fable_limit_5h`, `fable_spend_7d`, `fable_limit_7d`, `fable_requests_5h` and `fable_requests_7d`. Fable spend is in US dollars, rounded to cents, and is part of `spend_5h` and `spend_7d` too. `fable_blocked_until` is the RFC 3339 time when a Fable limit stops blocking the person. The report omits it when neither Fable limit blocks them or Fable is off.

`projected_5h_ms` is the first Unix millisecond when the rolling 5-hour spend would reach `limit_5h` at that rate. Each real cost drops out exactly 5 hours after the request finished. After 5 hours the window holds only projected spend and stays at five times the hourly rate. The report omits this field if the rate is zero, the person has no 5-hour limit or the projected spend stays below the limit.

In the management response, `order` is the person's place in the config, starting at 0. The page picks each person's color by it.

Each report includes `by_model`, the person's `cost_7d` and `requests_7d` for each `model` they used in the last 7 days, highest cost first. `caching_saved_7d` is what prompt caching saved them in those 7 days, in dollars at today's prices. It is cache-read tokens times the input price minus the cache-read price, less cache-write tokens times the cache-write price minus the input price. It is negative when writing to the cache cost more than reading from it saved. Neither field is rounded. Cache writes that last an hour count at twice the input price.

`since_ms` is when the person's first request finished, 0 if there is none. It is absent while the plugin doesn't know. Someone whose name was removed and added again counts from the second time.

`refused` lists what was refused to the person in the last 7 days, as blocks. A block is one stretch of time in which one reason kept them out, however often their agent tried. It has:

- `reason`: `limit_5h`, `limit_7d`, `fable_limit_5h` or `fable_limit_7d` for a dollar limit, and `rpm`, `max_concurrent`, `models`, `fable` or `disabled` for the rest. Someone over two dollar limits is counted under the one that keeps them out longest, and a limit for every model comes before one for Fable.
- `from`, the first refused request, and `until`, when the limit has room again. `until` can be in the future. For a reason that isn't a dollar limit it is the last refused request. Both are Unix seconds.
- `requests`, how many were refused.
- `full`, the times inside the block when the dollar limit was full, as `[from, until]` pairs. It is absent if that is the whole block.

`refused` is absent if there is none. `refused_since`, also in Unix seconds, is when the plugin started to record refusals. It is absent while the plugin doesn't know, and then a missing `refused` says nothing.

### History

`from` and `to` are Unix seconds, at most 32 days apart. A request counts from `from` up to but not including `to`. `to` may be in the future. Buckets after `now` have no cost and no requests, and their `used_5h`, `used_7d` and `most_5h` repeat what the limits count at `now`.

The answer repeats `from` and `to`, and has `now`, `since` (the first request), `refused_since` (as in the usage report) and `step`, the length of a bucket in seconds: 600 for up to 6 hours, 900 for up to 2 days and 3600 beyond that. Buckets start at `from`. `people` has an entry for each person with a request in the window or in the 7 days before it, and for each person who was refused one in the window, with:

- `cost`, `requests`, `caching_saved` and `by_model` for the window.
- `costs_by_step` and `requests_by_step`, one value for each bucket.
- `used_5h` and `used_7d`, what each limit counted at the end of each bucket. `used_7d` is absent without a SQLite library.
- `most_5h`, the most the 5-hour limit counted at any moment inside each bucket.
- `peak_5h` and `peak_7d`, the most each limit counted at any moment of the window, as `[unix seconds, dollars]`. The time is that of the request that brought it there, or `from` if it was highest when the window began. `peak_7d` is absent without a SQLite library.
- `refused`, the blocks that reach into the window, as in the usage report. `from` and `until` can lie outside the window, and `requests` counts the refusals in it.
- `limit_5h` and `limit_7d`, the limits of today. Someone who isn't on the list has `listed: false` and no limits. Requests by keys that aren't on the list have an empty `name`.
- `before`, the cost and requests of the same length of time just before the window. It is absent if that time wasn't recorded in full.

Admins also get `order` for each person, and `before` and `complete_since` for the team. A teammate gets one entry, their own. Without a SQLite library, a window can't start more than 7 days ago.

Errors are JSON with an `error` sentence: HTTP 400 for a bad window, which includes one that starts in the future, and 503 when the database can't be read, while the plugin stops, or when 8 reads by the same person are waiting already. All admins count as one person there. A teammate's error comes with HTTP 200, because the core sets the status of a model list.

### Team-wide fields

The management response has these fields next to `users`. They count requests by every key, including keys that aren't on the people list. A teammate's response never has the team's numbers. Dollar amounts aren't rounded.

| Field | Holds |
| --- | --- |
| `by_model`, `caching_saved_7d` | The same as in a person's report, for every key together |
| `unlisted` | `cost_5h`, `cost_7d`, `requests_7d` and `caching_saved_7d` for requests that belong to nobody in `users`: those by keys that aren't on the people list, and those by people you removed |
| `since_ms` | When the first request by any key finished |
| `former` | Names in the usage database that aren't on the people list any more |
| `rates` | Average token prices over the last 7 days: `from_ms`, `requests`, `new_per_m`, `reread_per_m` and `rereads` |
| `cost_30d`, `cost_30d_from_ms` | The cost of the last 30 days, and when the first request it counts finished |
| `subscriptions_per_month` | The setting, 0 when it isn't set |
| `accounts` | Cost per hour for each account: `complete_since_ms`, `hours_from_ms` and `list` |

`rates` averages today's list prices over the tokens the team used. New tokens are input and cache writes. `new_per_m` is dollars per million new tokens, with the input price for input, the cache-write price for cache writes and twice the input price for those that last an hour. `reread_per_m` is dollars per million cache-read tokens. `rereads` is the number of cache-read tokens for each new token. `requests` is how many requests the averages cover, and `from_ms` is when the first of them finished. A model is left out if its input, cache-read or cache-write price is the catch-all's guess. The response omits `rates` when there are no new tokens.

The plugin reads `cost_30d` from the database at most once a minute. The response omits both 30-day fields if the system has no SQLite library or nobody sent a request in 30 days.

Each entry of `accounts.list` has the core's `id` for an account, its `provider` and `costs_1h`, 168 hourly dollar amounts, oldest first. The first hour starts at `hours_from_ms`. The last is the current UTC hour, which is still filling. Each hour excludes its start and includes its end. Best Before's page reads this to put a dollar value on quota.

`complete_since_ms` is when Fair Share started to record every key. Versions up to 0.17.0 recorded only requests by people on the list, so the totals in this section are too low for any time before it. `cost_30d` is complete 30 days after it. Without a SQLite library it is when the plugin last started.

## How it works

| Hook | What it does |
| --- | --- |
| `frontend_auth` | Accepts team keys. The core records the caller as `fairshare:<name>`. Counts the requests with a disabled key. |
| `request.intercept_before` | Checks limits before the core picks an account, and counts what it refuses. It receives no request body. |
| `request.complete` | Frees the running-request slot. |
| `response.intercept_after` | Answers a model-list request that carries `X-Fairshare-Usage` with the caller's usage. It passes every other response on without decoding it. |
| `usage.handle` | Prices each finished call by any key (see [Model prices](#model-prices)) and adds it to the usage database. |

If the plugin ever errors on a request, the core skips the plugin and lets the request through, so a plugin bug can't block other users.

When the plugin store installs a new version without a restart, the core keeps the old one loaded until it exits. The old version stops reading and downloading prices. It checks keys and limits until the new one has started, and takes over again if the new one fails. In the meantime the core holds back the usage of finished requests and then hands it to the version that runs, so no request is lost. Versions up to 0.18.0 don't stop. After an update from one of them, the old version goes on reading and downloading prices until the core restarts, which does no harm.

The plugin uses the Go standard library plus `gopkg.in/yaml.v3`, and the system's SQLite library when present. It runs one background loop for prices. Its only network connection is the models.dev download, which `price_sync: false` turns off. Teammates' setup commands download the setup scripts from GitHub on their own machines. The usage page loads no external scripts. The C interface follows CLIProxyAPI's `examples/plugin`, ABI version 1.

### Usage history

Fair Share keeps every request in a SQLite database, `usage.db`, and never deletes any. That includes requests by people you later remove and by keys that aren't on the people list. The limits and the page use the last 7 days, which the plugin also holds in memory. `cost_30d` and the history read further back, over a connection of their own, so requests don't wait for them. The `requests` table has one row per request:

| Column | Holds |
|---|---|
| `at` | When the request finished, in Unix milliseconds |
| `person`, `model` | Who sent it and the model that answered. `person` is empty for a key that isn't on the people list. Fair Share never stores the key or a hash of it. |
| `cost` | US dollars, at the price when it finished |
| `input`, `output`, `cache_read`, `cache_write` | Tokens. `input` leaves out both kinds of cache tokens. |
| `cache_write_1h` | The part of `cache_write` that lasts an hour. Null for requests from before 0.20.0. |
| `provider`, `account` | The provider and the core's ID for the account that answered. Both are empty for requests from before 0.17.0. |

The `refusals` table has what was refused. The plugin counts in memory and saves once a minute and when it stops, so an agent that tries again in a loop costs no writes. Each row is up to 5 minutes of one person and one reason:

| Column | Holds |
|---|---|
| `person`, `reason` | Who was refused and why, as in `refused` |
| `at`, `last` | The first and the last refused request in the row, in Unix milliseconds |
| `until` | When the limit has room again, or `last` if the reason isn't a dollar limit |
| `block` | `at` of the first row of the same block |
| `requests` | How many were refused |

If the database can't be written, the counts wait in memory and the plugin tries again every minute. A crash of the core loses the last minute. Without a SQLite library, refusals are kept in memory only, for 7 days and until the plugin stops.

The `marks` table keeps moments in Unix milliseconds. `every_key` is when this database started to get every key's requests. `people` is when the list of people was first saved. `person:<name>` is when that name was last added, 0 for everyone who was on the list then. `refusals` is when this database started to get refused requests.

You can read the database while the core runs. This lists each account's dollars per week, with weeks starting on Monday in UTC:

```sh
sqlite3 -readonly ~/.config/fairshare/usage.db "SELECT date(at / 1000, 'unixepoch', '-6 days', 'weekday 1') AS week, account, round(sum(cost), 2) AS dollars, count(*) AS requests FROM requests GROUP BY week, account ORDER BY week, dollars DESC"
```

To back it up while the core runs, use `sqlite3 ~/.config/fairshare/usage.db ".backup usage-copy.db"`. A plain copy can miss the newest requests, which SQLite first writes to `usage.db-wal`.

Versions before 0.17.0 kept 7 days in `usage.jsonl`. The plugin copies that file into the database when it starts and leaves it in place. A `data_file` that ends in `.jsonl` still works, and the database goes beside it with the ending `.db`. If the database can't take a request, or the system has no SQLite library, the request is added to the `.jsonl` file, and the next start that can open the database copies it over. A damaged database is renamed to `usage.db.unreadable-<number>` and a new one started.

## Building and testing

The plugin is a Go shared library, so building it needs cgo and a C compiler.

```sh
go test ./...
node pagetest.mjs page.go     # the usage page's script against a fake DOM
go build -trimpath -buildmode=c-shared -o fairshare.dylib .   # fairshare.so on Linux, fairshare.dll on Windows

# Load the library into a real core on a spare port and check it over HTTP.
bash scripts/smoke.sh /path/to/cli-proxy-api fairshare.dylib darwin arm64

# Then compare setup.sh with setup.ps1 on the same fixture homes. Needs pwsh and node.
# smoke.sh serves this checkout's scripts locally in place of GitHub.
bash scripts/smoke.sh /path/to/cli-proxy-api fairshare.dylib darwin arm64 bash setuptest/parity.sh
```

[The build workflow](../.github/workflows/fairshare.yml) runs all of this on every push. On Windows it also runs `setup.ps1` for real in Windows PowerShell 5.1 and PowerShell 7 ([setuptest/windows.ps1](setuptest/windows.ps1)). Pushing a tag such as `fairshare-v1.2.3` publishes a release with one zip per platform and `checksums.txt`, then adds that version to the repository's `registry.json`, which is what the plugin store installs from.

## License

MIT. See [LICENSE](LICENSE).
