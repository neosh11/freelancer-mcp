# freelancer-mcp

`freelancer-mcp` is an MCP server for Freelancer.com automation using Personal Access Tokens (PATs).

## Current scope (v0.1)

- PAT-based auth (`Freelancer-OAuth-V1` header)
- Readiness check via `/api/users/0.1/self/`
- Marketplace role framing:
  - `client` (employer): creates projects, evaluates bids, awards freelancers, manages milestones, reviews freelancers
  - `freelancer`: bids on projects, accepts awards, delivers work, receives reviews
- Background run lifecycle for project search:
  - `start_project_search`
  - `get_project_search_status`
  - `get_project_search_results`
  - `cancel_project_search`
- Client project lifecycle tools (API-first):
  - `client_create_project`
  - `client_list_project_bids`
  - `client_shortlist_bid`
  - `client_award_bid`
  - `client_create_message_thread`
  - `client_send_thread_message`
  - `client_get_thread_messages`
  - `client_list_project_milestones`
  - `client_create_milestone`
  - `client_release_milestone`
  - `client_post_freelancer_review`
- Local user preferences store
- Local lightweight client-ops metadata store (for recommendation timing and thread linking)

## Environment

- `FREELANCER_PAT` (or `FLN_PAT`) - required
- Backward-compatible aliases still accepted: `FREELANCER_OAUTH_TOKEN`, `FLN_OAUTH_TOKEN`
- `FREELANCER_BASE_URL` - optional runtime override for debugging/migration

Shared settings for all local instances are stored in:
- macOS: `$HOME/Library/Application Support/freelancer-mcp`
- Linux: `$HOME/.config/freelancer-mcp`
- Windows: `%AppData%\\freelancer-mcp`

Primary shared settings file:
- `server_settings.json` (base URL + blocked tools policy)

Optional advanced override (not recommended for normal usage):
- `FREELANCER_CONFIG_DIR`
- `FREELANCER_USER_PREFS_PATH`
- `FREELANCER_SEARCH_RUNS_PATH`
- `FREELANCER_CLIENT_OPS_PATH`

Open shared settings UI:

```bash
./freelancer-mcp settings
```

The settings UI is singleton per user. If already running, launching again re-opens the same UI.
The settings UI is client-rendered (component-based) and saves through JSON APIs without page refreshes.
UI endpoints:
- `GET /api/settings`
- `PUT /api/settings`

## Shared shell discovery (homebrew-taps)

When `freelancer-mcp` starts, it registers a local discovery descriptor and extension manifest
for shared shell integration.

Default shared shell paths:
- Root: `$USER_CONFIG_DIR/homebrew-taps`
- Instance descriptors: `$USER_CONFIG_DIR/homebrew-taps/discovery/instances/freelancer-mcp__*.json`
- Extension manifest: `$USER_CONFIG_DIR/homebrew-taps/discovery/manifests/freelancer-mcp.json`

To disable discovery registration:
- `FREELANCER_DISCOVERY_DISABLED=true`

## Client award recommendation

When using `client_award_bid`, the server recommends waiting roughly 6 hours from project creation before awarding.  
If awarding earlier is intentional, call with `acknowledge_wait_recommendation=true`.

## Build

```bash
go mod tidy
go build -o freelancer-mcp ./cmd/freelancer-mcp
./freelancer-mcp --version
```

## Release Automation

Tag-based release automation is defined in:
- `.github/workflows/release.yml`

The workflow:
1. runs `staticcheck ./...` + `go test ./...`
2. builds multi-platform release archives via `scripts/build_release_binaries.sh`
3. publishes release assets to GitHub for tag `v*`
4. updates `homebrew-taps` formula `Formula/mcp/freelancer-mcp.rb` using
   `scripts/release/update_homebrew_tap_formula.sh`
5. uses Linux runners (`ubuntu-latest`) only, cross-compiling all target binaries

Required GitHub Actions secret:
- `HOMEBREW_TAPS_PUSH_TOKEN` (repo write access to `neosh11/homebrew-taps`)

Optional local tag helper:
- `./scripts/release_tag.sh <version>`

## Test

Unit/parity:

```bash
go test ./...
```

Live sandbox E2E (manual, networked):

```bash
FREELANCER_PAT=YOUR_SANDBOX_PAT \
FREELANCER_BASE_URL=https://www.freelancer-sandbox.com \
./scripts/run_live_sandbox_e2e.sh
```

Live sandbox client-ops smoke (manual, networked):

```bash
FREELANCER_PAT=YOUR_SANDBOX_PAT \
FREELANCER_BASE_URL=https://www.freelancer-sandbox.com \
./scripts/run_live_client_ops_smoke.sh
```

## Register in Codex

```bash
codex mcp add freelancer-mcp \
  --env FREELANCER_BASE_URL=https://www.freelancer-sandbox.com \
  --env FREELANCER_PAT=YOUR_SANDBOX_PAT \
  -- ./freelancer-mcp
```

## Engineering notes

- Contract source: `internal/contract/contract.json`
- Contributor/agent guide: `AGENTS.md`
- Dependency and API research: `doc/dependency-research.md`
- Homebrew tap release notes: `doc/homebrew-taps-release.md`
