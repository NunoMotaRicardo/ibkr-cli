# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/). While the version is 0.x, a breaking
CLI change (flag or exit-code) bumps the minor version and is called out here.

## [Unreleased]

## [0.5.0] - 2026-12-17

### Changed
- **BREAKING:** the binary is now `ibkr-cli` (was `ibkr`), which clashed with IBKR's Trader Workstation launcher on some machines. Install with `go install github.com/NunoMotaRicardo/ibkr-cli/cmd/ibkr-cli@latest`; release archives contain `ibkr-cli`. Stored logins, profiles and `IBKR_*` variables are unchanged, so no re-login is needed. Remove an old `ibkr` binary of this project from your PATH.

### Added
- `connect --scope mcp.name` requests an extra advertised scope after an interactive `yes` (for example `mcp.orders.stage`, which IBKR does not document). `mcp.orders.submit` still needs `--allow-orders`.

### Added
- `feedback <text>` sends feedback or a feature request to IBKR through `provide_customer_feedback`; it needs `--yes`.

## [0.4.0] - 2026-12-05

### Fixed
- Curated commands that could not work against the connector's tool schemas: `earnings`, `futures`, `themes`, `themes --id`, `screener templates|capabilities`, `perf --allocation`, `watchlist edit`, `alert delete`, `alert status`.
- `answer_order_question` is classified as a live-order tool.
- An error result from an order tool now exits 5 (unknown outcome), not 1.
- `order modify` preview no longer sends `order_id` to `preview_order`.
- `watchlist` shows instrument ids; `futures` shows contract month and last trading date.

### Added
- `order rules`, `order status`, `order answer`; `--stop-price`, `--cash-size`, `--outside-rth`, `--position-close`; `LMT`/`MKT`/`STP` order-type aliases.
- `screener asset-classes`, `screener industries`, `screener show|create|update|delete`, `company`, `instruction combo`.
- `quote` batches several contracts per call and accepts `id@exchange`; it now says which columns or contracts are missing.
- `search --language`, `history --corporate-actions`, `screener run|preview --max`, `trades --period 2q|3q|4q`.

### Changed
- Output columns match the connector's real field names for `orders`, `positions`, `balances` and `options chain`; `history` prints one row per bar.
- `status` explains when live orders are unavailable because autonomous trading is not enabled; the order-tool help no longer says the tools are absent.
- Breaking: `earnings` and `futures` take contract ids instead of a text query; `themes` needs `--selector`, `--id` or `--company`.
- `order submit` and `order modify` always preview first (not only in a terminal) and stop on preview errors.
- Order results are printed untruncated, with a notice when a broker question is pending.
- Provider snapshot regenerated with all 56 tools and their schemas; verified 2026-12-05.

## [0.3.0] - 2026-12-01

### Added
- Dedicated Core agent plugin manifests: `.antigravity-plugin/plugin.json` (with `displayName`, `logo`, and `suggestedPrompts`) and `.codex-plugin/plugin.json` (with Codex `interface`, `composerIcon`, and `logo`).
- Enriched `.cursor-plugin/plugin.json` with `displayName`, `category`, and `logo`.
- NMR family logo assets (`assets/icon.svg` and `assets/logo.png`).
- JSON, manifest-name, and logo asset validation in `scripts/check-versions.sh`.

### Removed
- Root `plugin.json` (replaced by `.antigravity-plugin/plugin.json` so Antigravity loads the dedicated manifest natively; Copilot CLI uses `.claude-plugin/plugin.json`).

## [0.2.2] - 2026-11-22

### Fixed
- Profiles documentation: distinct per-profile client names do **not** stop IBKR from replacing a consent when two profiles use the **same IBKR login**. Observed: after connecting a second account of one login, the first profile failed with `invalid_grant`, while a profile on a separate (paper) login kept working. Profiles are for separate logins; two accounts under one login need one profile that you reconnect to switch. `connect` now warns about this when other profiles exist.

## [0.2.1] - 2026-11-21

### Fixed
- `version` now reports the real version, and `version --check` works, for binaries installed with `go install ...@latest`: the version, commit and date fall back to the build info embedded by the Go toolchain when the release ldflags are absent. Previously such installs reported `dev`.

## [0.2.0] - 2026-11-21

### Added
- Credential profiles for several IBKR logins (for example live and paper): `ibkr --profile <name> connect`, `--profile` / `IBKR_PROFILE` on every command, and `ibkr profiles` to list them. Each profile has its own keyring entry or `0600` file and its own tool cache, and registers with IBKR as `ibkr-cli (<name>)` so consents do not replace each other.
- Once more than one profile exists, every command that touches credentials needs `--profile` or `IBKR_PROFILE` (usage error, exit 2), so a command can never silently act on the wrong account. Existing single-login setups are unchanged: the original login is the `default` profile and keeps its storage location.

## [0.1.0] - 2026-11-13

### Added
- `ibkr` CLI: an MCP client for Interactive Brokers' public remote connector (streamable HTTP).
- Guided `ibkr connect` wizard (OAuth discovery, dynamic client registration, PKCE, loopback or manual callback), `status`, `logout`.
- Dynamic commands: `tools`, `describe`, `call` (arguments typed from the live JSON schema, 24h tool cache).
- Curated commands: `search`, `quote`, `history`, `account`, `balances`, `positions`, `orders`, `trades`, `watchlists`/`watchlist`, `alerts`/`alert`, `options`, `futures`, `screener`, `earnings`, `themes`, `topics`, `perf`, `flow`, `instruction`, `order`, `whats-new`.
- Safety gates: write tools need `--yes` (exit 4); live-order tools are previewed interactively and never retried after an ambiguous outcome (exit 5).
- Secrets in the OS keyring with a 0600 file fallback; `IBKR_ACCESS_TOKEN` override for CI.
- `ibkr tools --diff` / `--snapshot` against `specs/provider/tools-snapshot.json`; `ibkr version --check`.
- Agent Skill `skills/ibkr` and plugin manifests for Claude Code, Cursor, Gemini CLI and Codex-compatible tools.

[Unreleased]: https://github.com/NunoMotaRicardo/ibkr-cli/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/NunoMotaRicardo/ibkr-cli/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/NunoMotaRicardo/ibkr-cli/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/NunoMotaRicardo/ibkr-cli/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/NunoMotaRicardo/ibkr-cli/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/NunoMotaRicardo/ibkr-cli/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/NunoMotaRicardo/ibkr-cli/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/NunoMotaRicardo/ibkr-cli/releases/tag/v0.1.0
