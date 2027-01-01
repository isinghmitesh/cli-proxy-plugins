# Head Start

Head Start is a [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) plugin for a pool of Claude and Codex subscriptions. It starts the next 5-hour window of an account that nobody is using, so the limit resets sooner once someone does.

A 5-hour window starts with the first request after the last one ended. Say a window ends at 09:00 and the next request comes at 11:00. That window then resets at 16:00. If a message had started it at 09:03, it would reset at about 14:00.

The plugin sends that message only when it is needed. An account in use starts its own window, so it gets none.

It works with the plain core and with EasyCLIProxyAPI, which runs the same core.

## When it sends a message

After a window ends, the account has to be unused for `wait_minutes`, 3 by default. Before a message goes out, all of these have to be true:

1. No request is running on the account, and no request is waiting for an account. A waiting request may get this one.
2. The last successful request on the account ended at least `wait_minutes` ago. Each one starts the wait over.
3. The provider says that no window is running. The plugin asks for this right before the message, and asking uses no quota. This catches use outside the proxy, such as on claude.ai.

Then it sends one small message to a cheap model with that account. On Codex that is "hi". Claude starts no window for a message that small, so it gets about 8,000 tokens of "hi", which cost under a cent at Claude Haiku's API price, and its answer is limited to one token.

75 seconds later the plugin asks the provider whether a window is running, and once more after another 75 seconds if not. Only then does the window count, because the answer to the message names a reset time even when no window started. If none did, that is a failure like the ones below.

It sends nothing to an account that:

- is switched off in the proxy. Once it is switched on, the wait starts over.
- has used up its week. The plugin looks again every hour, because someone may use a banked reset, and after the week resets.
- has no 5-hour limit, such as one on the Codex free plan. The plugin checks every 6 hours whether that changed.
- is an API key, or belongs to another provider.

After the computer wakes from sleep, every wait starts over, because whoever woke it may be about to use an account.

If a check or a message fails, the plugin tries again after 1 minute, then 2, 4 and so on up to an hour, or later if the provider says so. If the provider refuses the account's sign-in, the first retry is after 15 minutes. The status page shows the error.

## Status page

Open Head Start from the Plugins menu in the Management Center. It signs in with the management key and shows the last day, week or month:

- **5-hour windows.** One row per account, with its last use, its last message and what happens next. A window is striped from the message to its first use, and solid from then on. Accounts have the same colors as on Best Before's page.
- **Head starts.** How many windows needed a message, and how much sooner limits reset because of them. For each window a message started, that is the time from the message to the first real request.

The page reads itself again every 30 seconds. It gets what the plugin has in memory, so opening or refreshing it never contacts Anthropic or OpenAI.

## What it needs

- A core with plugin schema 13 or newer. The smoke test runs it in CLIProxyAPI 8.2.0. From that version on you need Head Start 0.1.2 or newer, because the core dropped the routes that older versions use.
- The management key. The plugin reads the account list from the core's `/v8/management/credentials` route every 15 seconds, and sends its checks and messages through `/v8/management/requests/api-call`.

The plugin sees when a request starts and ends and which account it runs on. It never gets the content of a request.

It runs on Linux (amd64, arm64), macOS on Apple silicon and Windows (amd64, arm64).

## Install

Add this repository's registry to the core and install Head Start from the plugin store, as [Setting up a new server](../README.md#setting-up-a-new-server) describes. Then give it the management key, as the next section shows.

To install it by hand, download `headstart_<version>_<os>_<arch>.zip` from the newest `headstart-v*` release on the [releases page](https://github.com/isinghmitesh/cli-proxy-plugins/releases), and unzip the library into the core's `plugins/<os>/<arch>/` folder.

If another script or timer already keeps your windows going, turn it off first. It would send its message before Head Start's wait is over.

## Configuration

```yaml
plugins:
  enabled: true
  configs:
    headstart:
      enabled: true
      management_key_file: ~/.config/headstart/management-key
```

| Setting | Default | What it does |
| --- | --- | --- |
| `management_key_file` | | File holding the management key. Make it readable only by you (mode 600). |
| `management_key` | | The key itself, if you'd rather not use a file. |
| `management_url` | `http://127.0.0.1:8317` | The core's own address. Plain http works only on this machine. |
| `wait_minutes` | `3` | How long an account has to be unused after its window ends. Above 0 and at most 60. |
| `claude_model` | `claude-haiku-4-5-20251001` | The model that gets the message on Claude accounts. |
| `codex_model` | `gpt-5.6-luna` | The model that gets the message on Codex accounts. |
| `history_file` | `~/.config/headstart/history.db` | SQLite database with every window and each account's last use. Nothing is deleted from it. |

If a provider retires a model, the message fails and the status page shows the provider's error. Set another cheap model then.

## Development

```sh
go test ./...
node pagetest.mjs page.go
CGO_ENABLED=1 go build -buildmode=c-shared -o dist/headstart.dylib .
scripts/smoke.sh <cli-proxy-api binary> dist/headstart.dylib darwin arm64
```

The smoke test runs a real core against a mock provider and takes about a minute. `sqlite.go` is the same file as in Fair Share and Best Before.
