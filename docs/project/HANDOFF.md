# StackWarden Handoff

Last updated: 2026-12-02

## Next concrete engineering task

Review proposed D-016 in [Issue #25](https://github.com/cyberdr1ft3r/stackwarden/issues/25) and record the decision. PR #30 for [Issue #27](https://github.com/cyberdr1ft3r/stackwarden/issues/27) remains draft pending that decision. Before landing it, require all six checks on the current base, and confirm Docker discovery still uses one bounded read-only request through the local agent.

The following implementation plan remains scoped to [Issue #23](https://github.com/cyberdr1ft3r/stackwarden/issues/23) and the accepted D-012 criteria.

## Read first

- Issue #23 and all comments.
- `docs/architecture/durable-storage.md`
- `AGENTS.md`
- `PROJECT_MEMORY.md`
- `docs/project/STATUS.md`
- `docs/project/DECISIONS.md`
- `docs/project/RISKS.md`
- `docs/project/ROADMAP.md`
- `docs/vision.md`
- `docs/threat-model.md`
- `.agents/skills/project-memory/SKILL.md`
- `.agents/skills/security-boundary/SKILL.md`

## Required implementation sequence

1. Add the API storage/repository boundary and select a reviewed pure-Go SQLite driver.
2. Add secure path/bootstrap handling and embedded checksum-verified migrations.
3. Implement the host, revision, snapshot, listener, service, tool, drift, and audit schema.
4. Add the single-flight API snapshot scheduler, persist complete normalized snapshots atomically, and deduplicate revisions without coupling history mutation to live read requests.
5. Add bounded history queries, retention/pruning, backup/restore validation, corruption refusal, and safe shutdown.
6. Integrate handlers without changing route authorization or response compatibility.

## Completion conditions

- Every acceptance criterion in Issue #23 and the D-012 architecture is tested.
- No Bearer token, credential, environment content, request body, PID, raw command output, or automatic host fingerprint is persisted.
- Migration, rollback, concurrency, retention, indexed query, restart, backup/restore, corruption, permission, and path/symlink tests pass.
- Database tests reject cross-host drift snapshot references, reject dual audit terminal outcomes, accept both valid terminal sequences, and preserve drift events/host IDs when snapshot pruning nulls references.
- Audit tests enforce age/count and byte-length limits, atomic request-group pruning, stale-pending completion, and durable state-changing operations while routine reads remain ephemeral.
- Maintenance tests prove startup/hourly bounded pruning continues during agent and collection failure and exposes degraded health/fail-closed behavior on errors.
- Linux behavior remains functional; Windows agent/API code compiles without execution.
- All six mandatory CI checks pass.
- Project memory describes persistence as current behavior only after the implementation PR merges.
