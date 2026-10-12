# Security policy

## Supported versions

| Version | Supported |
|---------|-----------|
| `v2.x` (`…/workflow-models/v2`) | ✅ Active |
| `v1.x` (`…/workflow-models`) | ⚠️ Superseded — upgrade to `v2` |

Fixes ship on the latest `v2.x` tag. When a new major line ships, the previous major receives security fixes only for six months. Consume the latest tag of the current major (see [VERSIONING.md](./VERSIONING.md)).

## Reporting a vulnerability

**Do not open a public GitHub issue for security vulnerabilities.**

Email: **vijay@bcbpsolutions.com**
Subject: `[workflow-models] Security vulnerability`

Include in your report:

- Description of the vulnerability and the affected component (`ExpandCalls`, `ExternalWaits`, `NodeKey`, a wire type or JSON tag, the BPMN allowlist, a golden plan, the CI/release pipeline, etc.)
- The version(s) affected
- Steps to reproduce — a minimal Go test or a JSON collaboration is sufficient
- Potential impact (unbounded memory or CPU in a consumer, a panic, a wrong node key or department binding, a tampered release, a supply-chain path, etc.)
- Suggested fix or patch (if any)

### Response timeline

| Step | Target |
|------|--------|
| Initial acknowledgement | 48 hours |
| Severity assessment | 5 business days |
| Patch release (critical/high) | 14 days |
| Public disclosure | After patch ships |

We follow responsible disclosure. Reporters will be credited in release notes unless anonymity is requested.

## Scope

Areas of particular sensitivity in this library:

- **`dsl.ExpandCalls`** — the one code path whose cost depends on its input: nested calls multiply. It runs on every plan both services decode, so an input that makes it loop, panic, or allocate beyond its stage budget is in scope. Guards: `ErrNoStageBudget` (no unbounded mode), `ErrPlanTooLarge`, call-cycle detection, `FuzzExpandCalls`.
- **Department binding and assignees** — `ExpandCalls` binds a called department to a caller's IAM department and applies call-site default users. An input that binds a department the caller does not own, or assigns a task the called plan does not have, without being refused, could route work to the wrong department or user.
- **Node keys** — tasks, default assignees, `override_map` entries and outside waits are keyed by `NodeKey`/`BoundaryWaitKey`. A collision between two distinct tasks' keys would let one task's assignment or answer reach another.
- **Shared state** — an exported value one importer could change for another (the BPMN allowlist is returned as a copy for this reason; so are the goldens).
- **Supply chain** — the root module has no dependencies; `tools/` (golangci-lint) never ships. A path by which a dependency, CI action or release artifact could be substituted is in scope: actions are pinned to commit SHAs, and each release's `checksums.txt` is Cosign-signed and verified before publishing.

Out of scope: vulnerabilities in `workflow-definition-service`'s or the Execution Service's own decode, validation and authorization logic — report those against the consuming service. Bounding untrusted JSON (size, depth, field counts) is the consumer's responsibility (below).

## Trust model and known limitations

This module is **passive**: JSON-tagged Go structs, string discriminators and pure functions. It performs no I/O, opens no network connections, executes no external code, and holds no secrets or credentials — a materially smaller attack surface than the sibling libraries (`platform-events`/`platform-pgcommon`/`platform-gincommon`), which publish to SNS/SQS or connect to Postgres.

| Assumption | Implication |
|-----------|-------------|
| This module never decodes untrusted JSON itself | Decoding happens in the consuming service (Definition or Execution); bounding payload size, nesting depth and field counts, and enforcing the decode policy (unknown variant or `exec.` key → hard error), is the consuming service's responsibility. |
| Struct field values are opaque strings and enums | Beyond Go's type system, the only checks are `ExpandCalls`'s structural ones (plan references, cycles, bindings, assignees, boundaries, a stage budget); a malicious `Extras`/`IOMapping` value is a consuming-service concern. |
| The plan's producer is Definition's compiler | A plan that reaches a consumer is expected to come from a published version; `ExpandCalls` still refuses a structurally broken one rather than trusting it. |
| The budget is the caller's | `ExpandCalls` enforces the budget it is given; a consumer passing an excessive one accepts the corresponding cost. |
