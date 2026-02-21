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

- `FREELANCER_OAUTH_TOKEN` (or `FLN_OAUTH_TOKEN`) - required
- `FREELANCER_BASE_URL` - optional, defaults to `https://www.freelancer.com`
  - sandbox: `https://www.freelancer-sandbox.com`

Optional storage paths:
- `FREELANCER_USER_PREFS_PATH`
- `FREELANCER_SEARCH_RUNS_PATH`
- `FREELANCER_CLIENT_OPS_PATH`

## Client award recommendation

When using `client_award_bid`, the server recommends waiting roughly 6 hours from project creation before awarding.  
If awarding earlier is intentional, call with `acknowledge_wait_recommendation=true`.

## Build

```bash
go mod tidy
go build -o freelancer-mcp ./cmd/freelancer-mcp
./freelancer-mcp --version
```

## Test

Unit/parity:

```bash
go test ./...
```

Live sandbox E2E (manual, networked):

```bash
FREELANCER_OAUTH_TOKEN=YOUR_SANDBOX_PAT \
FREELANCER_BASE_URL=https://www.freelancer-sandbox.com \
./scripts/run_live_sandbox_e2e.sh
```

Live sandbox client-ops smoke (manual, networked):

```bash
FREELANCER_OAUTH_TOKEN=YOUR_SANDBOX_PAT \
FREELANCER_BASE_URL=https://www.freelancer-sandbox.com \
./scripts/run_live_client_ops_smoke.sh
```

## Register in Codex

```bash
codex mcp add freelancer-mcp \
  --env FREELANCER_BASE_URL=https://www.freelancer-sandbox.com \
  --env FREELANCER_OAUTH_TOKEN=YOUR_SANDBOX_PAT \
  -- ./freelancer-mcp
```

## Engineering notes

- Contract source: `internal/contract/contract.json`
- Contributor/agent guide: `AGENTS.md`
- Dependency and API research: `doc/dependency-research.md`
