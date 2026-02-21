# AGENTS.md

Code guide for contributors and coding agents working in `freelancer-mcp`.

## Product invariants
- Keep auth mode as Freelancer Personal Access Tokens (PAT), sent via `Freelancer-OAuth-V1` header.
- Keep MCP runtime implemented in Go only.
- Keep user state local/private in local JSON stores by default.
- Keep shared settings global per user profile (not per process).
- Keep default API base URL as `https://www.freelancer.com`.
- Keep sandbox support first-class via `FREELANCER_BASE_URL=https://www.freelancer-sandbox.com`.
- Treat Freelancer data as API-first truth; local files are only for lightweight workflow metadata.
- Keep marketplace roles explicit:
  - `client` / employer flows (project create, bid shortlist/award, milestones, messaging, review)
  - `freelancer` flows (search and bid-side operations)

## Architecture
- Go MCP entrypoint: `cmd/freelancer-mcp/main.go`
- MCP server wiring: `internal/mcp/server.go`
- MCP contract source: `internal/contract/contract.json`
- Shared config/settings paths + policy: `internal/config/`
- Shared shell/discovery paths: `internal/config/shell_paths.go`
- Shared shell discovery + extension manifest runtime: `internal/discovery/`
- Settings browser UI runtime: `internal/settingsui/server.go`
- Settings UI HTTP/API handlers: `internal/settingsui/handlers.go`
- Settings UI embedded frontend assets: `internal/settingsui/web/`
- Vendored UI dependency notes: `internal/settingsui/web/VENDOR.md`
- Freelancer API client: `internal/freelancer/client.go`
- User/runtime logic: `internal/user/`
  - Preferences: `internal/user/preferences.go`
  - Async search execution: `internal/user/search_runner.go`
  - Search run persistence: `internal/user/search_storage.go`
  - Client workflow metadata: `internal/user/client_ops_store.go`
  - Client tool handlers: `internal/user/tool_client_*.go`
  - Tool handlers: `internal/user/tool_*.go`
  - Shared store helpers: `internal/user/store_helpers.go`

## Dependency policy
- Prefer well-adopted and actively maintained packages.
- Current runtime dependencies:
  - `github.com/modelcontextprotocol/go-sdk` (official MCP SDK)
  - `github.com/go-resty/resty/v2` (HTTP client with retries/backoff)
  - `github.com/gofrs/flock` (cross-platform file locking)
  - `github.com/google/uuid` (instance IDs for discovery descriptors)
  - `github.com/pkg/browser` (cross-platform browser launch for settings UI)
- React/ReactDOM (embedded static frontend assets for local settings UI)
- Dependency/API research notes: `doc/dependency-research.md`

## GitHub interaction policy
- Prefer using a GitHub MCP server for GitHub interactions (releases, tags, assets, metadata) when available.
- Treat GitHub MCP outputs as the primary source of truth for release automation decisions.

## Contract discipline
- Any new/removed MCP tool must be updated in `internal/contract/contract.json`.
- Keep `internal/mcp/contract_parity_test.go` passing (all contract tools must have handlers).
- Keep tool argument schemas in sync with contract fields in `internal/mcp/input_schema.go`.

## Concurrency model
- MCP SDK can serve concurrent requests.
- Per-user request serialization is enforced in `internal/mcp/server.go` (`user_id` lock).
- Tools without `user_id` use a shared lock.
- Search run store writes are protected by `searchRunStoreMu`.
- Client metadata writes are protected by `clientOpsStoreMu`.
- Cross-process file safety uses lock files via `gofrs/flock`.
- Background search execution is async; cancellation must remain terminal-safe.
- Discovery registration is best-effort and must not block MCP server startup.

## File organization rules
- Avoid very large source files; split by domain (`tool_*`, `search_*`, etc.).
- Keep files under ~500 lines when practical.
- Keep tool handlers thin and reusable logic in helpers.
- Add tests for each new behavior branch where practical.

## Development

### Unit and parity tests
```bash
go test ./...
```

### Live sandbox E2E (manual)
```bash
FREELANCER_PAT=... ./scripts/run_live_sandbox_e2e.sh
```

### Live sandbox client lifecycle smoke (manual)
```bash
FREELANCER_PAT=... ./scripts/run_live_client_ops_smoke.sh
```

### Run MCP server over stdio
```bash
go run ./cmd/freelancer-mcp
```

### Run shared settings UI (singleton)
```bash
go run ./cmd/freelancer-mcp settings
```

### Settings UI API smoke (manual)
```bash
curl -fsS http://127.0.0.1:<port>/api/settings
curl -fsS -X PUT http://127.0.0.1:<port>/api/settings \
  -H 'Content-Type: application/json' \
  -d '{"base_url":"https://www.freelancer.com","blocked_tools":[]}'
```

### Release automation
- Workflow: `.github/workflows/release.yml`
- Build script: `scripts/build_release_binaries.sh`
- Tap update script: `scripts/release/update_homebrew_tap_formula.sh`
- Tag helper script: `scripts/release_tag.sh`
- Required Actions secret: `HOMEBREW_TAPS_PUSH_TOKEN` (push access to `neosh11/homebrew-taps`)
- Cost rule: release CI uses Linux runners only and cross-compiles target binaries.

## Commit discipline
- Commit in checkpoints with clear scope (runtime, tests, docs).
- Do not include secrets/tokens in tracked files or commit messages.
- Stage only relevant files for each checkpoint.
- Homebrew tap handoff notes live in `doc/homebrew-taps-release.md`.
