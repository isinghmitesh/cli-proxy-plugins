# CLI proxy plugins

Plugins for [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) and EasyCLIProxyAPI, which runs the same core. Each one runs inside the core as a shared library.

| Plugin | What it does |
| --- | --- |
| [Fair Share](fairshare) | Gives each teammate their own API key, with dollar, running-request, per-minute and model limits on top of the pooled accounts, plus a Fable switch and Fable budget per person. Includes a usage page and one-command agent setup. |
| [Best Before](bestbefore) | Binds each new session to the Claude or Codex account whose weekly quota resets soonest. The 5-hour window breaks ties and holds back accounts near their limit. Running sessions keep their account. |
| [Pulls Weight](pullsweight) | Shows which tools agents use across every chat and which are dead weight: built-in tools, MCP servers, Claude Code plugins such as context-mode, skills, slash commands and shell programs. Flags calls agents didn't run because nobody approved them, and counts what rtk and context-mode saved on each teammate's computer. Keeps its counts in SQLite. |

## Install from the plugin store

Add this repository's registry to the core's `config.yaml`, then install a plugin from the plugin store in the Management Center:

```yaml
plugins:
  enabled: true
  store-sources:
    - "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/registry.json"
```

Each plugin's README covers its config and how to install it by hand.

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
