# Resets Next

Resets Next is a [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) plugin for a pool of Claude and Codex subscriptions. It decides which account a new session gets: the one whose weekly quota resets soonest. Quota left on an account is lost when its week resets, so that account should be used first. The 5-hour window breaks ties and holds back accounts close to their limit.

Running sessions keep their account. The core's session affinity stays in charge of existing sessions, and the core asks the plugin only when a session needs an account: its first request, or when the core replaces its binding because the account can no longer serve it.

It works with the plain core and with EasyCLIProxyAPI, which runs the same core.

## How it ranks

When a session needs an account, the plugin ranks the accounts the core offers for the requested model:

1. Accounts at or over 90% of their 5-hour window, or 98% of their weekly window, are held back. So is an account whose provider refused requests in a window that hasn't reset yet.
2. The remaining accounts are sorted by weekly reset, soonest first.
3. Weekly resets within 12 hours of the first account in a group count as a tie. The tie goes to the account whose 5-hour window resets first. An account with no 5-hour window running goes last in its tie group, so a fresh window isn't opened while another account has one running.
4. Accounts without quota data come next, highest core priority first. These are accounts that haven't served a request yet, and providers that send no quota headers, such as Antigravity, MiniMax and xAI.
5. Held-back accounts come last, the one that frees up first at the front.

A window whose reset time has passed counts as empty, with no window running.

For example, take two Claude accounts on Dec 19 at 20:15. One is at 4% of its week, which resets Dec 26, and 4% of its 5-hour window. The other is at 40% of its week, which resets Dec 21, and 99% of its 5-hour window, which resets at 00:10. New sessions go to the first account. From 00:10, the second account's 5-hour window is over, and its sooner weekly reset puts it first.

If no offered account has quota data, or the last quota read is too old, the plugin leaves the choice to the core's own routing strategy.

## What it needs

- A core with plugin schema 14 or newer, which added the session binding advisor. It has been tested with CLIProxyAPI 8.1.31.
- `routing.session-affinity: true` in `config.yaml`. Without session affinity the core never asks the plugin.
- The management key. The core tells the plugin only the account IDs, so the plugin reads each account's quota from the core's `/v0/management/auth-files` route and its routing settings from `/v0/management/config`, about every 30 seconds.

Quota comes from the rate-limit headers on Claude and Codex responses, which the core keeps for each OAuth account: `anthropic-ratelimit-unified-5h-*` and `-7d-*` for Claude, and `x-codex-primary-*` and `x-codex-secondary-*` for Codex. API keys from `config.yaml` aren't listed by that route. They are pay-as-you-go and have no 5-hour or weekly windows anyway.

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

3. Open the plugin store in the Management Center, find Resets Next and install it.
4. Give it the management key, as the next section shows.

### By hand

1. Download `resetfirst_<version>_<os>_<arch>.zip` for your platform and `checksums.txt` from the newest `resetfirst-v*` release on the [releases page](https://github.com/isinghmitesh/cli-proxy-plugins/releases).
2. Unzip `resetfirst.so`, `resetfirst.dylib` or `resetfirst.dll` into the core's `plugins/<os>/<arch>/` folder.
3. In `config.yaml`, set `plugins.enabled: true` and add the config block below.

## Configuration

```yaml
routing:
  session-affinity: true
plugins:
  configs:
    resetfirst:
      enabled: true
      management_key_file: "~/.config/resetfirst/management-key"
```

| Field | Default | Meaning |
| --- | --- | --- |
| `management_key_file` | | File holding the management key, readable only by you (mode 600). The plugin rereads it on every poll, so a new key takes effect without a reload. |
| `management_key` | | The key itself, if you'd rather not use a file. It wins over the file. |
| `management_url` | `http://127.0.0.1:8317` | The core's own address. Plain `http` is allowed only for this machine, because every poll sends the key. |
| `refresh_seconds` | 30 | How often the plugin rereads quota, from 5 to 3600. |
| `gate_5h` | 90 | Percent of the 5-hour window at which an account takes no new sessions. |
| `gate_7d` | 98 | The same for the weekly window. |
| `tie_hours` | 12 | Weekly resets this close together count as a tie. 0 turns ties off. |

If the plugin has no key, or the key is refused, it leaves every new session to the core and the status page shows the error.

## Status page

The Management Center lists the plugin as Resets Next. Its page shows:

- **Routing:** whether `routing.session-affinity` is on (with a warning when it is off, since the core never asks Resets Next then), how many of the last 40 new sessions Resets Next picked versus left to the tiers on `Access & Routing > Routing`, and the fallback routing strategy.
- **Per-provider chart and order:** for each provider that sends quota headers, a chart of each account's weekly or 5-hour use over the last 24 hours, one line per account. The account taking new sessions is the one whose line climbs. The plugin keeps this history in memory, so it starts over when the core restarts.
- **Accounts and tiers:** the accounts in the order new sessions get them, with the next one marked, each account's tier from `Access & Routing > Routing`, and an `Ahead of tier N` mark when Resets Next places it before a higher tier. Each account has a bar for its weekly and 5-hour windows, with a tick for how much of the window has passed and a line with the average rate of use and where it leads before the reset.
- **Held-back and unavailable accounts:** why an account is held back, and which accounts are disabled or cooling down.

Providers that send no quota headers, such as Antigravity, MiniMax and xAI, are listed together, since the core's tiers pick their accounts. The page also lists the plugin's last 40 answers to the core. It signs in with the management key, which it takes from the Management Center when "Remember password" is on.

The same data is JSON at `GET /v0/management/resetfirst/ranking`, which needs the management key.

The plugin's ID is still `resetfirst`, from its first name, Reset First. The ID is what `config.yaml`, the routes and the release tags use.

## Limits

- The quota is what the core saw on that account's last response. Use outside the proxy, such as claude.ai or the Codex app, shows up after the account's next proxied request.
- New sessions all go to the top account until it crosses a gate. That fills one account before the next, which is the point, but a burst of new sessions lands on one account.
- If the last good quota read is older than three refresh intervals, and at least 2 minutes old, the plugin leaves new sessions to the core.
- The core asks the plugin only when more than one account could serve the session. Token counting requests don't ask.

## How it works

The plugin registers a session binding advisor (plugin schema 14). The core calls it with `scheduler.pick` when it creates or replaces a session binding, and passes the IDs, providers and priorities of every available account across all priority tiers. The plugin returns one ID, and the core binds the session to it. The plugin can't move an existing binding.

A background loop reads `/v0/management/auth-files` and `/v0/management/config` every `refresh_seconds`. Answering the core uses the last read and makes no network call. The loop stops when the core shuts the plugin down.

The plugin uses the Go standard library plus `gopkg.in/yaml.v3`. Its only network connection is the quota read from the address in `management_url`. The status page loads nothing from other sites. The C interface follows CLIProxyAPI's `examples/plugin`, ABI version 1.

## Building and testing

The plugin is a Go shared library, so building it needs cgo and a C compiler. Run these in this folder:

```sh
go test ./...
node pagetest.mjs page.go     # the status page's script against a fake DOM
go build -trimpath -buildmode=c-shared -o resetfirst.dylib .   # resetfirst.so on Linux, resetfirst.dll on Windows

# Load the library into a real core on spare ports and check session routing.
bash scripts/smoke.sh /path/to/cli-proxy-api resetfirst.dylib darwin arm64
```

The smoke test gives the core three Claude API keys pointed at [scripts/mock](scripts/mock/main.go), which answers with the key that served the request. The mock also plays the management API, so the test sets each account's quota. It checks that new sessions bind to the account the plugin ranks first, that a running session keeps its account after the ranking changes, and that the next new session moves. The mock also serves the repository's `registry.json` to the core's plugin store, which checks it the way a real install would. Nothing leaves the machine.

[The build workflow](../.github/workflows/resetfirst.yml) runs all of this on every platform. Pushing a tag such as `resetfirst-v1.2.3` publishes a release and adds that version to the repository's `registry.json`.

## License

MIT. See [LICENSE](../LICENSE).
