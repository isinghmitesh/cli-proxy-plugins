# Best Before

Best Before is a [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) plugin for a pool of Claude and Codex subscriptions. It decides which account a new session gets: the one whose weekly quota resets soonest. Quota left on an account is lost when its week resets, so that account should be used first. The 5-hour window breaks ties and holds back accounts close to their limit. Banked limit resets count too: an account whose reset is about to expire is used up first, so the reset refills as much as it can.

Running sessions keep their account. The core's session affinity stays in charge of existing sessions, and the core asks the plugin only when a session needs an account: its first request, or when the core replaces its binding because the account can no longer serve it.

It works with the plain core and with EasyCLIProxyAPI, which runs the same core.

Best Before was called Resets Next through version 0.5.0. Its ID was `resetfirst` through version 0.6.0 and is `bestbefore` from 0.7.0. A core that runs `resetfirst` needs the steps in [Moving from resetfirst](#moving-from-resetfirst).

## How it ranks

When a session needs an account, the plugin ranks the accounts the core offers for the requested model:

1. Accounts at or over 90% of their 5-hour window, or 98% of their weekly window, are held back. So is an account whose provider refused requests in a window that hasn't reset yet.
2. The remaining accounts are sorted by deadline, soonest first. The deadline is the weekly reset, or the time to have the week used up for a [banked reset](#banked-resets), if that is sooner.
3. Deadlines within 12 hours of the first account in a group count as a tie. The tie goes to the account whose 5-hour window resets first. An account with no 5-hour window running goes last in its tie group, so a fresh window isn't opened while another account has one running.
4. Accounts with no reading from either source come next, highest core priority first. Best Before doesn't read quota for providers such as Antigravity, MiniMax and xAI.
5. Held-back accounts come last, the one that frees up first at the front.

A window whose reset time has passed counts as empty, with no window running.

For example, take two Claude accounts on Dec 19 at 20:15. One is at 4% of its week, which resets Dec 26, and 4% of its 5-hour window. The other is at 40% of its week, which resets Dec 21, and 99% of its 5-hour window, which resets at 00:10. New sessions go to the first account. From 00:10, the second account's 5-hour window is over, and its sooner weekly reset puts it first.

If no offered account has quota data, or the last quota read is too old, the plugin leaves the choice to the core's own routing strategy.

## Banked resets

Claude and Codex sometimes give an account a limit reset to use later. It refills the account once and is lost when it expires. The two providers refill differently:

- Claude refills the week but [keeps the weekly reset day](https://support.claude.com/en/articles/17007452-what-is-a-limit-reset). What the reset gives back has to be used before that day.
- Codex [starts a new week](https://help.openai.com/en/articles/20001498-how-resets-work-in-codex). The reset gains the time the old week had left.

Both add the most when the week is already used up. The timing is built in and has no settings. It assumes a full week of quota takes at least 48 hours to use. Accounts measured in December 2026 needed 6 to 8 full 5-hour windows, and the 90% gate stretches that to about 48 hours.

| | A reset used now adds, as a share of a week | Use the week up by |
| --- | --- | --- |
| Claude | what 48 hours of full use could still burn before the weekly reset, minus the unused quota that could be burned in that time | the reset's expiry, or 48 hours before the weekly reset if that is sooner |
| Codex | the share of the week that is left, minus the unused quota that could be burned in that time | the reset's expiry |

A reset belongs to the running week when it expires before that week's reset or less than 48 hours after it. The "use up by" time then becomes the account's deadline in the order, so new sessions go there sooner. A reset that couldn't add 10% of a week even at full speed doesn't move the account.

Any other reset is saved. The account goes at its normal pace until the last week with room to use the reset, and then the same rule applies. With two resets, that means the first sets the pace now and the second waits for its week. When two resets fall in one week, the first deadline leaves 48 hours for the second.

Resets that refill only one model or only the 5-hour window, such as Claude's Fable reset, are listed on the status page but don't change the order.

### When a reset is due

Once an account's week is used up, meaning at `gate_7d`, these rules say when to use its reset:

- A reset that expires before the weekly reset is due at once. Waiting never makes it add more.
- One that is still good after the weekly reset is due at once or kept for the next week, whichever adds more. For example, a Codex account is used up 10 hours before its weekly reset, and its banked reset is good for 6 days. Now that would add 6% of a week. Once the next week is used up it can add about 29%, so it is kept.
- One that is still good more than a week after the weekly reset is also kept until every other account of that provider is used up and has no reset that expires sooner. One the plugin hasn't read yet may still have quota.
- With several resets on one account, the first goes sooner, because each later one needs a week's quota used up before its own turn.

A reset for one model is due when that model's weekly limit is used up, unless the weekly reset is near. To compare this week with the next, the plugin takes a week's quota to last five days.

Best Before doesn't use a reset itself unless you turn on [`auto_use_resets`](#using-resets-automatically), because that can't be undone. The status page says when one is due. On Claude, open Settings, Usage on claude.ai and press Reset for free. On Codex, enter `/usage` in the CLI and pick Redeem reset.

### Using resets automatically

With `auto_use_resets: true`, Best Before uses each reset as soon as it is due. It is off by default. A reset that is still there 10 minutes before it expires is used then:

- Claude resets are used whatever the week looks like, because the weekly reset day stays and nothing is lost. That includes resets for one model or the 5-hour window. A reset that Claude allows only at a limit is used only if the account is at one.
- A Codex reset is used only if it adds more quota than it loses. For example, an account at 10% with its weekly reset 2 days away would swap the unused 90%, and the full week it gets in 2 days, for one full week now. That loses about 61% of a week, so the reset is left to expire. An account at 100% with 5 days left gains about 71% of a week.

Before each try the plugin reads the account's quota and resets again, so it doesn't use a reset someone already used by hand. If a try fails, it tries the same reset again after 1 minute, then 2, 4 and so on up to an hour, and every minute in the last 10. In those 10 minutes, a reset that is held back is checked again once the account's reading is 3 minutes old. Every try for one reset sends the same request ID, also after a restart or from another core with the same account, so the provider can tell a repeat from a second request. After a reset is used, the plugin clears the account's cooldown in the core, so the account gets sessions again.

A provider can go on reporting the old use for a while after a reset. So for 6 hours after one, whoever used it, the plugin uses no other reset of that account unless it's about to expire. The same goes for the first 6 hours of a week.

The status page says when each reset will be used, what holds it up, and what became of the last 20 since the plugin started. A reset is still lost if the core is down or offline from when it is due until it expires. The plugin can't use resets of disabled accounts.

## What it needs

- A core with plugin schema 14 or newer, which added the session binding advisor. It has been tested with CLIProxyAPI 8.1.31 and 8.1.36.
- `routing.session-affinity: true` in `config.yaml`. Without session affinity the core never asks the plugin.
- The management key. The core tells the plugin only the account IDs, so the plugin reads each account's quota from the core's `/v0/management/auth-files` route and its routing settings from `/v0/management/config`, about every 30 seconds.

The core keeps the rate-limit headers on each OAuth account's last proxied response. Best Before reads `anthropic-ratelimit-unified-5h-*` and `-7d-*` for Claude and `x-codex-primary-*` and `x-codex-secondary-*` for Codex. If a reading is missing or old, the plugin asks the core to check the provider's usage endpoint. This also covers accounts that haven't served a request since the core started. The plugin skips disabled accounts and API keys for these checks. Headers don't mention banked resets, so each account is also checked for those every 30 minutes, or right after its weekly use drops.

The plugin runs on the same platforms as Fair Share: Linux (amd64, arm64), macOS on Apple silicon and Windows (amd64, arm64).

## Install

### From the plugin store

1. Open the core's `config.yaml`. In EasyCLIProxyAPI on a Mac it is `~/Library/Application Support/com.cpa.gui/cpa-core/config.yaml`.
2. Turn plugins on and add this repository's registry:

   ```yaml
   plugins:
     enabled: true
     store-sources:
       - "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/registry.json"
   ```

3. Open the plugin store in the Management Center, find Best Before and install it.
4. Give it the management key, as the next section shows.

### By hand

1. Download `bestbefore_<version>_<os>_<arch>.zip` for your platform and `checksums.txt` from the newest `bestbefore-v*` release on the [releases page](https://github.com/isinghmitesh/cli-proxy-plugins/releases).
2. Unzip `bestbefore.so`, `bestbefore.dylib` or `bestbefore.dll` into the core's `plugins/<os>/<arch>/` folder.
3. In `config.yaml`, set `plugins.enabled: true` and add the config block below.

### Moving from resetfirst

Version 0.7.0 changed the plugin's ID from `resetfirst` to `bestbefore`. The core treats `bestbefore` as a new plugin, and the plugin store no longer lists `resetfirst`. To move a core over:

1. Copy any settings in `plugins.configs.resetfirst` other than `enabled` and `store`, such as `management_key_file`.
2. Remove the old plugin first, so only one copy picks accounts: `DELETE /v0/management/plugins/resetfirst` with the management key. The core unloads it and deletes its library and its config block.
3. Keep the history by moving the old data folder: `mv ~/.config/resetfirst ~/.config/bestbefore`. If `management_key_file` pointed into that folder, change its path to match.
4. Install Best Before from the plugin store, then add the settings from step 1 under `plugins.configs.bestbefore`.

New sessions go to the core's own routing between steps 2 and 4. Running sessions keep their account.

### Updating from 0.11.0 or older

The core installs an update without a restart and keeps the old version loaded. Versions up to 0.11.0 don't stop then. Each one goes on checking every account with its provider beside the new version, which can bring rate limits.

After you update from one of them, turn Best Before off and on again once on the Management Center's Plugins page, or restart the core. Turning it off stops every old version that is still loaded. While it is off, new sessions go to the core's own routing and running sessions keep their account. Later versions stop by themselves when the core replaces them.

## Configuration

```yaml
routing:
  session-affinity: true
plugins:
  configs:
    bestbefore:
      enabled: true
      management_key_file: "~/.config/bestbefore/management-key"
```

| Field | Default | Meaning |
| --- | --- | --- |
| `management_key_file` | | File holding the management key, readable only by you (mode 600). The plugin rereads it on every poll, so a new key takes effect without a reload. |
| `management_key` | | The key itself, if you'd rather not use a file. It wins over the file. |
| `management_url` | `http://127.0.0.1:8317` | The core's own address. Plain `http` is allowed only for this machine, because every poll sends the key. |
| `refresh_seconds` | 30 | How often the plugin reads the core's account list, headers and routing settings, in seconds. Set 5 to 3600. |
| `usage_refresh_seconds` | 600 | Check the provider when a window has no reading or its reading reaches this age. Set 60 to 86400 seconds, or 0 to use headers only. With 0 the plugin can't see banked resets, and Refresh on the status page checks nothing. |
| `gate_5h` | 90 | Percent of the 5-hour window at which an account takes no new sessions. |
| `gate_7d` | 98 | The same for the weekly window. |
| `tie_hours` | 12 | Weekly resets this close together count as a tie. 0 turns ties off. |
| `history_file` | `~/.config/bestbefore/history.db` | The SQLite database that keeps each account's quota use and each routing decision for good. The status page can go back to any day in it. See [Quota history](#quota-history). An absolute path, or one that starts with `~/`. |
| `auto_use_resets` | false | Use each banked reset when it is due, and at the latest in the last 10 minutes before it expires. See [Using resets automatically](#using-resets-automatically). It needs provider checks, so `usage_refresh_seconds` can't be 0. |

If the plugin has no key, or the key is refused, it leaves every new session to the core and the status page shows the error.

## Status page

Open Best Before in the Management Center. The page uses the management key you saved with "Remember password" or asks you to sign in. It shows times in your local time zone. Point at a countdown or a time, tap it or move the keyboard focus to it, and a tooltip gives the full date, the clock time, the time zone and what happens then. "About" in front of it marks an estimate.

The page reads the plugin's latest numbers every 10 minutes, and a timer at the top counts down to the next read. When a reset, a gate, a switch or the next check of a failed account comes sooner, it reads just after that, once a minute at most. Between reads the countdowns go on by the plugin's clock. The page reads only while its tab is visible, so a read that comes due in a hidden tab waits until you return. After a failed read, or while the plugin can't read the account list, it tries again in a minute. The charts then say "As of" and the time of their numbers instead of "Now". None of these reads asks a provider for anything. The plugin checks the providers on its own schedule, set by `usage_refresh_seconds`.

The cards under the weekly chart are faster. While the page is visible and shows now, it reads each account's use and pace every 10 seconds and writes them into the cards, also while you point at one. The line beside "Order for new sessions" says how old these rates are. The plugin works them out from the readings it has in memory, so this asks no provider for anything either. The charts and the rest of the page wait for the next full read. A rate can stay the same for minutes, because it's an average over up to 24 hours and providers report whole percents.

If you leave the page and come back within 10 minutes, it shows its last read and the countdown goes on. For this it keeps a copy in the browser, with account names and numbers but no keys. The copy is in local storage if your key comes from the Management Center, and in session storage if you typed the key into the page. The page removes it when it finds no key or the proxy refuses the key. Logging out of the Management Center doesn't remove it by itself: that happens when the page next opens and finds no key.

Refresh asks the plugin to check the providers now. The plugin checks each account whose newest reading is more than a minute old, one at a time with 2 seconds between them. The timer shows how many accounts are left, and the page draws each result as it comes in. It does the same when you open it right after the plugin started, such as after an update, because the plugin then checks every account once. An account whose last check failed keeps its retry time. The button is locked during the checks and for a minute after the last read, and counts down until it unlocks.

Day, Week and Month at the top set how much time the page shows. At now, Week has the last 7 days and the next 7, Day has 24 hours each way, and Month has the last 30 days and the next 7. The page remembers which one you picked and always opens at now.

The arrows beside them go back and forward by a day, a week or a month, and by one day with Shift held. Shift with the left or right arrow key does the same anywhere on the page. Click the name of the time to pick a date, which becomes the last day shown. "Back to now" returns to the live page. You can go back to the first reading in the [history database](#quota-history).

A time in the past covers whole days in your time zone, and everything on the page is about that time. Weekly use draws what was measured, with a purple bar at each reset for the quota that expired. In a month these bars are faint until you pick an account or point at its card. The cards under it say how high each account went and how much of its weeks expired. Below are the weeks that ended in that time, where new sessions went, and a card for each account with its weekly use and 5-hour windows. All charts on the page share one crosshair and one zoom. For a month, the 5-hour chart shows the highest use in each 6 hours. An account you removed from the core is listed under its ID, as no longer in the pool. A stretch without readings is a gap, and hatched. The gates drawn are today's, because the plugin doesn't record earlier settings.

The page keeps its explanations behind eye buttons beside each heading, account and projected switch. Hover, focus or tap one to read what that part means.

Each account's status is green, amber, red or purple, with an icon and a label. Green is on track. Amber means a window is within 10 points of its gate or on pace to reach the gate before it resets. Red means the account is held back, so new sessions go elsewhere. Purple means the account is on pace to leave more than 10% of its week unused. It is solid when the reset is less than a day away. Purple always means quota that will expire or has expired. A week less than a day old is too early to call slow, so its status is "New week". An account that is held back or cooling down while its quota expires shows both labels.

- Weekly use, at the top, draws every subscription as one line in its own color. The solid part is measured. The dashed part is where use is heading at the current pace, and it ends at the weekly reset, so the gap above that point is quota that goes unused. A bar from there up to the gate marks an account that loses more than 10%, in purple. Point at an account's card or pick it to see the likely range of its forecast as a shaded band. See [How sure the forecast is](#how-sure-the-forecast-is). The line stays after its week has ended. It's dotted from a reading that is more than two checks old, because nothing newer is known. A strip under the chart shows each account's status over the same days, and it's taller the closer the account was to a gate. Hover or tap the chart for every account's use at that moment and for what held it back, and click or press Enter to pin it. The cards under the chart run left to right in the order accounts get new sessions, numbered from 1 for each provider. A disabled account comes last, without a number. When the cards don't fit, they scroll sideways, and a button counts the ones past the edge. Accounts that lose quota within a day are purple, and the button turns purple when it hides one. Each card shows the share that will expire, the time left, the pace that would finish the week and the pace now, per hour in the week's last day and per day before that. Pick a card to bring its line forward, hold Shift, Command or Control to pick several, or use its arrow to jump to the account's details below. Colors follow the account, not its place in the order. The first eight accounts with a weekly reading, by provider, then priority, then ID, each have one that stays apart without color vision. Later accounts have the same colors with a dashed line.
- Expired unused has a bar for each week that ended, solid for the quota used and hatched for the part that expired. The first bar sums up all of them. "At most" means the last reading was more than 6 hours before the reset. Until the first week ends, it says when counting started. See [Expired quota](#expired-quota).
- Dollars next to expiring quota need [Fair Share](../fairshare) 0.18.0 or newer on the same proxy. The page divides what Fair Share recorded for the account this week by the points of weekly quota it used in the same time. It shows dollars once that covers at least 5 points, and prices past weeks at this week's rate. They are API prices, not money lost.
- Banked resets, shown when an account has any, has a row for each one on a shared time axis. The solid bar runs to the best time to use the reset, and the faint part to its expiry. The label says what to do: use it now, use up the week first, save it for a later week, or that there is little to gain. With `auto_use_resets` on, the row also says when the plugin will use it. The small bar shows how much of a week the reset adds now and at best. Weekly use marks each expiry on the account's strip, and the account's own chart marks the best time.
- The next-session cards name the next account for each provider, with the reason behind an eye button. When a reset or a gate would change the choice, the card estimates when and names the next account. This assumes the requested model can use all available accounts.
- Routing shows whether session affinity is on, which accounts the last new sessions went to, and how many of them Best Before picked. When it leaves the choice to the core, it isn't told which account got the session, so those have a gray part of their own. When session affinity is off, the core never asks Best Before.
- Each account has a card in routing order, with its status, core tier and the reason it's held back. One chart shows this week's use against an even pace, the gates and the projection to the reset, with its likely range as a shaded band. After a week has ended, it shows that week until the next one starts. Another shows the 5-hour windows over the last 24 hours, with a red dot where the current one will reach its gate. These charts have the same axis on every card, and hovering or zooming one does the same to the others, so you can compare accounts at one moment. A reading more than two checks old says its age beside the number. Lines turn amber 10 points below a gate and red at it. The eye beside each account's name says where its readings came from and how old they are, and a failed provider check shows the error and retry time. Disabled accounts and accounts cooling down have cards too.
- Other providers lists accounts that use the core's tiers. Recent choices shows the last 40 answers to the core and the reason for each one. Choices from before the plugin last started have no reason, because the database doesn't keep it.

Drag across any chart to zoom into that stretch of time. Double-click the chart or press Reset zoom to see the whole range again. On a focused chart, the left and right arrow keys move the crosshair, Page Up and Page Down move it by a day, + zooms in around it, - zooms out and 0 resets. Screen readers hear the values as it moves. Every chart has a Table button with the same numbers, on round hours and at each peak, gate and reset. A pin, a zoom, a picked account and a table stay through each refresh, and a new result waits while the pointer or keyboard is on a chart or an explanation is open, for two minutes at most.

The page estimates weekly use at reset from use over the last 24 hours. In a week's last day it looks back over as much time as is left, and at least an hour, so a late push shows up. It doesn't look at the last few minutes alone, because providers report whole percents. When the week is younger than that span or the history covers less than half of it, the estimate uses average use since the week began, as it always does for the 5-hour window. After a used reset, the week counts as beginning at the refill. An estimate needs a reset time and at least an hour of a weekly window or five minutes of a 5-hour window, and until then the charts draw only what was measured. To predict a switch, the plugin ranks the accounts again at each known reset, each banked reset's expiry and each estimated gate crossing. It doesn't predict when a new window will start after a reset.

`GET /v0/management/bestbefore/ranking` requires the management key. Each window can include `source`, `observed_at`, `pace_per_hour`, `gate_at` and `projected_unused_percent`. A weekly window also has `projected_unused_low_percent` and `projected_unused_high_percent`, the [range around that forecast](#how-sure-the-forecast-is), once enough weeks have ended. The provider's `projected_switch` gives the time, cause and destination when the plugin can predict a change. A failed check adds `usage_error` and `retry_at` to that account. An account with banked resets has `resets`, each with `expires_at`, an `action` (`use`, `burn`, `save`, `low` or `scoped`), `use_by`, `worth_percent` and `best_worth_percent`. With `auto_use_resets` on, `auto_at` is when the plugin starts trying to use it before it expires, and `auto_if` is a condition for that (`gain` or `limit`). `auto_early` is true when the plugin can use it sooner, once the limit it refills is used up, and `auto_note` says why the last try didn't use it. `auto_results` lists what became of the last ones, each with an `outcome` of `used`, `unsure` or `lost` and the reason in `note`. `use_up_by` is the deadline a reset gives the account in the order. Each account's `history` holds up to 7 days of `[unix seconds, weekly %, 5-hour %]` readings: one per 10 minutes for the last day and one per half hour before that. They come from the [history database](#quota-history), which has more. `history_since` is the first reading in it, in Unix seconds, and `history_error` says why it couldn't be read or written. `expired` lists the [quota that expired unused](#expired-quota).

`GET /v0/management/bestbefore/rates` has only what the page's cards need every 10 seconds: `now`, and in `accounts` the `week` and `five_hour` windows of each account by its ID, with the same fields as in the ranking. It never makes the plugin check a provider.

`POST /v0/management/bestbefore/refresh` gives the ranking's answer at once and has the plugin check quota with the providers. It covers each account whose newest reading is more than a minute old, so calling it more often makes no extra requests. `checking` in both answers is the number of accounts that still wait for such a check, or for their first one since the plugin started. It is left out when there are none, and when the plugin can't check because `usage_refresh_seconds` is 0 or the account list is stale or can't be read. Checks a click asked for that haven't run after 2 minutes are dropped.

`GET /v0/management/bestbefore/history?from=<unix seconds>&to=<unix seconds>` gives any stretch of up to 32 days from the history database, with the management key. It has these parts:

- `from` and `to` repeat the question. `since` is the first reading ever, and `rules` has today's gates.
- `accounts` lists everyone with a reading in that time, with `listed` false for an account the core no longer has. Each has `samples` of `[unix seconds, weekly %, 5-hour %]`, `since` for its first reading, and the resets in that time in `week_resets` and `short_resets`. A row of two nulls marks a stretch without readings.
- `step` is how far apart samples can be, in seconds: 0 for every sample up to two days, 1800 up to 8 days and 3600 beyond. Thinning keeps both sides of every reset, every gap and every arrival at a gate, so no peak and no time at a gate is lost.
- `weeks` has the weeks that ended in that time, with the fields of [`expired`](#expired-quota).
- `sessions` counts the stored choices: `total`, `core` for the ones left to the core, and `accounts` with a `count` each.

An error is JSON with an `error` sentence: HTTP 400 for bad values, and 503 when the database can't be read. The plugin reads on a connection of its own, so a long read holds up neither the core nor the quota reads.

## Limits

- Activity outside the proxy, such as use on claude.ai or in the Codex app, can appear on the next provider check or proxied response. Until then the numbers can lag. Refresh on the status page brings the next check forward. If provider checks are off or the core lacks `api-call`, new readings come only from proxied responses.
- Forecasts assume the same pace of use. The weekly one has a [range](#how-sure-the-forecast-is), and the others don't. A burst of requests, a change in available accounts or a model restriction can change the order.
- The provider fields for banked resets aren't documented. If a provider renames them, the resets disappear from the page and the order goes back to weekly resets. Quota readings don't depend on them.
- The requests that use a reset aren't documented either. They follow the Codex CLI's source and EasyCLIProxyAPI's reset button. If a provider changes them, `auto_use_resets` stops working and the status page shows the error.
- New sessions all go to the top account until it crosses a gate. That fills one account before the next, which is the point, but a burst of new sessions lands on one account.
- If the last successful account list read is older than three `refresh_seconds` intervals and at least 2 minutes old, the plugin leaves new sessions to the core. This check applies to the account list, not each window's age.
- The core asks the plugin only when more than one account could serve the session. Token counting requests don't ask.

## How it works

The plugin registers a session binding advisor (plugin schema 14). The core calls it with `scheduler.pick` when it creates or replaces a session binding, and passes the IDs, providers and priorities of every available account across all priority tiers. The plugin returns one ID, and the core binds the session to it. The plugin can't move an existing binding.

A background loop reads `/v0/management/auth-files` and `/v0/management/config` every `refresh_seconds`, or every 10 seconds while a status page is open if that is sooner. The core answers both from memory. Answering the core uses the last read and makes no network call.

A separate worker asks the core to fetch usage through [the upstream management route](https://github.com/router-for-me/CLIProxyAPI/blob/main/internal/api/server_management.go) `POST /v0/management/api-call`. The worker sends `auth_index` and a `$TOKEN$` placeholder. The core fills in the account's token and calls the Claude or Codex usage endpoint. Claude's answer includes banked resets. Codex's has only their number, so an account with any gets a second request for the expiry dates. The worker waits two seconds between accounts and at least `usage_refresh_seconds` between checks of the same account, unless someone presses Refresh on the status page. It keeps the newer reading for each window, so one account can show two sources.

A failed request, including HTTP 404 or an unreadable response, leaves existing readings intact. The worker doubles that account's retry delay after each failure up to an hour, or the configured interval if longer. If the provider answered HTTP 429 with a `Retry-After` header, the account waits at least that long, up to a day. Header reads continue while the worker waits.

The loop and the worker stop when the core shuts the plugin down or replaces it with another version. The plugin then saves the history it still has in memory. If the other version doesn't load, the core goes back to this one, which starts again with the readings and retry times it had.

The poller records each account's use at every read. The charts use 7 days of it, held in memory. There a read in the same 10 minutes as the last sample replaces it, and readings older than a day thin out to the last one in each half hour. The [history database](#quota-history) gets the first read in every 10 minutes and every read where the use changed. A separate worker writes them, so a slow disk delays neither the answers to the core nor the next read. If a write fails, the samples wait in memory for the next one. At startup the plugin loads the last 7 days.

The plugin uses the Go standard library plus `gopkg.in/yaml.v3`. It connects only to `management_url`. The status page loads nothing from other sites. Its design began in [design/mockups](../design/mockups), where `bestbefore-status.html` draws an earlier version from sample data. The C interface follows CLIProxyAPI's `examples/plugin`, ABI version 1.

### Quota history

Best Before keeps every sample and every routing decision in a SQLite database, `history.db`, and never deletes any. That includes accounts you later remove from the core. The `samples` table has these columns:

| Column | Holds |
|---|---|
| `account` | The core's ID for the account |
| `at` | When the plugin read it, in Unix seconds |
| `week`, `short` | Percent used in the weekly and 5-hour windows, or null when the provider didn't report the window |
| `week_resets_at`, `short_resets_at` | When each window resets, in Unix seconds. Null when no window is running, and for samples from before 0.10.0. |
| `week_read_at` | When the provider reported the weekly use, in Unix seconds. It can be long before `at`, because the plugin goes on recording the last known use while an account is disabled or its checks fail. Null in rows from older versions. |

You can read it while the core runs. This lists the highest use each account reached before each weekly reset:

```sh
sqlite3 -readonly ~/.config/bestbefore/history.db "SELECT account, date(week_resets_at, 'unixepoch') AS resets, max(week) AS percent_used FROM samples WHERE week_resets_at IS NOT NULL GROUP BY account, resets ORDER BY resets, account"
```

The `decisions` table has a row for each time the core asked which account a session should get. The status page counts them for a time in the past, and the plugin loads the newest 40 when it starts. It has an index on `at` and `picked`.

| Column | Holds |
|---|---|
| `at` | When the core asked, in Unix seconds |
| `provider` | The picked account's provider, or the providers of the offered accounts when Best Before left the choice to the core |
| `picked` | The account Best Before picked. Null when it left the choice to the core. |
| `core_pick` | The account the core would have picked on its own. Null when that can't be known. |
| `week`, `week_resets_at` | The picked account's weekly use in percent and its weekly reset in Unix seconds, at that moment |
| `candidates`, `priorities` | The IDs of the accounts the core offered and their priorities, as JSON arrays. The core sorts them by ID. |
| `strategy` | The core's routing strategy when the plugin last read it. Null when it couldn't be read. |

The core doesn't say which account it would have picked. With `fill-first` that is the first offered account with the highest priority, so the plugin fills in `core_pick`. With the two round-robin strategies it depends on the core's earlier picks. For Codex it can also depend on whether the request came over a WebSocket. `core_pick` is null in those cases.

The plugin writes decisions in batches after a quota read, never while the core waits for an answer. If the database can't take them, up to 1,000 wait in memory and any more are dropped.

To back it up while the core runs, use `sqlite3 ~/.config/bestbefore/history.db ".backup history-copy.db"`. A plain copy can miss the newest samples, which SQLite first writes to `history.db-wal`.

Versions before 0.10.0 kept 7 days in `history.json`. The plugin copies that file into the database when it starts and leaves it in place. A `history_file` that ends in `.json` still works, and the database goes beside it with the ending `.db`. A damaged database is renamed to `history.db.unreadable-<number>` and a new one started. The plugin uses the SQLite library that comes with the system: `/usr/lib/libsqlite3.dylib`, `libsqlite3.so.0` or `winsqlite3.dll`. On a system without one it keeps only the last 7 days, in the `.json` file, and the status page says so.

### Expired quota

The ranking API's `expired` lists the weeks that ended in the last 8 weeks, newest first. Each has `account`, `label`, `provider`, `reset_at`, `used_percent`, `unused_percent`, `read_at` and `stale`. `since` is the first reading that has a reset time. The plugin works the list out from the `samples` table:

- A week ended when its stored reset time passed. Its use is the last reading before that, and the rest of the quota expired.
- Reset times within an hour of each other belong to the same week, because providers move them by a few minutes.
- A week is left out if a new one began more than an hour before its reset. That happens when a Codex reset is used or the provider refills an account early. A reset used on Claude keeps the week's dates, so that week is listed with its use since the refill.
- `stale` is true when the provider last reported the use more than 6 hours before the reset, because use in between is unknown. For rows without `week_read_at` the plugin goes by `at`.
- An account you removed from the core is listed under its ID, with an empty `provider`.

The plugin reads the table again only when a week ends. Without SQLite there is no `expired`.

### How sure the forecast is

"About 32% (10 to 55%) will expire" means that 32% is left at the current pace, and that 8 in 10 weeks end between 10 and 55%. The dollars are for the same range. The range is only shown. The order of accounts, the choice for a new session and the automatic use of banked resets don't read it.

- When the plugin reads the ended weeks, it makes the same forecast again for every 6 hours of each week, with only the readings it had by then, and compares it with how the week ended. Weeks with a stale last reading don't count. Neither do forecasts from before a reset refilled the week or after the week was used up.
- At each distance from the reset, the range leaves out the 10% of weeks that lost the most more than forecast and the 10% that lost the most less. It never gets wider as the reset comes nearer, and it can't include quota that is used already.
- All accounts count together. One account has 8 weeks at most in this report, and a range for 8 in 10 weeks needs at least 9. With fewer, the page shows the forecast without a range.
- In a test with invented data, six histories of 75 days with 8 accounts each, the range held 84% of 2,842 forecasts, each made with only the weeks that had ended by then. It was 3 points wide on average in the last 6 hours, 22 points between 12 and 24 hours before the reset and 45 points between 48 and 72. Your accounts can differ, for example after the team changes how it works.

## Building and testing

The plugin is a Go shared library, so building it needs cgo and a C compiler. Run these in this folder:

```sh
go test ./...
node pagetest.mjs page.go     # the status page's script against a fake DOM
go build -trimpath -buildmode=c-shared -o bestbefore.dylib .   # bestbefore.so on Linux, bestbefore.dll on Windows

# Load the library into a real core on spare ports and check session routing.
bash scripts/smoke.sh /path/to/cli-proxy-api bestbefore.dylib darwin arm64
```

The smoke test gives the core three Claude API keys pointed at [scripts/mock](scripts/mock/main.go), which answers with the key that served the request. The mock also plays the management API. It supplies the first winning account's quota only through `api-call`, then sends newer headers that put the account over its gate. It checks that new sessions bind to the account the plugin ranks first, that a running session keeps its account after the ranking changes, that the next new session moves, and that the history database holds every account's history and what an old history file had. Then it presses Refresh and checks that the core passes it to the plugin, and that the history route gets the times it is asked for. It gives the core an update that doesn't load and checks that the running version goes on. Last, it gives the core one that does and checks that the replaced version sends no more requests. The mock also serves the repository's `registry.json` to the core's plugin store, which checks it the way a real install would. Nothing leaves the machine.

[The build workflow](../.github/workflows/bestbefore.yml) runs all of this on every platform. Pushing a tag such as `bestbefore-v1.2.3` publishes a release and adds that version to the repository's `registry.json`.

## License

MIT. See [LICENSE](../LICENSE).
