# StackWarden Project Status

Last updated: 2026-12-02

## Current Phase

M2 durable inventory and snapshots remains the accepted phase under D-012. Issue #25 is reviewing D-016 as a candidate roadmap.

## Current `main`

Roadmap documentation was reviewed against `e6b80c2447e97b6d9f0bc08502afda7fd4ef7c1f`, which includes the Go 1.26.11 baseline (PR #32) and the Portainer safeguard (PR #29).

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
- Portainer CE and DDEV catalog entries. Fresh Portainer installs and bundle downloads are blocked. Existing Portainer instances retain status inspection and explicitly authorized uninstall.
- Loopback-only API default with explicit non-loopback opt-in.
- Unix-socket API-to-agent transport with restrictive permissions.
- Versioned read/write route separation.
- Writes disabled by default and Bearer authorization for enabled writes.
- Validated managed tool/template paths and structured command execution.
- Six mandatory CI checks for formatting, static analysis, tests, Linux builds, Windows compilation, and vulnerability scanning.
- Accepted D-012 durable-storage architecture documentation; no database implementation.

## Active / Pending Work

- Issue #23 remains open for implementation of D-012; its acceptance criteria remain binding unless explicitly revised.
- Issue #25 proposes D-016 and the application-centred roadmap. The proposal is awaiting an explicit decision.
- Issue #26 landed in PR #29.
- PR #30 for Issue #27 is a bounded read-only Docker discovery draft based on the landed Go baseline, Portainer safeguard, and roadmap proposal. It remains pending explicit D-016 approval in Issue #25.

## Current Objective

1. Review proposed D-016 without treating it as accepted behavior.
2. Hold the read-only Docker discovery draft pending an explicit D-016 decision.
3. If D-016 is accepted, review a decomposition of Issue #23 into storage/security/audit, desired-state persistence, and inventory-history slices while retaining its acceptance criteria.

## Blockers / Unresolved Items

- Durable persistence is not implemented; current snapshot, port-event, and audit state is still volatile until Issue #23 is complete.
- Authentication/authorization beyond the merged minimal write token is not yet a settled long-term design.
- Deployment/service model (systemd units, package/install flow, upgrade strategy) needs a dedicated design/task.
- The boundary between supported remediation actions and observation-only features needs to be expanded deliberately, not ad hoc.
- Remote host enrollment/authentication and the eventual trigger for moving beyond single-instance SQLite remain deferred decisions.
- D-016 approval and the exact product boundary remain pending review.
- DDEV remains an enabled privileged installer and needs a separate supply-chain and lifecycle review.
- Installer Compose operations are coupled to HTTP request lifetime and buffer command output before trimming; correction requires a dedicated design beyond the scoped Portainer gate.
- Existing ownership of ports 80/443 must be detected before any future Caddy work; automatic replacement of another reverse proxy is prohibited by the proposal.

## Next Recommended Action

Review D-016 in Issue #25. Hold Issue #27 pending that decision. Docker mutation and application reconciliation require separate review of the storage, authentication, and audit foundations.
