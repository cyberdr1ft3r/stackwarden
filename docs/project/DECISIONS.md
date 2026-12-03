# StackWarden Decisions

Last updated: 2026-12-03

Accepted decisions are append-oriented. Do not rewrite history to make a later decision look original; supersede older decisions explicitly.

## D-001 - Security-first control plane

Status: Accepted

StackWarden is a security-first server visibility and operations control plane, not a generic server dashboard.

The product progression is:

`discovery -> snapshot -> drift -> exposure -> policy`

## D-002 - UI has no direct host authority

Status: Accepted

The browser/UI is presentation and interaction only. Privileged OS operations must not be implemented in the browser or by bypassing the API/agent boundary.

## D-003 - API is the policy boundary

Status: Accepted

The API is responsible for externally facing policy enforcement, validation, authorization/authentication as applicable, audit recording, and mediation of agent actions.

## D-004 - Agent is the privileged execution boundary

Status: Accepted

The agent is the component permitted to perform privileged host inspection/actions. Because its compromise has high impact, its interface must remain narrow and local/private.

## D-005 - No arbitrary remote shell surface

Status: Accepted

StackWarden must not expose arbitrary shell/command execution through the management plane. Host mutations should use structured argv and allowlisted/catalog-defined operations with validated inputs.

## D-006 - Read before write

Status: Accepted

Observation/read functionality is the foundation. Write/remediation capabilities must be treated as higher risk, deliberately enabled, validated, audited, and bounded.

## D-007 - Private/local management by default

Status: Accepted

Management interfaces should be local/private by default. Remote use should prefer SSH tunnels, private networking, or an explicitly secured reverse proxy rather than simply opening management ports to the Internet.

## D-008 - Linux primary; preserve Windows visibility

Status: Accepted

Linux is the primary managed-server target. Existing Windows metrics/port observation is supported behavior and should not be broken without an approved decision.

## D-009 - Shared catalog controls supported tool actions

Status: Accepted

Supported third-party tool operations are described through shared catalog metadata. Tool-specific install/status/uninstall behavior must stay explicit and reviewable; new tools do not become an excuse for general command execution.

## D-010 - Project memory lives in Git

Status: Accepted

Project objectives, current state, decisions, risks, roadmap, and next-agent handoff are maintained in repository files. Meaningful Codex tasks must read and update them when state changes.

## D-011 - Open PRs are not source-of-truth behavior

Status: Accepted

Open PRs may describe intended direction but are not treated as current product behavior until merged. Status/memory documents must preserve this distinction.

## D-012 - Durable storage architecture

Status: Accepted on 2026-09-04; implementation tracked by Issue #23

The initial durable store is API-owned SQLite for one local managed host. Schema and repository APIs are host-scoped from version 1 to preserve a migration path to multi-host operation.

Complete snapshots reference deduplicated normalized inventory revisions containing listener, minimally described service, and catalog-tool observations. Drift and structured administrative audit events are durable; live metrics, PIDs, raw command output, secrets, environment contents, and unnecessary host fingerprints remain ephemeral.

SQLite uses embedded forward migrations, WAL with full synchronous durability, serialized writes, bounded retention, secure local filesystem permissions, verified backup/restore, corruption refusal, and no silent in-memory fallback. The agent and UI never access the database directly.

Database triggers enforce that every non-null drift snapshot reference belongs to the event's required host while independent snapshot foreign keys use `ON DELETE SET NULL` for pruning. Administrative audit events use phase checks and partial unique indexes so each request has one requested row and at most one terminal row (`completed` or `failed`, never both).

Durable audit is limited to authorized state-changing and explicit system administrative operations; routine reads and authorization denials remain ephemeral. Audit retention enforces both 90 days and 10,000 bounded request groups database-wide. Startup and hourly maintenance prune audit, drift, snapshots, and orphan revisions independently of agent/snapshot health, with bounded transactions and degraded health reporting on failure.

The complete schema, lifecycle, security controls, tradeoffs, and implementation acceptance criteria are in [`docs/architecture/durable-storage.md`](../architecture/durable-storage.md).

## D-013 - Security-baseline interface

Status: Accepted and merged in PR #18

The API binds to loopback by default, and a non-loopback bind requires explicit opt-in. API-to-agent traffic uses a local Unix socket with restrictive directory/socket permissions.

Read operations use `/v1/read/*`. State-changing operations use `/v1/write/*`, remain disabled by default, and require server-side Bearer authorization when enabled. The static UI may hold the write token only in page memory and must not persist or log it.

Legacy compatibility may expose read-only aliases, but no legacy or alternate write endpoint may bypass the centralized write gate.

## D-014 - Required CI quality gates

Status: Accepted and merged by Issue #21 / PR #22

Pull requests and pushes to `main` must run stable, separately named checks for Go formatting, `go vet` across every maintained module, tests, Linux builds, compile-only Windows compatibility, and `govulncheck`.

Workflows use read-only repository permissions, require no production secrets, avoid privileged/deployment behavior, and pin trusted actions to immutable commits. Branch protection must require the stable checks after the workflow is merged.

## D-015 - Patched Go toolchain baseline

Status: Accepted and merged by Issue #21 / PR #22

StackWarden requires Go 1.25.13 or newer. CI pins Go 1.25.13 so formatting, analysis, tests, builds, Windows compilation, and vulnerability results are reproducible.

Go 1.22 is no longer a supported build baseline because current `govulncheck` identifies reachable standard-library vulnerabilities that are fixed only in maintained Go releases.

### D-015 update - Go 1.26.11

Ali approved this toolchain update on 2026-12-02. Go 1.26.11 is the minimum for the workspace and its three modules and the exact CI pin for all six gates. Go 1.25 has left upstream security support, and the Go 1.25.13 pin produces reachable standard-library findings in the mandatory scan. This update retains all D-014 checks, including `govulncheck@v1.7.0`. D-016 remains a separate proposal.

## D-016 - Application-centred single-server scope

Status: Accepted on 2026-12-03 by Ali for product direction and the bounded read-only Docker inventory in PR #30. Originally proposed on 2026-10-28. Discussion remains in [Issue #25](https://github.com/cyberdr1ft3r/stackwarden/issues/25).

Applications and websites are the primary operator view. The first implementation authorized by this decision is read-only Docker inventory through the local agent. It grants no authority to mutate or adopt containers, deploy workloads, or expose a raw Docker proxy.

The original proposal below records potential later work. Each deployment, reconciliation, secret handling, authentication, and proxy capability requires separate review and approval of its prerequisites and host-safety controls.

StackWarden would become a lightweight, single-server, application-centred Docker hosting and security control plane. Applications and websites would be the primary operator view, with current services, health, domains, observed exposure, drift, and audit forming the security-focused differentiation.

The proposed runtime boundary remains browser -> Go API -> local Unix-socket agent -> Docker/OS. Docker access would stay inside the agent and remain independently constrained there. Deployment would use a typed, validated `AppSpec` and desired-state reconciliation rather than arbitrary Compose or shell input. Initial deployment would prefer prebuilt immutable image digests; later source deployments would use external GitHub/GitLab CI and registries rather than local image builds.

The proposal includes multi-service applications and persistent volumes, including application databases. Caddy is a direction, not an approved automatic migration: existing ownership of ports 80/443 must be detected and another reverse proxy must never be replaced automatically.

Proposed v1 exclusions are mail/DNS hosting, reseller/billing features, Kubernetes or multi-host orchestration, arbitrary terminals, local image builds, and adopting unmanaged workloads.

D-016 supersedes the earlier inventory-only sequencing within the accepted scope above. D-001 through D-015 remain binding, including the D-012 storage integrity and safety requirements. Issue #23 remains open with all of its acceptance criteria.
