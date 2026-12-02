# StackWarden Threat Model

Last updated: 2026-12-02

## Scope

StackWarden is a management plane with a privileged host agent. The main security objective is to prevent a visibility/remediation tool from becoming an easier path to host compromise.

## Assets

- Managed host integrity and availability.
- Root/privileged execution capability of the agent.
- Host inventory, ports, processes, metrics, and operational state.
- Credentials/tokens used to authorize management actions.
- Audit and drift history.
- Third-party tool/package installation trust.

## Trust boundaries

```text
Untrusted/less-trusted browser/network
            |
            v
      [ API boundary ]
            |
            v
     local agent channel
            |
            v
     [ Agent boundary ]
            |
            v
       Managed host
```

### Browser to API

Treat browser input as untrusted. Client-side validation is convenience only. Authorization and validation belong on the API.

### API to agent

This is a high-value boundary. The agent should be reachable only through a local/private mechanism and should expose narrowly defined operations rather than a generic command interface.

### Agent to OS / third parties

Commands, filesystem writes, package managers, Docker/Compose, repositories, and downloaded artifacts cross into privileged or external trust domains. Inputs must be explicit and bounded.

## Primary threats

### T-001 - Remote takeover through exposed management endpoints

An attacker reaches the API or agent from an untrusted network and invokes privileged actions.

Required controls:
- Local/private bind defaults.
- No public agent listener by default.
- Explicit secure remote-access pattern.
- Authentication/authorization for writes.
- Deny/disabled-by-default mutations.

### T-002 - Arbitrary command execution

A tool ID, option, path, or other input is composed into a shell command and results in arbitrary host execution.

Required controls:
- No generic command endpoint.
- Avoid shell-string execution.
- Structured argv.
- Allowlisted/catalog-defined operations.
- Strict identifier/input validation.

### T-003 - Path traversal / filesystem escape

An attacker controls an identifier or path that causes writes/deletes outside StackWarden-managed directories.

Required controls:
- Restricted identifier character sets.
- Clean/resolve paths.
- Verify target remains under expected base.
- Safe file/directory permissions.

### T-004 - Authentication bypass on alternate routes

A new protected write route is added while an old/legacy route remains reachable without the new middleware.

Required controls:
- Centralized route/middleware design.
- Negative tests for legacy/alternate paths.
- Route inventory review whenever namespaces change.

### T-005 - Token/secret leakage

Management credentials appear in logs, audit events, command output, Git, process arguments, or UI errors.

Required controls:
- Never commit secrets.
- Avoid logging auth headers/tokens.
- Redact sensitive outputs.
- Prefer secure environment/file handling over CLI arguments when feasible.

### T-006 - Privilege escalation through installer behavior

A catalog installer invokes package managers, scripts, Docker images, or repositories that have broader effects than intended.

Required controls:
- Explicit sources and commands.
- Platform checks.
- Reviewed catalog metadata.
- Timeouts/bounded output.
- Avoid user-controlled repository/script URLs.

### T-007 - Unsafe uninstall/destructive action

An uninstall path deletes operator data or unrelated services.

Required controls:
- Scope uninstall to assets StackWarden created/manages.
- Separate application removal from destructive data deletion when relevant.
- Make destructive behavior explicit and test it.

### T-008 - Lost forensic/drift history

In-memory audit/snapshot history disappears on restart, weakening security analysis.

Required control direction:
- Durable state after persistence architecture is explicitly decided.

### T-009 - CSRF/browser-origin abuse once writes exist

If browser sessions/cookies are introduced later, an attacker may trigger management actions through a victim browser.

Required future controls:
- Appropriate SameSite/CSRF/origin protections based on the eventual auth model.
- Do not assume Bearer-token and cookie-session threat models are interchangeable.

### T-010 - Multi-user privilege confusion

If StackWarden grows beyond a single trusted operator, insufficient role/action separation could expose high-risk operations.

Required future control:
- Explicit identity/role/permission architecture before multi-user management is claimed supported.

### T-011 - Durable inventory disclosure, tampering, or loss

Persisted listeners, services, tools, drift, and audit history reveal security posture and influence operator decisions. Insecure files, unsafe migrations/backups, corruption, or silent recreation could disclose or destroy that evidence.

Required controls:
- API-only database ownership and strict local path/permission validation.
- No tokens, credentials, environment contents, raw command output, or unnecessary host fingerprints.
- Transactional checksum-verified migrations and atomic snapshot/drift writes.
- Finite retention, verified backup/restore, corruption refusal, and safe shutdown.
- No SQLite use over shared/network filesystems or from multiple API processes.

### T-012 - Docker-socket authority exposed through product features

The local Docker socket is effectively host-level authority. A Portainer installation, raw proxy, remote socket selector, or overly broad agent API could turn StackWarden into a host-compromise path.

Required controls:
- Keep Docker access exclusively inside the local agent at a fixed Unix socket.
- Allowlist exact read-only inspection operations separately from any future mutations.
- Block unsafe new Portainer installation at API/catalog and agent boundaries.
- Never expose raw Engine responses, Exec, arbitrary Docker paths, or client-selected daemon URLs.

### T-013 - Discovery metadata causes false trust or disclosure

Compose labels and other Docker metadata can be attacker-controlled, malformed, excessive, or secret-bearing. Published ports do not prove Internet reachability.

Required controls:
- Bound response header and body bytes, container and port counts, concurrency, time, and string lengths.
- Return only typed minimal fields; exclude environment, mounts, private labels, credentials, raw JSON, and unnecessary host fingerprints.
- Preserve unknown/unavailable/partial states and unattributed containers.
- Treat grouping labels as hints only; never infer ownership or adoption.

### T-014 - Application reconciliation expands into arbitrary execution

A future user-supplied deployment format could smuggle shell commands, arbitrary Compose, privileged mounts, host networking, or secrets into the agent.

Required controls if D-016 is accepted:
- Use a narrow versioned `AppSpec`, strict rejection of unknown/unsupported fields, immutable image digests, and explicit resource bounds.
- Enforce safety independently at API and agent boundaries.
- Keep secret values out of ordinary API/storage/log surfaces.
- Detect 80/443 ownership and never replace another reverse proxy automatically.

## Security invariants

These should be treated as regression-sensitive:

- UI never directly controls the OS.
- Agent is not a generic remote shell.
- Writes are more restricted than reads.
- Public management exposure is never the default.
- Input-controlled command strings are prohibited.
- Managed filesystem paths cannot escape their base.
- Secrets do not enter repository history or audit output.
- Open PR behavior is not assumed deployed/merged.

## Review requirements for privileged changes

Any PR touching agent actions, installers, networking, auth, paths, or write APIs should document:

- Threat/boundary affected.
- Safe default.
- Denied/malicious cases tested.
- Manual verification if OS behavior is environment-specific.
- New/changed risks in `docs/project/RISKS.md`.

## Current security baseline

Current `main` includes the Issue #20 baseline: loopback API default, Unix-socket agent transport, read/write route separation, write-disabled-by-default behavior, Bearer checks for enabled writes, managed-path validation, and structured command execution.

These controls remain regression-sensitive. Issue #21 / PR #22 added six mandatory CI checks enforced by the `Protect main` ruleset.

D-012 defines the next storage boundary: API-owned SQLite with minimized host inventory, durable drift/audit evidence, strict filesystem controls, and no secret persistence. Storage remains unimplemented until Issue #23 is complete.

Proposed D-016 adds an application-centred Docker direction but is not accepted or implemented. Issues #26 and #27 are deliberately bounded security/discovery work: they must not create ownership, deployment, adoption, or generic Docker authority.
