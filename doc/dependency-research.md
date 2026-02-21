# Dependency and API Research

Last updated: 2026-02-21

## Freelancer API research (official docs)

Primary references:
- [Making a request](https://developers.freelancer.com/docs/api-overview/making-a-request)
- [Personal access tokens](https://developers.freelancer.com/docs/authentication/personal-access-tokens)
- [Errors and responses](https://developers.freelancer.com/docs/api-overview/errors-and-responses)
- [Rate limiting](https://developers.freelancer.com/docs/api-overview/rate-limiting)
- [Sandbox environment](https://developers.freelancer.com/docs/api-overview/sandbox-environment)
- [Use Case: Creating a project](https://developers.freelancer.com/docs/use-cases/creating-a-project)
- [Use Case: Managing a project](https://developers.freelancer.com/docs/use-cases/managing-a-project)
- [Use Case: Working on a project](https://developers.freelancer.com/docs/use-cases/working-on-a-project)
- [Use Case: Messaging](https://developers.freelancer.com/docs/use-cases/messaging)

Key implementation outcomes:
- Marketplace roles are explicit in the runtime:
  - client/employer
  - freelancer
- PATs are supported and sent via `Freelancer-OAuth-V1`.
- Sandbox base URL is `https://www.freelancer-sandbox.com`.
- Readiness check can use `/api/users/0.1/self/`.
- Project search can use `/api/projects/0.1/projects/active/`.
- Client lifecycle endpoints are supported:
  - create project: `POST /api/projects/0.1/projects/`
  - shortlist/award: `PUT /api/projects/0.1/bids/{bid_id}/` with form `action`
  - milestones: `POST /api/projects/0.1/milestones/`, `PUT /api/projects/0.1/milestones/{milestone_id}/`
  - messaging: `POST /api/messages/0.1/threads/`, `POST /api/messages/0.1/threads/{thread_id}/messages/`, `GET /api/messages/0.1/messages/`
  - review: `POST /api/projects/0.1/reviews/`
- We surface request metadata and rate-limit headers for debugging and agent guidance.

## Runtime dependency selection

### 1) `github.com/modelcontextprotocol/go-sdk`
- Reason selected: official MCP Go SDK, keeps protocol compatibility with minimum custom plumbing.
- Adoption snapshot (GitHub API, 2026-02-21):
  - stars: 3,893
  - forks: 360
  - open issues: 58
- Tradeoffs:
  - Pros: official, active updates, less protocol maintenance risk.
  - Cons: evolving API surface means occasional upgrade churn.

### 2) `github.com/go-resty/resty/v2`
- Reason selected: mature HTTP client with robust retry/backoff hooks and ergonomic request building.
- Adoption snapshot (GitHub API, 2026-02-21):
  - stars: 11,549
  - forks: 777
  - open issues: 6
- Tradeoffs:
  - Pros: battle-tested retries/timeouts/hooks, clean JSON request flow.
  - Cons: extra abstraction layer versus raw `net/http`.

### 3) `github.com/gofrs/flock`
- Reason selected: cross-platform file locking for multi-process safety (macOS/Linux/Windows).
- Adoption snapshot (GitHub API, 2026-02-21):
  - stars: 706
  - forks: 77
  - open issues: 3
- Tradeoffs:
  - Pros: simple, stable API for lock files; avoids OS-specific lock branches.
  - Cons: lock-file semantics require careful path discipline.

### 4) `github.com/pkg/browser`
- Reason selected: open local settings UI URL in default browser across supported OSes.
- Adoption snapshot (GitHub API, 2026-02-21):
  - stars: 607
  - forks: 117
  - open issues: 17
- Tradeoffs:
  - Pros: tiny dependency, predictable cross-platform behavior.
  - Cons: browser launch can be blocked in headless/server contexts.

### 5) `react` + `react-dom` (settings UI frontend)
- Reason selected: mature component model for a maintainable local settings UI with async save (no full refresh), predictable state flow, and strong ecosystem support.
- Source distribution: official UMD production builds are embedded as static assets for runtime independence from Node/npm.
- Tradeoffs:
  - Pros: component reuse, better UX for partial updates, large community and tooling ecosystem.
  - Cons: larger static payload compared to server-rendered HTML.

### 6) `github.com/google/uuid`
- Reason selected: widely adopted UUID generation for discovery instance descriptors and manifest linkage IDs.
- Adoption snapshot (GitHub API, 2026-02-21):
  - stars: 5,990
  - forks: 414
  - open issues: 55
- Tradeoffs:
  - Pros: stable API, broad ecosystem usage, avoids custom ID formats.
  - Cons: extra dependency versus ad-hoc random ID generation.

## CI tooling research

### `softprops/action-gh-release`
- Reason selected: widely adopted GitHub Action for attaching matrix build artifacts to tag-based releases.
- Adoption snapshot (GitHub API, 2026-02-21):
  - stars: 5,428
  - forks: 592
  - open issues: 199
- Tradeoffs:
  - Pros: simple release upload flow, stable usage pattern in many repositories.
  - Cons: third-party action dependency versus pure `gh` CLI scripting.

### Core GitHub actions
- `actions/checkout` snapshot:
  - stars: 7,548
  - forks: 2,394
  - open issues: 641
- `actions/setup-go` snapshot:
  - stars: 1,650
  - forks: 638
  - open issues: 59
- `actions/upload-artifact` snapshot:
  - stars: 3,936
  - forks: 1,002
  - open issues: 246
- `actions/download-artifact` snapshot:
  - stars: 1,775
  - forks: 674
  - open issues: 154

## Considered but not selected

### `spf13/viper` (configuration framework)
- Adoption snapshot (GitHub API, 2026-02-21):
  - stars: 30,107
  - forks: 2,096
  - open issues: 120
- Decision: not used for now.
- Rationale:
  - Current config surface is small (a few env vars + local JSON paths).
  - Pulling in broader config framework would add complexity without clear near-term value.
  - Can be revisited if config shape expands substantially.

## Validation approach

- Unit/parity: `go test ./...`
- Live sandbox manual test:
  - `./scripts/run_live_sandbox_e2e.sh`
  - requires `FREELANCER_PAT` and defaults to sandbox base URL.
- Live sandbox client lifecycle smoke:
  - `./scripts/run_live_client_ops_smoke.sh`
- Local singleton UI smoke:
  - start `freelancer-mcp settings` twice and verify second launch reuses existing port.
