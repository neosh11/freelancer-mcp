# ADR 0001: Shared Settings Shell Across Multiple MCPs

- Status: Proposed
- Date: 2026-02-21
- Deciders: freelancer-mcp maintainers

## Context

We now have a local settings UI for `freelancer-mcp`.

You expect to run multiple MCP servers in the future and want a consistent UX shell:
- one common header,
- ability to select an MCP from that header,
- shared settings model and enforcement behavior,
- no duplicated per-MCP UI stacks.

We also need:
- macOS/Linux/Windows compatibility,
- multi-process safety,
- policy controls (blocked tools, locked settings),
- API-first runtime behavior inside each MCP.

## Decision

Adopt a **Shared Settings Shell** architecture:

1. Build a separate local shell process/UI in the `homebrew-taps` repository (`mcp-settings-shell`) that owns the browser UI.
2. Shell header contains MCP selector (dropdown/tabs).
3. Shell discovers and hooks into **running MCP servers** through service discovery.
4. Each MCP contributes a machine-readable settings manifest (schema + metadata) through discovery/capabilities handshake.
5. Shell renders forms from manifest and writes settings to per-MCP shared config files.
6. Each MCP reads only its own shared settings file at runtime and enforces policy server-side.
7. Shared shell and each MCP use cross-process file locks for reads/writes.

## Why this decision

- Keeps UX consistent as MCP count grows.
- Avoids each MCP maintaining its own full UI stack.
- Preserves independent MCP runtimes while centralizing settings presentation.
- Enforces settings/policy at server runtime, not just in UI.

## Architecture sketch

### Shared shell

- Binary: `mcp-settings-shell`
- Config root: per-user (`os.UserConfigDir()/mcp-settings-shell`)
- Responsibilities:
  - discover running MCP instances,
  - fetch MCP manifests over discovery/capabilities,
  - render settings pages,
  - persist settings with locks,
  - launch/reuse singleton UI instance.

### Service discovery (target model)

- Discovery source is externalized in `homebrew-taps` shell (not hardcoded per MCP).
- Shell resolves active MCP endpoints and metadata:
  - `mcp_id`
  - connection endpoint/transport
  - process health/state
  - capabilities/settings-manifest availability
- Shell only displays MCPs that are running and discoverable.

### Per-MCP contract additions

Each MCP exposes:
- `settings_manifest_version`
- `settings_manifest` containing:
  - `mcp_id`
  - `display_name`
  - `settings_schema` (field types, defaults)
  - `locked_settings`
  - `blocked_tools` policy schema
  - `storage_file` relative path

### Runtime enforcement

Each MCP must enforce:
- blocked tools policy in tool dispatch,
- locked settings on save paths,
- safe defaults when settings file missing/corrupt.

## Alternatives considered

### A) Keep fully separate UI per MCP
- Pros: simplest initial implementation.
- Cons: duplicated UI logic, inconsistent UX, hard to scale operationally.

### B) Shared library only (no central shell)
- Pros: less process complexity.
- Cons: still many independent UI servers and weak global discoverability.

### C) Cloud-hosted settings dashboard
- Pros: centralized management.
- Cons: violates local-first/privacy assumptions and adds remote dependency.

## Consequences

### Positive
- Better long-term maintainability.
- Clear extension path for future MCPs.
- Stronger policy consistency.

### Negative
- Requires a discovery protocol/manifest contract.
- Adds one more local process/binary.
- Migration work from per-MCP UI to shell-driven UI.

## Rollout plan

1. Keep current `freelancer-mcp settings` UI as interim implementation.
2. Introduce/standardize MCP settings manifest in `get_mcp_capabilities`.
3. Implement discovery client in `homebrew-taps` shell for active MCPs.
4. Render shell header from discovered running MCPs.
5. Switch `freelancer-mcp settings` command to delegate/open `homebrew-taps` shell when available.
6. Remove duplicated per-MCP UI rendering once shell is stable.

## Open questions

1. Discovery protocol details: source of truth for running MCP endpoints?
2. Should shell edit PAT sources or keep PAT env/keyring-only?
3. How should role-based visibility be represented in manifests?
4. Do we need per-workspace overlays in addition to per-user shared settings?
