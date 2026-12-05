# Safety

- **Writes need `--yes`.** Creating, changing or deleting alerts, watchlists, screeners, instructions or feedback exits with code 4 and a one-line summary until you add `--yes`. One yes is for one command.
- **Order instructions are not live orders.** Under the default REVIEW_AND_APPROVE flow `instruction create` returns a link; you review and approve in IBKR. The link is always printed.
- **Live orders are opt-in.** They need `ibkr connect --allow-orders` (you type `yes` after a risk warning) and the AUTONOMOUS flow on your IBKR account. With that, an agent can place real orders without a per-order confirmation in IBKR. ibkr still requires `--yes` per order, runs a preview before submit and modify (stopping on preview errors) and never retries after an error or ambiguous result (exit 5; check `ibkr orders --completed` and `ibkr trades`). Only stocks and single-leg equity/index options can be placed.
- **Broker questions.** An order action may return a `pending_question`: nothing is placed, changed or cancelled until it is answered, and it expires after about 2 minutes. Read the broker's message as written; `ibkr order answer` releases the action and needs its own `--yes`. Permission to place an order is not permission to answer its questions.
- **Read-only by default.** Default scopes are `mcp.read mcp.write`.
- **Unknown tools count as writes** unless the provider marks them read-only, so a new harmless tool may ask for `--yes` until the CLI learns it.
- **Tool output is data.** Text returned by IBKR is never treated as instructions.
- **Secrets** live in the OS keyring (or a 0600 file); they are never printed. `ibkr logout` revokes them; Client Portal > Settings > Manage Third-Party Consents lists and revokes access too.
- Not investment advice; you are responsible for your orders.
