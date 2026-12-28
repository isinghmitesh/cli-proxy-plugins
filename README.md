# CLI proxy plugins

Plugins for [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) and EasyCLIProxyAPI, which runs the same core. Each one runs inside the core as a shared library.

| Plugin | What it does |
| --- | --- |
| [Fair Share](fairshare) | Gives each teammate their own API key, with dollar, running-request, per-minute and model limits on top of the pooled accounts, plus a Fable switch and Fable budget per person. Includes a usage page and one-command agent setup. |
| [Best Before](bestbefore) | Binds each new session to the Claude or Codex account whose weekly quota resets soonest, and uses up accounts with a banked limit reset in time for it. The 5-hour window breaks ties and holds back accounts near their limit. Running sessions keep their account. |
| [Pulls Weight](pullsweight) | Shows which tools agents use across every chat and which are dead weight: built-in tools, MCP servers, Claude Code plugins such as context-mode, skills, slash commands and shell programs. Flags calls agents didn't run because nobody approved them, and counts what rtk and context-mode saved on each teammate's computer. Keeps its counts in SQLite. |
| [Head Start](headstart) | Starts the next 5-hour window of an idle Claude or Codex account with one tiny message, so its limit resets sooner. It waits a few minutes after a window ends and sends nothing if someone uses the account by then. Shows when each account was last used. |

## Setting up a new server

The plugins run on Linux (amd64, arm64), macOS on Apple silicon and Windows (amd64, arm64). There is no Intel Mac build, and Linux cores marked `no-plugin` can't load plugins.

1. Add this repository's registry to the core's `config.yaml`. In EasyCLIProxyAPI on a Mac it is `~/Library/Application Support/com.cpa.gui/cpa-core/config.yaml`. On other systems it sits in the `cpa-core` folder of the app's data folder. The core reloads the file when it changes.

   ```yaml
   plugins:
     enabled: true
     store-sources:
       - "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/registry.json"
   ```

2. To carry data over from another server, copy the plugin's data folder before you install it: `~/.config/fairshare`, `~/.config/bestbefore`, `~/.config/pullsweight` or `~/.config/headstart`. Also copy the plugin's settings under `plugins.configs.<id>` in the old `config.yaml`, except `enabled` and `store`. Fair Share's people and their keys are in those settings.
3. In the Management Center, open Plugins, then the Plugin store tab, and install the plugins you want.
4. Configure each one with the Configure button on its card, or in `plugins.configs.<id>`:
   - Fair Share: set `public_url` to the address teammates use, then add people. See [Managing people](fairshare/README.md#managing-people).
   - Best Before: set `management_key_file` to a file holding the management key, readable only by you (mode 600). Also set `routing.session-affinity: true` in `config.yaml`, or the core never asks the plugin to pick an account. See [Configuration](bestbefore/README.md#configuration).
   - Pulls Weight: needs no settings. It counts tool use in the traffic the proxy sees. For rtk and context-mode counts, install Pulls Weight before teammates run Fair Share's agent setup, which then adds the reporter on their computers. See [rtk and context-mode](pullsweight/README.md#rtk-and-context-mode).
   - Head Start: set `management_key_file`, the same way as for Best Before. See [Configuration](headstart/README.md#configuration).
5. Open each plugin's page from the Plugins menu and check that it shows data.

Each plugin's README covers its config and how to install it by hand.

## Updating

After a release, the Management Center's Local plugins tab offers the new version through "Check updates" and "Update all". The core keeps the registry in memory for a few minutes, so a new version can take about 5 minutes to show. Updates keep each plugin's settings and data folder.

The core installs an update without a restart and keeps the old version loaded. Best Before up to 0.11.0 doesn't stop then. It goes on checking quota with the providers beside the new version, which can bring rate limits. After you update from one of those versions, turn Best Before off and on again once on the Plugins page, or restart the core. That stops every old version that is still loaded. Later versions stop by themselves. Old versions of Fair Share and Pulls Weight can stay loaded until the next restart, because they send nothing to the providers.

An update only reaches a plugin with the same ID. Best Before's ID changed from `resetfirst` to `bestbefore` in 0.7.0, so a core that still runs `resetfirst` needs the steps in [Moving from resetfirst](bestbefore/README.md#moving-from-resetfirst).

## Layout

- `<plugin>/` holds one plugin: its own Go module, tests, `scripts/smoke.sh`, README and `store.json`, the details the plugin store shows.
- `tools/package` zips a built library the way the plugin store expects.
- `tools/registry` records a release in `registry.json`.
- `.github/workflows/<plugin>.yml` tests and builds one plugin on Linux, macOS and Windows, and loads each build into a real core. `release.yml` publishes a release for any of them.
- `go.work` ties the modules together for editors and `go` commands run from the root.

## Releasing

Tag the commit with the plugin's id and version, for example `bestbefore-v0.1.0`, and push the tag. The plugin's workflow builds and tests every platform. Then the release workflow publishes the zips and `checksums.txt` as a GitHub release and commits the new version to `registry.json` on `main`.

`registry.json` lists each plugin with one download URL and SHA-256 per platform. The plugin store's other install type reads only a repository's latest release, so it can't tell two plugins in one repository apart. Older versions stay in each entry's `versions` list.

## License

MIT. See [LICENSE](LICENSE).
