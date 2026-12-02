# StackWarden Project Status

Last updated: 2026-12-02

## Current Phase

M2 durable inventory and snapshot architecture.

## Current `main`

The Go 1.26.11 baseline landed in PR #32 at `5eaa52f9e3c1ebd05baab1d281fafccc3e9b8f52`.

Implemented on `main`:

- Go API, Go agent, shared Go package, static HTML UI.
- Root Go workspace and Makefile.
- API/agent health and version endpoints.
- Linux and Windows host metrics.
- Linux and Windows listening-port visibility.
- In-memory API audit log (recent events only).
- In-memory port snapshots and opened/closed/exposure event tracking.
- Shared tool catalog.
- Server-side tool installation staged under `/var/lib/stackwarden/tools/<id>/`.
- Tool status and uninstall support.
- Portainer CE and DDEV catalog entries.
- Loopback-only API default with explicit non-loopback opt-in.
- Unix-socket API-to-agent transport with restrictive permissions.
- Versioned read/write route separation.
- Writes disabled by default and Bearer authorization for enabled writes.
- Validated managed tool/template paths and structured command execution.
- Fresh Portainer server installs and bundle downloads are blocked. Existing deployments retain status inspection and explicitly authorized uninstall.
- Six mandatory CI checks for formatting, static analysis, tests, Linux builds, Windows compilation, and vulnerability scanning.

## Active / Pending Work

- Issue #20 and PR #18 are complete and merged on `main`.
- Issue #21 and PR #22 are complete and merged; the `Protect main` ruleset requires all six CI checks.
- D-012 now selects API-owned SQLite and a host-scoped schema for the first single-host durable store.
- Issue #23 tracks implementation of the accepted durable-storage architecture.

## Current Objective

1. Review the proposed roadmap through Issue #25.
2. Implement the accepted architecture through Issue #23.
3. Build the drift and exposure models on durable snapshots.

## Blockers / Unresolved Items

- DDEV remains an enabled privileged installer and needs a separate supply-chain and lifecycle review.
- Durable persistence is not implemented; current snapshot, port-event, and audit state is still volatile until Issue #23 is complete.
- Authentication/authorization beyond the merged minimal write token is not yet a settled long-term design.
- Deployment/service model (systemd units, package/install flow, upgrade strategy) needs a dedicated design/task.
- The boundary between supported remediation actions and observation-only features needs to be expanded deliberately, not ad hoc.
- Remote host enrollment/authentication and the eventual trigger for moving beyond single-instance SQLite remain deferred decisions.

## Next Recommended Action

Review the roadmap proposal in Issue #25. Keep Issue #27 draft pending D-016 review. Issue #23 remains the implementation task for D-012.
