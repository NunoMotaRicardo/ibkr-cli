# Provider compatibility

Single source of truth for the provider version this CLI was last verified against. `internal/version/version.go` mirrors these values and `ibkr version` prints them.

| Field | Value |
|---|---|
| Provider | IBKR MCP connector (public remote MCP, `https://api.ibkr.com/v1/api/mcp-public`) |
| Connector version last verified | 1.2.1 (released 2026-10-27; schemas have changed since without a version bump) |
| Verified on | 2026-12-05 |
| Verified how | Live `tools/list` (56 tools, paper login, orders scope), `whats_new`, OAuth metadata documents, release notes; read-only curated commands spot-checked. No write or order tool was called. |
| Tool snapshot | `specs/provider/tools-snapshot.json` |

The snapshot includes the live-order tools, which only appear with the `mcp.orders.submit` scope and the AUTONOMOUS flow; refreshing it from a login without them would show them as removed.

Update this file (and `internal/version/version.go`) whenever the provider-sync routine is run (`docs/plans/provider-sync.md`), even when nothing changed: a fresh date means "still compatible".
