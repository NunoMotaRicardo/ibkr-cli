# ibkr-cli command reference

Global flags: `--json` (compact JSON), `--raw` (full provider response), `--fields a,b`, `--limit N`, `-y/--yes`, `--timeout D`.
Every curated command also takes `--arg key=value` (repeatable) and `--args-json '{...}'` for parameters it does not know.

Exit codes: 0 ok, 1 error, 2 usage, 3 not connected/expired (user runs `ibkr-cli connect`), 4 needs `--yes`, 5 ambiguous order outcome (never retry; check `ibkr-cli orders`).

## Session
- `connect [--allow-orders] [--scope mcp.x] [--no-browser] [--manual]` (user only), `status [--offline]`, `logout`, `profiles`, `version [--check]`. Global `--profile <name>` / `IBKR_PROFILE` selects the login (required once more than one exists; `connect` for a new one: `ibkr-cli --profile <name> connect`).

## Discover and call anything
- `tools [--search q] [--refresh] [--full]`: name, kind (read/write/order), summary. `tools --diff`, `tools --snapshot FILE` are maintainer commands.
- `describe <tool>`: parameters (name, type, required, enum).
- `call <tool> key=value ... [--args-json '{}']`: values typed from the schema (ints, numbers, booleans, arrays as `a,b,c`; `contract_id_ex` stays a string; enums match case-insensitively). Write tools need `--yes`.

## Read commands
- `search <query> [--language L]`: contracts. Use the row whose `symbol` equals the ticker; for options use its `underlying_contract_id`.
- `quote <contract_id[@exchange]>... [--exchange X] [--data last,bid_ask,change,prior_close,volume,option_greeks,...]` (several ids are batched; futures: pass `contract_id_ex` such as `id@CME`; a contract listed as `no data` is not a zero price)
- `history <contract_id> [--period 1d|2d|3d|1w|2w|1m|3m|6m|1y|2y|5y | --bars N] [--step 30s|1min|5min|15min|30min|1h|4h|1d|1w|1mo] [--type STK|OPT|FUT|FOP|IND|...] [--exchange X] [--outside-rth] [--corporate-actions]` (period and bars are exclusive)
- `account`, `balances`, `positions`, `orders [--completed]`, `trades [--period today|7d|30d|60d|90d|mtd|ytd|lq|2q|3q|4q]`, `perf [--allocation [--by ASSET_CLASS|SECTOR|REGION|COUNTRY|FINANCIAL_INSTRUMENT|ALL]]`
- `options params <underlying_id> [--type OPT|FOP]`; `options chain <expiration_id> [--min S] [--max S]` or `options chain --underlying <id> --expiry YYYYMMDD [--trading-class C]`. Bound strikes around the spot price (get it with `quote`). Quote an option with `quote <call_contract_id|put_contract_id>` (futures options need `--exchange`).
- `futures <underlying_id>` (identify an expiry by contract month and last trading date, never by symbol)
- `earnings <contract_id>... [--type preview|recap]`, `earnings --id ID`; `topics <query>`, `themes --id <key>`, `themes --company <contract_id>`, `themes --selector S`
- `screener asset-classes`; `screener templates|capabilities|industries --selector S`; `screener preview k=v... [--max N]`, `screener saved`, `screener show <id>`, `screener run <id> [--max N]`
- `company <contract_id> [--types company_competitor,...] [--include link_info]`
- `instruction combo --leg <id_ex>:<size> --leg ...` (option legs; negative size sells)
- `watchlists`, `watchlist <id>`, `alerts`, `alert <id>`, `flow`, `whats-new`, `instruction list`

## Write commands (need `--yes` after user approval)
- `watchlist create <name> --contracts ids`, `watchlist edit <id> [--name N] [--add ids] [--remove ids]` (rewrites the whole list), `watchlist delete <id>`
- `screener create k=v...`, `screener update <id> k=v...` (replaces the definition; read it with `show`), `screener delete <id>`
- `alert create k=v...`, `alert update k=v...`, `alert delete <id>...`, `alert status <id> on|off` (`alert update` replaces all settings) (alerts without an email are in-app only, visible in IBKR Desktop)
- `instruction create --contract <id_ex> --side BUY|SELL --qty N [--type LIMIT|MARKET --price P --tif DAY|GTC|OVT|OND|OPG|ERL|EPD]`: reviewable, NOT live; only when `ibkr-cli flow` = REVIEW_AND_APPROVE; prints `Review link:` which you must show the user. `instruction delete <id>`.
- `feedback <text>` sends free text to IBKR (needs `--yes`; tell the user what will be sent first).

## Live orders (opt-in, real money)
- `order rules --contract <id_ex> --side BUY|SELL [--order-id ID] [--position-close]`
- `order preview|submit --contract <id_ex> --side S --qty N|--cash-size C --type MARKET|LIMIT|STOP|STOP_LIMIT --tif DAY|OVT|OND|ERL|EPD [--price P] [--stop-price P] [--outside-rth] [--position-close]` (`--outside-rth` only with DAY)
- `order status <order_id>`; `order modify --order-id ID` + all submit flags, unchanged values taken from `status`; `order cancel --order-id ID`
- `order answer --correlation-id ID --question-id ID --value V`: only with the user's choice for the broker's verbatim question.
Work only with the orders scope and an account on the AUTONOMOUS flow (IBKR enables it after an eligibility check; otherwise they fail with exit 1); stocks and single-leg equity/index options only. Get an explicit user yes for the exact order, run once with `--yes`. On exit 5 do not retry.

## Presenting results
Show symbol, description, expiry date, strike, quantities and prices. Do not show internal ids (`*_ex`, expiration ids). Link formatting: print review links verbatim.
