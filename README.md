# freelancer-mcp

`freelancer-mcp` is an MCP server for searching Freelancer projects using Personal Access Tokens (PATs).

## Current scope (v0.1)

- PAT-based auth (`Freelancer-OAuth-V1` header)
- Readiness check via `/api/users/0.1/self/`
- Background run lifecycle for project search:
  - `start_project_search`
  - `get_project_search_status`
  - `get_project_search_results`
  - `cancel_project_search`
- Local user preferences store

## Environment

- `FREELANCER_OAUTH_TOKEN` (or `FLN_OAUTH_TOKEN`) - required
- `FREELANCER_BASE_URL` - optional, defaults to `https://www.freelancer.com`
  - sandbox: `https://www.freelancer-sandbox.com`

Optional storage paths:
- `FREELANCER_USER_PREFS_PATH`
- `FREELANCER_SEARCH_RUNS_PATH`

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
