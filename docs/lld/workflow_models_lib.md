> **Note:** This is the in-repo copy of this document. It is kept content-identical to the design repo's published copy, allowed to differ from it only on embed-vs-link mechanics — never on content.

# Workflow Models Shared Library — Low-Level Design

## Tender Management SaaS Platform — Workflow Subsystem

| Field | Value |
|---|---|
| Document type | Low-Level Design (LLD) |
| Library | `workflow-models` (shared compiled-plan DSL and discriminators) |
| Go module | `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2` (Go 1.26.9) |
| Packages | `pkg/dsl`, `pkg/dsl/dsltest` (test data), `pkg/enums` |
| Status | `v2.1.0` is the latest release (the shared branch-condition parser and department role levels in the goldens); both services pin `v2.1.1-rc.1`, `v2.1.0` plus a shorter allowed-elements list (§1.2) |
| Producer | `workflow-definition-service` (BPMN compiler) |
| Consumer | Execution Service (`workflow-execution-service`) |
| Supersedes | `compiled_plan_contract.md` (`platform-workflow-dsl`) (§1.5) |
| Sibling LLDs | `definition_service.md`, `execution_service.md`, `workflow_connectors.md` |
| Sibling libraries | `platform-events`, `platform-pgcommon`, `platform-gincommon` (CI and release follow `platform-pgcommon`, §10) |
| Deployment stage | Not deployed — a library; consumers pin a git tag through the Go module proxy (§11) |

### Revision history

Newest first. Rows up to rev 2.19 cite the section numbers of the pre-2.20 layout; Appendix B maps them to the current sections.

| Rev | Date | Change |
| --- | --- | --- |
| 2.37 | 2026-12-16 | **Built with Go 1.27.5, and an OWASP scan** (§10.2, §10.4, §11.2, §12). The `toolchain` line builds and tests the library with Go 1.27.5; the `go` directive, a consumer's minimum, stays at 1.26.9. CI and the release run OWASP Dependency-Check on `go.mod`. No type, behaviour or wire change. |
| 2.36 | 2026-11-03 | **The consumers' pin is `v2.1.1-rc.1`** (header, §1.2, §13). Definition and the Execution Service pin the release candidate of `v2.1.1`, which is `v2.1.0` plus the shorter allowed-elements list (rev 2.35); the status keeps naming `v2.1.0` as the latest release until `v2.1.1` is tagged. |
| 2.35 | 2026-11-03 | **The allowlist holds only accepted elements** (§4.6). `eventBasedGateway` and `intermediateCatchEvent` are removed from it: Definition refuses both as planned and not yet implemented, yet the allowed-elements route, which serves this list, showed them to designers as allowed. Release `v2.1.1`; the status keeps naming `v2.1.0` until the tag is cut. |
| 2.34 | 2026-10-21 | **`v2.1.0` is the latest release** (header, §1.2). The status names `v2.1.0`, tagged on `main`, where it named `v2.0.2` and the candidates `rc.1` to `rc.3`; the services pin `v2.1.0-rc.3`, whose code is `v2.1.0`'s. No type, behaviour or wire change. |
| 2.33 | 2026-10-21 | **The goldens carry department role levels** (§1.2, §9.3, header). Every human task in the three golden plans has `preparator`, `reviewer` or `approver` as its role, where they carried `engineering`, `ops` and `checker`: the services refuse any other role, because Org & Membership accepts only those three levels. Only `role` values change; no type, behaviour or wire change. The services pin `v2.1.0-rc.3`. |
| 2.32 | 2026-10-19 | **Status follows the tags** (header, §1.2, §13). The status named `v2.0.2` as the latest tag and `v2.0.1` as the consumers' pin; the services pin `v2.1.0-rc.1`, the candidate that carries rev 2.31, and `v2.1.0-rc.2` adds only a design-copy check. No type, behaviour or wire change. |
| 2.31 | 2026-10-13 | **A shared branch-condition parser** (§2.1, §5.7, §5.8). `ParseCondition` and `Condition.Matches` define the one condition form a branch may carry, `[= ] field (=\|==\|!=) literal`, so Definition's validator and the Execution Service's gateway agree on it: the documented `= decision = "bid"` evaluates, a literal containing `==` is not mis-split, numbers compare as numbers, and any other form is refused at publish. `ErrInvalidCondition` is new. Additive: no type or wire change. `dsltest`'s flow-order golden carries `= decision = "review"`. Ships in the next minor release. |
| 2.30 | 2026-10-13 | **`v2.0.2` released** (§1.2). A documentation release: revs 2.28–2.29's corrections and the reserved-field and `ExternalWaits` doc comments, with no behaviour, API or wire change. Consumers on `v2.0.1` need not upgrade. |
| 2.29 | 2026-10-13 | **Release-integrity and governance gaps recorded** (§7.3, §9.3, §10.2, §11.2, §12, §13). A review of the repository's settings found: no ruleset protects the release tags (only `main` is covered), the GitHub releases are mutable, and `main`'s required code-owner approval rests on a two-member team. All are now open in §13 with their fixes; §7.3's "tags are never moved" is marked as policy rather than enforcement. §10.2 records the approval rule; §9.3 and the sign-off record that Definition's `TestGolden` reproduces the goldens against `v2.0.1`. The design-repo sync row is reopened for revs 2.28–2.29, and the `go 1.26.9` directive is noted. No type, wire or API change. |
| 2.28 | 2026-10-13 | **Adoption status corrected; a reserved field marked** (§1.2, §4.4, §5.3, §8.2, §13). Rev 2.27 recorded both consumers as on `v2.0.0` and closed their register rows, but neither service's `main` imports the module: the adoptions are open pull requests (Definition #5, Execution #10), now pinning `v2.0.1` so Execution's outside-answer check has the boundary-path fix. The rows are reopened as in review. `ExecutionStep.MessagePaths` is marked reserved — the compiler never produces it and `ExternalWaits` does not read it. `ARCHITECTURE.md`'s outside-waits diagram now shows boundary-path waits before step waits, as the code returns them. No type, wire or API change. |
| 2.27 | 2026-10-13 | **Sign-off recorded** (§13). The register holds no open item: every row is closed or accepted, and the evidence behind the sign-off is stated in §13. No type, wire or API change. |
| 2.26 | 2026-10-13 | **Outside waits in stage boundary paths** (§5.3, §13). `ExternalWaits` walks the `Steps` of a stage's `BoundaryTimer` and `BoundaryMessage`, so a sub-workflow with a message boundary inside such a path is listed; it was missed. Additive, released as `v2.0.1`. The `develop` branch is retired: CI runs on `main`, and the branch-protection row of §13 is gone. §1.2, §4.2, §8.2 and §13 state the current position: Definition and Execution on `v2.0.0`, `IAMDepartmentID` filled by Definition, the register's accepted items named, and the register's settled rows struck through with their closure notes (none deleted), the Dependabot row corrected (`tools/` is never given to Dependabot) and the manual update procedure stated in §3.1. |
| 2.25 | 2026-10-12 | **No-op CI jobs reduced to what the org ruleset requires** (§10.2, §10.6, §11.2, §13). The ruleset on `main` (id 17391267) requires six checks, not seven: `Lint Dockerfile` was never required and is removed from `ci.yml`. `release.yml` drops its `Build image (cache)` and `Smoke tests` placeholders, since tags are not subject to branch protection. `ci.yml` keeps those two as no-ops, depending only on `changes`; Trivy now needs only `validate-test` (Appendix A #17). Documents aligned with the repository's current state: §1.2 and §13 record the merge path through PR #5 and the revisions the design repo's copy lacks; Appendix A gains #17–#18; `README.md`, `ARCHITECTURE.md` and `.claude/CLAUDE.md` were checked claim by claim against the code, Makefile, workflows and tags. No type, wire or API change. |
| 2.24 | 2026-10-12 | **Architecture document and diagram set** (§5.7). `ARCHITECTURE.md` follows the platform services' architecture-document structure, with nine diagrams sourced from `docs/architecture/mermaid/` and kept identical by `make docs-check` (new `docs-mermaid-sync.sh`, run by `Validate / Quality` and the new `docs.yml`). It and the README had said the two packages have no edge; `pkg/dsl` imports `pkg/enums`, as `.go-arch-lint.yml` permits. §5.7 named Definition's task-limit code `BPMN_TASK_LIMIT_EXCEEDED`; it is `TASK_LIMIT_EXCEEDED`. No type or wire change. |
| 2.23 | 2026-10-12 | **Fuzzing, examples and a nil-safe `ExternalWaits`** (§3, §5.3, §9.2). `ExternalWaits(nil)` returns nil, as `ExpandCalls(nil)` returns an error, instead of panicking. New `FuzzExpandCalls` pins that arbitrary input never panics, a successful expansion leaves no `CallPlan` step and the input is never modified; new godoc examples for `ExpandCalls` and `ExternalWaits`. No type or wire change. |
| 2.22 | 2026-10-12 | **Document aligned with the code** (§4.1, §5.3). A field-by-field check of every exported type against the code found two omissions, both in the document: §4.1's table now lists `SchemaVersion` (`schema_version`) and names `CurrentSchemaVersion`, and §5.3 specifies `ExternalWait`'s fields and the order `ExternalWaits` returns them in. No type, wire or API change. |
| 2.21 | 2026-10-12 | **`platform-models` dropped** (§13, Appendix A #1). IAM dropped the planned `platform-models` library without building it, so the naming collision referred to IAM is closed: `workflow-models` keeps its name and remains the one home of the compiled-plan DSL and its discriminators. No type, wire or API change. |
| 2.20 | 2026-10-12 | **Restructured into the platform LLD format, with CI/CD and release documented** (all sections; Appendix B). The document follows the `iam-org-membership` LLD's structure: a metadata table, the revision history first and newest first, a linked table of contents, and numbered sections for overview, responsibilities and boundaries, architecture and package layout, data model, API contract, testing strategy, CI/CD, release, security and the open-questions register. Every paragraph of rev 2.19 is carried over unchanged except where it had gone stale: §1.2 Status (no service pins `v1.4.0-rc.3`; Definition is on `v1.2.0`, Execution does not import the module yet), §3 (the file layout lacked `external.go`, `iomapping.go`, the `doc.go` files, `bpmn_elements.go`, `tools/` and `.github/`), §11.1 (module path `/v2`) and §13 (the `v1.0.0` tag item). New: §2.1, §2.3, §3.1–§3.2, §5.1, §5.4–§5.7, §7.3, §8.2–§8.3, §9.1–§9.2, §9.5, §10 (every workflow, job, gate, script and required check), §11.2–§11.3, §12, Appendix A #12–#16, Appendix B (section map, rev 2.19 → rev 2.20). No type, wire or API change. |
| 2.19 | 2026-10-12 | **Bounded expansion, a read-only allowlist, a documented API** (§2.6, §5, §12). `ExpandCalls` refuses `maxStages <= 0` with the new `ErrNoStageBudget` instead of reading it as "no limit"; Definition's publish and module-contract paths, which passed `0`, pass a budget when they move to `/v2`. `enums.AllowedBPMNElements` becomes a function returning a copy, so no caller can change the list another one reads. Every exported identifier carries a doc comment, enforced by lint. golangci-lint moves to a separate `tools/` module, so the root `go.mod` has no requirements. Part of `v2.0.0`. |
| 2.18 | 2026-10-08 | **Repo scaffold settled** (§12, Appendix B). The scaffold gap list and the readiness checklist are replaced by the scaffold the repo now carries: editorconfig, pre-commit hook, changelog-check workflow, CI on `develop`. No type or wire change. |
| 2.17 | 2026-10-08 | **A boundary carries the whole path it leads to** (§2.3, §2.5, §2.6). A boundary named only the department it moved to, so a path of several tasks, lanes or gateways ran its first department alone and the flow then went on as if the host had finished. `BoundaryTimer`, `MessagePath`, `TimerPath` and `ErrorPath` gain `Steps`, the path's steps in order, and `BoundaryID`. `ExpandCalls` scopes and walks them like any other steps. The boundary types now hold slices, so they are no longer comparable with `==`. An error path matches the error class of a stage that failed inside its call or subprocess. |
| 2.16 | 2026-10-07 | **One input rule for connector and call inputs, and outside waits** (§2.3, §2.5, §2.6). `IOVar` gains `InputValue(vars)` and `OutputKey()`. An input `Source` of `=name` reads the variable `name` and any other text is a literal; an output `Source` names a key of the producer's result, `=` optional. Definition compiles the author's `=tenderId` or literal text unchanged into `Source`, and both consumers read it through these two methods, so a connector or call input no longer comes out empty. `MessagePath` gains `BoundaryID`. `ExternalWaits` and `BoundaryWaitKey` name the receive tasks and message boundaries that only an outside party's answer can complete, once, for both services. Released as `v1.4.0-rc.3`. |
| 2.15 | 2026-10-02 | **One pool runs** (§1, §2.1, §2.2, §2.4, §2.5, §2.6, §4, Appendices A and B). Definition compiles a document's one runnable pool and the processes it calls; outside parties' pools and lanes produce nothing. The collaboration's `messages`, the plan's `ignored`, the department's `ignore` and the step's `call_pool` are removed: nothing produced them but the deleted collaboration compile, and the call-pool admin stub they drove is gone from the Execution Service. The allowed element list admits the diagram-only `textAnnotation`, `text`, `association`, `documentation`, `property`, `dataInputAssociation`, `dataOutputAssociation`, `sourceRef` and `targetRef`. Tagged `v1.4.0-rc.2`. |
| 2.14 | 2026-10-02 | **Exclusive branches carry their steps; departments are lane segments** (§1, §2.2, §2.3, §2.5, §2.6, §2.7, Appendix B). `ExclusiveBranch.Steps` holds a forward branch's work up to the join and is run instead of `Target`: a branch could name only one department and stage, so a call or subprocess on it, a second lane, or an inner gateway had no place in the plan. `ExpandCalls` expands calls inside branch steps, follows `Assignees` paths through them, and checks their boundaries. A `DepartmentDef` is a stretch of one lane on one path, keyed by the lane's name, then `<lane>~<n>`: a department was a whole lane, and running it ran every task in the lane, so a flow returning to a lane, or two branches in one lane, ran tasks out of the order the arrows give. New golden `FlowOrder` (§2.7). §1 and Appendix B name the release. Released as `v1.4.0-rc.1`. |
| 2.13 | 2026-10-01 | **The gRPC link is gone** (§1, §6.1, §11, Appendix B). The two services call each other over internal HTTP, each endpoint specified in an OpenAPI document both test against (`definition_service.md` §3.4, `execution_service.md` §5.3). The compiled-plan read returns the plan as a JSON object and no separate `dsl_schema_version`: `CompiledCollaboration.SchemaVersion` is the one source of the schema version. |
| 2.12 | 2026-10-01 | **Node keys, human tasks and task names are shared** (§2.3). `NodeKey` and `StageDef.CreatesHumanTask` are the one definition of a stage's key and of whether it gets an assignee; Definition and Execution each carried their own copies. `StageDef.Name` carries the task's name, which Definition's node and module-contract reads return; the goldens are re-made with it. §1 and Appendix B name the release. Released as `v1.3.0-rc.3`. |
| 2.11 | 2026-10-01 | **Version and package references current** (§1, §3, §5, Appendix B). §1 Status and Appendix B name `v1.3.0-rc.2`, pinned by both services. §3 reserves `pkg/events` for event payloads shared by both services. §5 lists `AllowedBPMNElements` with the `StageType` constants in `pkg/enums`. |
| 2.10 | 2026-09-26 | **An explicit end for boundaries, assignees by call path, and the goldens re-made** (§2.3, §2.5, §2.6, §2.7). Every boundary — `BoundaryTimer`, `MessagePath`, `ErrorPath`, `TimerPath` — gains `Terminates`, and sets exactly one of it and `TargetDept`; `ExpandCalls` refuses a boundary that sets both or neither. An empty target had meant both "leads to an end event" and "leads somewhere the compiler could not name", so a boundary of the second kind ended its instance silently. `CallPlanStep.Assignees` keys may be a path of calls to a task further down (`Review_Check::Check_Task`), the outermost call's entry winning, so a workflow can name the user of any module task it runs; `ExpandCalls` refuses a path through a call the plan does not make. The goldens are re-made by Definition's publish: node keys name a laneless module by its process id, without its version; every task has a default user, the nested one by path; the module declares and keeps its own message; boundaries to an end event terminate. §1, §3, §4 and §5 again carry the owner's rev-2.4-era simplifications, which the rev 2.7 re-sync had reverted; §4.2 is gone. Rev 2.8's row no longer claims boundaries it did not have. Released as `v1.3.0-rc.2`. |
| 2.9 | 2026-09-25 | **A golden for boundaries on calls** (§2.7). `dsltest.LibraryCallBoundaries`: two calls of one module, one with an interrupting P5D timer boundary and one with an interrupting message boundary fed by a send task, each leading to an end event. Execution runs both, now that it reads ISO 8601 periods and ends a path at a boundary with no target (execution LLD rev 1.61). |
| 2.8 | 2026-09-25 | **Golden plans** (§2.7, §9, §10). New package `pkg/dsl/dsltest` with `LibraryCalls`: the compiled collaboration Definition's publish stores for a workflow calling one library module from two lanes, one call with call-site assignees, the module calling a nested module whose task names nobody. It has no boundary events, which Execution could not run on a call. Definition's golden test writes it and fails when its publish differs; `dsltest`'s own test pins what consumers rely on after `ExpandCalls`; Execution's tests run it. Closes the cross-repo fixture left open when publish began storing a collaboration (definition LLD rev 1.19). |
| 2.7 | 2026-09-24 | **Called processes are referenced, not inlined** (§2.4, §2.5, §2.6). New `ExecutionStep.CallPlan` / `CallPlanStep`: a `callActivity` names a plan of the collaboration, compiled once, and carries its department bindings, call-site assignees and boundary paths. New `ExpandCalls`, the one shared, pure expansion both services run: it turns each call into the `SubWorkflowStep` Execution already interprets, with call-scoped departments (`<NodeID>::<department>`), so two calls of one module give distinct tasks and each bound department carries the caller's IAM department. §2.1 `Plans` includes called processes. §9 and §10 list the new tests and file. The in-repo copy was re-synced from the design copy first; it lacked revs 2.5–2.6. `ExpandCalls` refuses empty and colliding department IDs, bindings to another call's departments and unknown assignee tasks, and counts calls toward its budget. §2.2's `IAMDepartmentID` note and §6.1 were stale and now state the shipped behaviour. |
| 2.6 | 2026-09-10 | The 2 dotted-lowercase `workflow.*` citations renamed to PascalCase, following `execution_service.md` rev 1.45. These are Execution-side wire types this module does not carry — `pkg/events` was removed in rev 2.4 — so this is a citation fix only. |
| 2.5 | 2026-09-10 | The five inbound IAM-owned payload names in §5 corrected from dotted-lowercase to PascalCase (`DelegationStarted`, `DelegationEnded`, `TenantStateChanged`, `UserDeleted`, `UserAvailabilityChanged`), matching IAM's confirmed platform-wide convention and `execution_service.md` rev 1.42. Documentation-only — these payloads are Execution-side and were never in this module. |
| 2.4 | 2026-08-29 | `pkg/events` removed entirely — the `workflow.template.published` event is retired platform-wide (also removed from `workflow-definition-service`, the Execution Service, and `event_consumer`). `TemplatePublishedPayload` and `enums.EventTypeTemplatePublished` no longer exist; the module is now exactly two packages, `pkg/dsl` and `pkg/enums`, with zero edges between them. The event's only real runtime behavior — Execution's compiled-plan cache pre-warm (`execution_service.md` §6.2) — was already dead code before this removal, leaving nothing but payload validation and dedup-recording behind it; judged not useful enough to keep on its own. §3/§4.2 kept as retired stubs rather than renumbered, so every other section's cross-references stay valid; Appendix A rows 4–6 and the affected Appendix B/§11 items marked superseded/N/A accordingly. |
| 2.3 | 2026-08-11 | `automatic_connector_tasks.md` consolidated into `workflow_connectors.md`; the former deleted, the latter's internal sections renumbered. §2.3's `IOMapping.Outputs` citation repointed at the new §6.5 (Runtime Loop) — no field or behavior change, citation-only. |
| 2.2 | 2026-08-11 | Connector-task support added to `pkg/dsl`/`pkg/enums`, closing a gap `automatic_connector_tasks.md` had described conceptually but never given concrete Go field names. §2.3: `StageDef` gains `ConnectorType string` (`connector_type,omitempty`) and `IOMapping *IOMapping` (`io_mapping,omitempty`, reusing §2.5's existing `IOMapping`/`IOVar` shape). §4.1: new `StageTypeConnector = "connector"` constant, sixth member of the `StageType` table. Appendix A gained decision #11 (dedicated field vs. compound-string parsing). Full worker-runtime and connector-catalogue design that consumes these fields now lives in `workflow_connectors.md`. |
| 2.1 | 2026-07-26 | `workflow-models@v0.1.0-beta.1` tagged and consumed by `workflow-definition-service` for integration testing. §8 and Appendix A #8 revised: Definition migrates via **direct reference** to `pkg/dsl`/`pkg/events`/`pkg/enums`, not the type alias originally specified — `compiled_plan.go`/`eventpayloads.go` are deleted outright and every caller (247 occurrences across 27 files) repoints at the module directly, confirmed working end-to-end (`make test`/`make arch-lint`/`make build` all green). This reverses the rev-1.0/2.0 alias decision; the trade-off (wider diff, no indirection layer) was made deliberately, not discovered as a defect in the prior approach. |
| 2.0 | 2026-07-24 | Rewritten into full LLD format: Table of Contents, numbered sections, a field-level table per struct in every package with an explicit "Definition populates it via" / "Execution consumes it via" pair citing real files (`internal/bpmn_compiler/**`, `internal/core/domain/*.go`) and real `execution_service.md`/`definition_service.md` section numbers (corrected two stale citations against the sibling doc's actual current section numbering in the process), a dedicated scope-boundary section (§5), Appendix A (Design Decisions) and Appendix B (Open Items) distilled from the prior revisions' prose, and a new Appendix B.1 (Repo Readiness Checklist) closing a gap analysis against the three sibling platform libraries (`platform-events`/`platform-pgcommon`/`platform-gincommon`) — `workflow-models` is missing `ARCHITECTURE.md`/`CHANGELOG.md`/`VERSIONING.md`/`CONTRIBUTING.md`/`SECURITY.md`/`Makefile`/`.golangci.yml`/`.github/` relative to all three; `docker-compose.yml`/`.env-example`/`Dockerfile` are confirmed not applicable (no I/O surface). No design decision reversed — restructured and cross-referenced against Execution's actual spec sections and Definition's actual current source. |
| 1.1 | 2026-07-21 | Expanded into an implementation-ready spec. Scope correction: `pkg/events`/`pkg/enums` shrink to only what both services genuinely need — one struct (`TemplatePublishedPayload`) and one wire-type constant plus the `StageDef.Type` values; Execution's 18 outbound payloads, its 5 IAM-owned inbound payloads, and their enums (`initiator`, `scope`, `ended_reason`, `direction`) are Execution-only and stay in Execution's own domain package, not this module. Dropped the `Envelope[T]` re-export. Added a concrete package/file layout, Definition Service's migration-to-alias procedure, a per-artifact-class test plan, and a precise statement of what moving to a shared module does and doesn't change about `platform-schemagov`. |
| 1.0 | 2026-07-17 | Initial doc, superseding `compiled_plan_contract.md`. Broadened the shared module from DSL-only (`platform-workflow-dsl`) to DSL + event payload/envelope types + shared enums, renamed `workflow-models`. Carried the DSL decisions (aliasing, `SchemaVersion` + `dsl_schema_version`, `Extras`/`IOMapping` registry + `exec.` prefix + decode policy) verbatim; added `pkg/events` (mirrors both services' AsyncAPI `<Name>Payload` schemas + re-exports `platform-events` `Envelope[T]`), `pkg/enums`, event `.v2` versioning aligned with the AsyncAPI rule, the wire-vs-in-process authority split, and a per-payload golden round-trip drift tripwire. Naming decision (`workflow-models`, not `platform-models`, not `platform-workflow-dsl`) surfaced for review. |

### Table of Contents

1. [Document Overview](#1-document-overview)
2. [Library Responsibilities and Boundaries](#2-library-responsibilities-and-boundaries)
3. [Architecture and Package Layout](#3-architecture-and-package-layout)
4. [Data Model](#4-data-model)
5. [API Contract](#5-api-contract)
6. [Decode Policy and Key Registry](#6-decode-policy-and-key-registry)
7. [Versioning](#7-versioning)
8. [Consumer Integration](#8-consumer-integration)
9. [Testing Strategy](#9-testing-strategy)
10. [CI and Quality Gates](#10-ci-and-quality-gates)
11. [Build Release and Publish](#11-build-release-and-publish)
12. [Security](#12-security)
13. [Open Questions and Sign-off Register](#13-open-questions-and-sign-off-register)
- [Appendix A — Design Decisions](#appendix-a--design-decisions)
- [Appendix B — Section Map (rev 2.19 → rev 2.20)](#appendix-b--section-map-rev-219--rev-220)

---

## 1. Document Overview

`workflow-models` (`github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models`) is the shared Go module carrying every type that crosses the boundary between Definition Service and Execution Service: the compiled-plan DSL and the enum/constant discriminators both sides need. This document specifies the module's contents field-by-field, how Definition's compiler populates each field, and how Execution's design consumes/dispatches on it — the full usage detail on both sides of the boundary, not just what the module contains.

### 1.1 Problem the library solves

Go 1.26, zero external dependencies. Two packages, `pkg/dsl` and `pkg/enums`, plus `pkg/dsl/dsltest`, which holds golden plans for tests (§9.3). It exists to close two structural drift sources that are otherwise kept in sync by discipline, not by the compiler — one of them dormant since `pkg/events` was retired (rev 2.4; §4.7):

1. **The compiled-plan DSL travels as untyped JSON.** The Definition Service's compiled-plan read returns it as a JSON object that its OpenAPI document leaves open (`definition_service.md` §3.4.1). Nothing stops Definition's compiler from adding a BPMN element handler, an `ExecutionStep` variant, or a struct field without Execution ever finding out until an instance fails at runtime. Two drift bugs already exist in the codebase from this class of problem: `eventBasedGateway` silently dropped by XML parsing, and `inclusiveGateway` inconsistently handled across code and documentation.
2. **Event payload structs are hand-mirrored against each service's own AsyncAPI spec.** Execution does this today for its 18 outbound payloads, each hand-matched against its own `api/asyncapi.yaml` by discipline alone with no compiler check between a struct and its governing schema.

Both failure classes are the same shape: a second source of truth kept in sync by discipline. Publishing the real Go structs as an importable module turns a silent runtime surprise into a compile-time error the moment a consumer bumps the dependency.

### 1.2 Status

**Status.** The module is at path `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2`; the latest release is `v2.1.0`, tagged on `main` (§11.2). It adds the shared branch-condition parser (`v2.1.0-rc.1`), a design-copy check (`v2.1.0-rc.2`) and department role levels in the goldens (`v2.1.0-rc.3`) over `v2.0.2`, with no type or wire change. All other work branches from `main`; there is no integration branch. `workflow-definition-service` and the Execution Service pin `v2.1.1-rc.1` (`v2.1.0` plus the shorter allowed-elements list) and pass a 1000-stage budget on every `ExpandCalls` in open, unmerged `feat/service` pull requests (Definition #5, Execution #10); neither service's `main` imports the module yet; both import the module's types directly (§8.1, §8.2).

### 1.3 Relationship to the internal HTTP contracts

**Relationship to the internal HTTP contracts.** The calls between the two services — the compiled-plan read, the archive guard and the pause of a removed member's tasks — are specified in OpenAPI documents each service owns and both test against (`definition_service.md` §3.4, `execution_service.md` §5.3). This module doesn't wrap or duplicate them; it holds the plan's own shape.

### 1.4 Wire vs. in-process authority

**Wire vs. in-process authority.** When the module holds an event, two artifacts must agree: the JSON Schema registered in AWS Glue (the wire contract, governed by `platform-schemagov`, driven off each service's own `api/asyncapi.yaml`) and the Go struct in this module (the in-process contract). The schema stays the cross-language wire authority; the struct is the Go-side compile authority; a golden round-trip test is the tripwire that fails CI if they diverge. No event lives in the module today (§4.7), so this split is dormant rather than active; it would govern whatever event is added next. For the compiled-plan DSL there is no separate wire authority — the wire is an opaque JSON string — so the module's struct is the only authority that exists.

### 1.5 Relationship to `compiled_plan_contract.md`

That doc made the original DSL-half decision (shared module, schema versioning, `Extras`/`IOMapping` registry, unknown-discriminator policy) under the name `platform-workflow-dsl`. This doc supersedes it: the same DSL decisions are carried here verbatim (now as `pkg/dsl`), broadened to also hold event and enum types under the renamed `workflow-models`. `compiled_plan_contract.md` keeps a superseded banner pointing here; no decision from it was reversed — only the name changed and the scope grew.

---

## 2. Library Responsibilities and Boundaries

### 2.1 In scope

- **The compiled-plan DSL** (`pkg/dsl`, §4.1–§4.5): every type Definition's compiler writes into a published version's compiled plan and Execution's workflow function reads back — the full contract, not a curated subset.
- **The shared discriminators** (`pkg/enums`, §4.6): the `StageType` values carried in `StageDef.Type` and the Tier-1 BPMN element allowlist.
- **The few pure functions both services must compute identically** (§5): `ExpandCalls`, `ExternalWaits`/`BoundaryWaitKey`, `ParseCondition`/`Condition.Matches`, `NodeKey`, `StageDef.CreatesHumanTask`, `ExecutionStep.BoundarySteps`, `IOVar.InputValue`/`OutputKey` and `AllowedBPMNElements`. Each exists here because two copies, one per service, had already drifted or would.
- **Golden plans** (`pkg/dsl/dsltest`, §9.3): the compiled collaborations both services test against.

The library performs no I/O, holds no state and has no runtime: it is never deployed, only imported.

### 2.2 Out of scope (owned elsewhere)

The module holds only what both Definition Service and Execution Service actually need — not everything either service happens to touch. Applied strictly:

**Execution's 18 outbound event payloads** (`WorkflowInstanceStarted`/`.paused`/`.resumed`/`.cancelled`/`.terminated`/`.degraded`/`.failed`/`.finished`/`.force-routed`, `WorkflowTaskCreated`/`.claimed`/`.completed`/`.deferred`/`.reassigned`/`.superseded`/`.failed`/`.sla-warning`/`.sla-breached`, per `execution_service.md` §6.4) are consumed by Audit, Notification, Tender, LLM, and the Dashboard Stream Gateway — never by Definition. They stay in Execution's own domain package.

**The 5 inbound payloads Execution decodes that IAM owns** (`DelegationStarted`, `DelegationEnded`, `TenantStateChanged`, `UserDeleted`, `UserAvailabilityChanged`, per `execution_service.md` §6.2) are Execution-only too — Definition never touches them.

**Their enum values** — `initiator` (`admin`/`tenant_state`/`safety_net`/`ooo`/`degraded_recovery`/`override`/`delegation`), tenant `status`, delegation `scope`/`ended_reason`, force-route `direction` — live in Execution's own domain package for the same reason.

**`platform-events`' `Envelope[T]`** is not re-exported (Appendix A #7) — a convenience neither service requires from this module.

A module that quietly grows to hold "everything Execution happens to touch" stops being a compile-time-shared contract and becomes an unversioned dumping ground neither service can safely evolve independently. The module's footprint is deliberate — today it holds exactly `pkg/dsl` (with its test-data package `pkg/dsl/dsltest`) and `pkg/enums`, which holds the `StageType` constants and `AllowedBPMNElements()`.

### 2.3 Ownership split — producer and consumer

| Concern | Owner | Where |
| --- | --- | --- |
| Producing every field of the DSL | Definition Service (BPMN compiler) | each type's **Definition populates it via** paragraph, §4 |
| Consuming every field of the DSL | Execution Service (workflow function) | each type's **Execution consumes it via** paragraph, §4 |
| Decoding untrusted JSON, bounding its size and depth | the consuming service | §6, §12 |
| The `Extras`/`IOMapping` key meanings | Definition and Execution jointly | §6 |
| Call expansion, node keys and outside waits | this library, run by both | §5 |
| Golden plans | written by Definition's golden test, read by Execution's tests | §9.3 |

---

## 3. Architecture and Package Layout

```text
workflow-models/
├── go.mod                          module github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2, go 1.26.9, no requirements
├── go.sum                          empty: the library has no dependencies
├── pkg/
│   ├── dsl/
│   │   ├── doc.go                  package comment
│   │   ├── collaboration.go        CompiledCollaboration, CurrentSchemaVersion
│   │   ├── plan.go                 CompiledPlan, DepartmentDef, VisualElementDef
│   │   ├── stage.go                StageDef, BoundaryTimer, NodeKey, StageDef.CreatesHumanTask
│   │   ├── execution_step.go       ExecutionPlan, ExecutionStep (+ BoundarySteps), ParallelBranch, ExclusiveBranch,
│   │   │                           SubWorkflowStep, CallPlanStep, IOMapping, IOVar,
│   │   │                           MessagePath, ErrorPath, TimerPath
│   │   ├── iomapping.go            IOVar.InputValue, IOVar.OutputKey
│   │   ├── expand.go               ExpandCalls, ErrPlanTooLarge, ErrNoStageBudget, CallScopeSeparator
│   │   ├── external.go             ExternalWait, ExternalWaits, BoundaryWaitKey
│   │   ├── condition.go            Condition, ParseCondition, Condition.Matches, ErrInvalidCondition
│   │   ├── roundtrip_test.go       golden struct↔JSON drift test (package dsl_test)
│   │   ├── expand_test.go          ExpandCalls behaviour (package dsl_test)
│   │   ├── external_test.go        ExternalWaits / BoundaryWaitKey
│   │   ├── condition_test.go       ParseCondition / Condition.Matches
│   │   ├── stage_test.go           NodeKey / CreatesHumanTask
│   │   ├── iomapping_test.go       InputValue / OutputKey
│   │   ├── fuzz_test.go            FuzzExpandCalls (§9.2)
│   │   ├── example_test.go         godoc examples, output checked (§9.2)
│   │   └── dsltest/
│   │       ├── dsltest.go          LibraryCalls, LibraryCallBoundaries, FlowOrder and their files: golden plans (§9.3)
│   │       ├── dsltest_test.go     what consumers rely on in each golden
│   │       └── testdata/           golden JSON, written only by Definition's golden test
│   └── enums/
│       ├── doc.go                  package comment
│       ├── stage_type.go           StageType constants
│       ├── bpmn_elements.go        AllowedBPMNElements()
│       └── enums_test.go
├── tools/                          separate module: golangci-lint (go tool -modfile=tools/go.mod), §3.1
├── .github/                        CI, release, scripts, templates (§10, §11)
├── .githooks/pre-commit           tidy-check, fmt-check, vet, lint
├── docs/lld/                       this document
├── docs/architecture/              README.md (diagram index) + mermaid/*.mmd, embedded in ARCHITECTURE.md
├── .go-arch-lint.yml               package dependency rules (§3.2)
├── .golangci.yml                   lint configuration, doc comments enforced (§5.1)
├── Makefile                        every CI gate runs locally through `make ci` (§10.9)
└── README.md  ARCHITECTURE.md  CHANGELOG.md  VERSIONING.md  CONTRIBUTING.md  SECURITY.md  .editorconfig
```

File split follows the same struct-family grouping `compiled_plan.go` already uses internally (collaboration/plan/stage/step) — a mechanical reorganization into multiple files, not a redesign; each consuming repo's own `go.mod` picks up the module as a single dependency regardless of this internal file count.

### 3.1 Dependencies

The root module has **no requirements**: `pkg/dsl` and `pkg/enums` import only the standard library, and `go.sum` is empty. golangci-lint lives in a separate module, `tools/go.mod` (`make lint` runs `go tool -modfile=tools/go.mod golangci-lint`), because Go treats a `tool` line as an ordinary requirement: in the root `go.mod` it would put the linter's ~200 modules into the module graph of every service that imports this library, where minimal version selection could move that service's own versions of shared modules (`golang.org/x/tools`, `golang.org/x/sys`, …) and its vulnerability scans would report modules it never runs. The module proxy leaves `tools/` out of the module zip; the release source archive (§11.2), Trivy's scan and the SBOM (§10.6) leave it out too. Other tools are pinned and run with `go run …@version` or `go install …@version` and never enter a `go.mod`: govulncheck `v1.1.4`, go-arch-lint `v1.19.0`, apidiff (`golang.org/x/exp/cmd/apidiff`, pinned pseudo-version).

**Dependency updates are manual.** Dependabot is off (`.github/dependabot.yml.disabled`). The root module has no requirements to update. In `tools/`, the linter is bumped only with `go get -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@<version>`; `go get -u tool` is never run, because it moves the linter's transitive dependencies past their pins and breaks its build. Every action stays pinned to a full commit SHA, which the quality gate enforces, and is bumped by hand. `platform-pgcommon` follows the same procedure.

### 3.2 Dependency rules (enforced in CI)

`.go-arch-lint.yml` declares three components and their only permitted edges, checked by `Validate / Test` (§10.5) and `make arch-lint`:

| Component | Path | May depend on |
| --- | --- | --- |
| `enums` | `pkg/enums` | nothing (a leaf) |
| `dsl` | `pkg/dsl` | `enums` |
| `dsltest` | `pkg/dsl/dsltest` | `dsl` |

`depOnAnyVendor: false` and the absence of any requirement (§3.1) mean a new third-party import fails twice: `go mod tidy -diff` (`make tidy-check`) and arch-lint. Test files are excluded from the rules, so `dsl_test` may import `dsltest`.

### 3.3 Repo scaffolding

The repo carries the platform-library scaffold: `README.md`, `ARCHITECTURE.md`, `CHANGELOG.md`, `VERSIONING.md`, `CONTRIBUTING.md`, `SECURITY.md`, `Makefile`, `.golangci.yml`, `.editorconfig`, `.githooks/pre-commit`, `tools/` (a separate module holding golangci-lint, so the root `go.mod` has no requirements and adds nothing to a consuming service's module graph), and `.github/` (`CODEOWNERS`, PR and issue templates, `dependabot.yml.disabled`, and the `ci`, `validate-quality`, `validate-test`, `release` and `changelog-check` workflows). `docker-compose.yml`, `.env-example` and `Dockerfile` do not apply: the module is pure data types with no I/O surface.

---

## 4. Data Model

The compiled-plan DSL, moved field-for-field from Definition's own `internal/core/domain/compiled_plan.go` (byte-identical to the module's copy). Genuinely shared: Definition produces every field below, Execution consumes every field below — this is why the DSL, unlike events, gets the whole type family rather than a curated subset (§2.2).

### 4.1 `CompiledCollaboration`

The top-level entry point: one per published workflow version. A BPMN document runs one pool; outside parties' pools produce nothing (definition LLD §4.1.2).

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `MainPlan` | `string` | `main_plan` | Name of the plan that runs — the Temporal workflow entry point. |
| `Plans` | `[]*CompiledPlan` | `plans` | The main plan and every called process, compiled once and referenced by `CallPlanStep` (§4.5). |
| `SchemaVersion` | `int` | `schema_version` | Major DSL schema version (§7.1); `CurrentSchemaVersion` (`1`) is the version this module writes and reads. |

**Definition populates it via** `CompileForPublish` (`internal/bpmn_compiler/compiler.go`), which compiles the document's one runnable process and each process it calls.

**Execution consumes it via** `GetCompiledPlanActivity`, the workflow function's first activity (`execution_service.md` §2.1, Compiled-Plan DSL Shape) — fetched exactly once per instance and held for the workflow's entire lifetime, which is what makes an in-flight instance immune to a later republish of the same template. `MainPlan` selects which `CompiledPlan` the root workflow function drives. Messages correlate by the names on the stages and paths themselves (`StageDef.Extras["message"]`, `MessagePath.MessageName`).

`SchemaVersion int`: major DSL schema version, stamped on `CompiledCollaboration` by the compiler at publish time (§7.1). Major only — minor/patch revisions are additive-by-convention and never need a discriminator. Consumed by `execution_service.md` §2.5's Factory/Strategy compatibility layer.

### 4.2 `CompiledPlan` / `DepartmentDef` / `VisualElementDef`

One `CompiledPlan` per process that runs: the workflow's, and each module's.

`CompiledPlan`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `Name` | `string` | `name` | Process name — matches `MainPlan` or a `CallPlanStep.Plan`. |
| `TaskQueue` | `string` | `task_queue,omitempty` | Intended to resolve the Temporal task queue this pool's instances run on, tier-routed from the tenant's plan (`wf-queue-default` vs. an isolated `wf-queue-<tenant_uuid>`). |
| `Departments` | `[]DepartmentDef` | `departments` | Every lane segment in this pool: a stretch of one lane on one path. |
| `Execution` | `ExecutionPlan` | `execution` | The step sequence driving the workflow function (§4.4). |
| `VisualElements` | `[]VisualElementDef` | `visual_elements,omitempty` | Diagram-only elements with no execution semantics. |

`DepartmentDef`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `ID` | `string` | `id` | The segment's plan-scoped key: the lane's name for its first segment, `<lane>~<n>` for the n-th. |
| `Label` | `string` | `label` | Human-readable lane name. |
| `IAMDepartmentID` | `string` | `iam_department_id,omitempty` | Meant to carry a real IAM department UUID. |
| `Props` | `map[string]string` | `props,omitempty` | Free-form lane-level properties. |
| `Stages` | `[]StageDef` | `stages` | The segment's tasks, in the order the flow reaches them (§4.3). |

`VisualElementDef`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `Kind` | `string` | `kind` | BPMN element type (e.g. `dataStoreReference`). |
| `ID` | `string` | `id` | BPMN element ID. |
| `Name` | `string` | `name,omitempty` | Human-readable label. |

**Definition populates it via** `bpmncore/compile.go`'s per-pool assembly and `bpmncore/state.go`'s lane segments (`SegmentOf`). A lane marked ignore is an outside party's: its tasks compile to nothing, so it has no department. A segment is a stretch of one lane on one path. The flow starts a new segment when it enters a lane from another lane, a gateway, a subprocess or a call, and a gateway's branch and a boundary's path start their own, so running a department's stages in order runs the tasks in the order the arrows point. `ID` is the lane's `name` for the lane's first segment and `<lane>~<n>` for the n-th; lane names cannot contain `~`, `/` or `::`. `Label` is the lane's `name` and `IAMDepartmentID` the lane's `dept_id` property (`bpmncore/call.go`'s `LaneDeptID`). A module lane without `dept_id` is an open slot whose `IAMDepartmentID` a calling `CallPlanStep` supplies (§5.2), with one binding for each of the lane's segments. `CompiledPlan.TaskQueue` is documented intent only — no compiler logic resolves a tenant's plan tier into a queue name yet (Appendix B).

**Execution consumes it via** `execution_service.md` §3.2 (Worker Topology & Task-Queue Registration) for `TaskQueue` (snapshotted once at instantiation onto `workflow_instance.task_queue`); `IAMDepartmentID` is the field Execution's own `workflow_task.department_id uuid NOT NULL` column depends on; Definition fills it from the lane's `dept_id`.

### 4.3 `StageDef` / `BoundaryTimer`

One `StageDef` per task/stage in a department's lane segment.

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `Type` | `string` | `type` | Stage-type discriminator — `pkg/enums.StageType` values (§4.6). |
| `Activity` | `string` | `activity` | The Temporal Activity name this stage type dispatches to. |
| `NodeID` | `string` | `node_id,omitempty` | BPMN element ID — stable, machine-addressable routing target. |
| `Name` | `string` | `name,omitempty` | The BPMN task's name, for display. |
| `Role` | `string` | `role` | Required assignee role/level for this stage. |
| `DefaultAssignees` | `[]string` | `default_assignees,omitempty` | Compile-time default assignee list. |
| `DueDate` | `string` | `due_date,omitempty` | SLA due-date expression. |
| `FollowUpDate` | `string` | `follow_up_date,omitempty` | SLA follow-up-date expression. |
| `BoundaryTimer` | `*BoundaryTimer` | `boundary_timer,omitempty` | An attached BPMN timer boundary event, if any. |
| `BoundaryMessage` | `*MessagePath` | `boundary_message,omitempty` | An attached BPMN message boundary event, if any. |
| `EngineNote` | `string` | `engine_note,omitempty` | Free-text compiler annotation — e.g. the `UNKNOWN_STAGE_TYPE` explanation (§6). |
| `Extras` | `map[string]string` | `extras,omitempty` | Free-form bag (§6). |
| `IsZeebeUserTask` | `bool` | `is_zeebe_user_task,omitempty` | Zeebe-modeler provenance marker. |
| `ConnectorType` | `string` | `connector_type,omitempty` | Set when `Type` is `enums.StageTypeConnector` — the connector's registered name (e.g. `storage`, `send-email`, `rest-call`), parsed once at compile time from the BPMN `<zeebe:taskDefinition type="connector:<name>"/>` attribute's `connector:` prefix. A dedicated field, not folded into the compound `Type` string, so neither side ever re-parses a prefix — same rationale as `department_id` being a real column (`execution_service.md` §4.3). |
| `IOMapping` | `*IOMapping` | `io_mapping,omitempty` | Input/output variable mapping for a connector-typed stage, from the element's `<zeebe:ioMapping>` — reuses the exact same `IOMapping`/`IOVar` shape an `ExecutionStep` uses (§4.5), not reinvented. `nil` for every non-connector stage type. |

`BoundaryTimer`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `BoundaryID` | `string` | `boundary_id,omitempty` | The BPMN element ID of the boundary event. |
| `Duration` | `string` | `duration` | ISO-8601 timer duration. |
| `Interrupting` | `bool` | `interrupting` | Whether firing cancels the task it's attached to. |
| `TargetDept` | `string` | `target_dept,omitempty` | Department the timer routes to on fire. |
| `Terminates` | `bool` | `terminates,omitempty` | True when the boundary's path leads to an end event before any task: firing ends the path instead of moving to a department. Every boundary — this one, `MessagePath`, `ErrorPath` and `TimerPath` — sets exactly one of `TargetDept` and `Terminates`; `ExpandCalls` refuses one that sets both or neither (§5.2). |
| `Steps` | `[]ExecutionStep` | `steps,omitempty` | The whole path the boundary leads to. When set, an interrupting boundary runs it, in order, in the host's place and then ends its path, so nothing the host would have gone on to runs; a non-interrupting boundary runs it beside the host. When empty, the boundary names only `TargetDept`, whose department runs alone. A path that rejoins the main flow is not carried. `ExpandCalls` scopes it like any other steps of the plan the boundary belongs to, and walks it for calls, outside waits and boundaries (§5.2). |

**Node keys and human tasks.** Specified with the functions that compute them, §5.4.

**Definition populates it via** a small stage-type registry, `internal/bpmn_compiler/stage_types.go`'s `defaultStageTypes()` map (`"prep"`→`PrepActivity`, `"review"`→`ReviewActivity`, `"approve"`→`ApproveActivity`), plus `element/send_task.go`/`element/receive_task.go` for the `send_task`/`receive_task` types. `Name` is the task element's `name`. `IsZeebeUserTask` is set by the parser but has no compiler-side consumer — confirmed inert, write-only (Appendix B). `ConnectorType`/`IOMapping` are populated by the `serviceTask` element handler (`definition_service.md` §4.1.2/§4.1.3.3) — the same handler that produces `Type = enums.StageTypeConnector`.

**Execution consumes it via** `execution_service.md` §2.4 (Stage-Type Dispatch) for `Type`/`Activity`; §2.8 (SLA Semantics) for `DueDate`/`FollowUpDate`, raced against the task's own resolution in a Temporal `Selector`; §2.2 (Boundary Events) for `BoundaryTimer` → `workflow.NewTimer`; §4.3 for `ConnectorType`, snapshotted onto `workflow_task.connector_type` at task creation. `IOMapping.Inputs` applies the same entry-only way a call step's `IOMapping` does (§4.5) — copied into `context_json` before the task is created; `IOMapping.Outputs` is interpreted downstream, by whichever process runs the connector worker (`workflow_connectors.md` §6.5), to decide which of its result fields become which `context_json` variables when it calls the existing task-completion path — Execution itself does not interpret `Outputs`.

### 4.4 `ExecutionPlan` / `ExecutionStep`

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `Steps` | `[]ExecutionStep` | `steps` | The ordered step sequence the workflow function walks. |

`ExecutionStep` — a struct of **mutually exclusive optional fields**, not a tagged union; "which variant" is just "which field is non-nil," already expressed in Go's own type system with nothing further to add:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `Sequential` | `[]string` | `sequential,omitempty` | An ordered list of node IDs to execute in sequence. |
| `Parallel` | `[]ParallelBranch` | `parallel,omitempty` | Concurrent branches (§4.5). |
| `Exclusive` | `[]ExclusiveBranch` | `exclusive,omitempty` | Conditional branches (§4.5). |
| `SubWorkflow` | `*SubWorkflowStep` | `sub_workflow,omitempty` | A nested BPMN subprocess (§4.5). |
| `CallPlan` | `*CallPlanStep` | `call_plan,omitempty` | A call to another plan of the collaboration: a `callActivity` (§4.5, §5.2). |
| `IOMapping` | `*IOMapping` | `io_mapping,omitempty` | Variable input/output declarations (§4.5). |
| `Extras` | `map[string]string` | `extras,omitempty` | Free-form bag (§6). |
| `MessagePaths` | `[]MessagePath` | `message_paths,omitempty` | **Reserved.** Message boundaries attached directly to a step. Definition's compiler never produces it — it puts message boundaries on `SubWorkflowStep`/`CallPlanStep` (§4.5) — and `ExternalWaits` does not read it, since a step has no node key to address a wait by. `ExpandCalls` still scopes and walks it. |

**Definition populates it via** the graph-walk assembly across `bpmncore/{traverse,compile,state}.go` — each BPMN control-flow construct (sequence flow, gateway, subprocess, call activity) emits exactly one `ExecutionStep` with exactly one of the above fields set.

**Execution consumes it via** `runSteps`, the workflow function's execution algorithm (`execution_service.md` §2.5, Workflow-Function Execution Algorithm) — one non-nil field per step drives dispatch to the matching handler (sequential dispatch, parallel-branch fan-out, exclusive-gateway evaluation, subworkflow recursion). Execution runs `ExpandCalls` (§5.2) on the fetched collaboration first, so it never dispatches a `CallPlan` step itself.

### 4.5 Branch & Step Variants

`ParallelBranch`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `DeptID` | `string` | `dept` | The department this branch executes under. |
| `Steps` | `[]ExecutionStep` | `steps` | This branch's own step sequence. |

Execution: `execution_service.md` §2.7 (Force-Back and the Parallel-Gateway History Model) — a failed branch's siblings keep running; `DEGRADED` parks the instance at the aggregation point, not mid-branch.

`ExclusiveBranch`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `Target` | `string` | `target,omitempty` | Target department (legacy/human addressing). |
| `TargetStage` | `string` | `target_stage,omitempty` | Target stage within that department. |
| `TargetNodeID` | `string` | `target_node_id,omitempty` | BPMN element ID of the branch's first task — stable, machine-addressable routing. |
| `TargetName` | `string` | `target_name,omitempty` | Human-readable target name. |
| `ConditionExpression` | `string` | `condition_expression` | Evaluated at runtime; empty string is the implicit-else branch. |
| `Terminates` | `bool` | `terminates,omitempty` | True when this branch leads directly to an end event. |
| `Steps` | `[]ExecutionStep` | `steps,omitempty` | The forward branch's own steps up to the gateway's join, run instead of `Target` when set. |
| `RevertToDept` / `RevertToStage` / `RevertToNodeID` / `RevertToName` | `string` | `revert_to_*,omitempty` | Set when this branch is a back-edge (a guarded revert/loop) rather than a forward branch. |

Execution: `execution_service.md` §2.6 (Exclusive-Gateway Evaluation) — a small built-in comparator evaluates `ConditionExpression` for today's dominant binary case; the one empty-`ConditionExpression` branch is the implicit else. The `RevertTo*` fields drive force-back/cyclic-revert flow (§9.3), bounded by Definition's own max-loop-iteration guard against an unbounded revert cycle — the same bound that lets Execution's design skip Continue-As-New (`execution_service.md` Appendix A.2 #28).

`SubWorkflowStep`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `NodeID` | `string` | `node_id,omitempty` | BPMN element ID. |
| `Name` | `string` | `name` | Subprocess name. |
| `Plan` | `ExecutionPlan` | `plan` | The subprocess's own nested step sequence. |
| `ErrorPaths` | `[]ErrorPath` | `error_paths,omitempty` | Attached error boundary events. |
| `TimerPaths` | `[]TimerPath` | `timer_paths,omitempty` | Attached timer boundary events. |
| `MessagePaths` | `[]MessagePath` | `message_paths,omitempty` | Attached message boundary events. |

`ErrorPath`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `BoundaryID` | `string` | `boundary_id,omitempty` | The BPMN element ID of the boundary event. |
| `ErrorCode` | `string` | `error_code,omitempty` | BPMN error code to match, against the error class a stage failed with inside the call or subprocess; a path with no code is the catch-all. |
| `ShortCircuit` | `bool` | `short_circuit` | Whether this path bypasses remaining subprocess steps. |
| `TargetDept` | `string` | `target_dept,omitempty` | Department the path routes to on fire. |
| `Terminates` | `bool` | `terminates,omitempty` | The path ends at an end event (as on `BoundaryTimer`, §4.3). |
| `Steps` | `[]ExecutionStep` | `steps,omitempty` | The whole path the boundary leads to. When set, an interrupting boundary runs it, in order, in the host's place and then ends its path, so nothing the host would have gone on to runs; a non-interrupting boundary runs it beside the host. When empty, the boundary names only `TargetDept`, whose department runs alone. A path that rejoins the main flow is not carried. `ExpandCalls` scopes it like any other steps of the plan the boundary belongs to, and walks it for calls, outside waits and boundaries (§5.2). |

`TimerPath`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `BoundaryID` | `string` | `boundary_id,omitempty` | The BPMN element ID of the boundary event. |
| `Duration` | `string` | `duration` | ISO-8601 timer duration. |
| `Interrupting` | `bool` | `interrupting` | Whether firing cancels the subprocess. |
| `TargetDept` | `string` | `target_dept,omitempty` | Department the path routes to on fire. |
| `Terminates` | `bool` | `terminates,omitempty` | The path ends at an end event (as on `BoundaryTimer`, §4.3). |
| `Steps` | `[]ExecutionStep` | `steps,omitempty` | The whole path the boundary leads to. When set, an interrupting boundary runs it, in order, in the host's place and then ends its path, so nothing the host would have gone on to runs; a non-interrupting boundary runs it beside the host. When empty, the boundary names only `TargetDept`, whose department runs alone. A path that rejoins the main flow is not carried. `ExpandCalls` scopes it like any other steps of the plan the boundary belongs to, and walks it for calls, outside waits and boundaries (§5.2). |

Execution: `execution_service.md` §2.3 (subProcess and callActivity Constructs) for `SubWorkflowStep`'s nested dispatch, and the same §2.2 boundary-event machinery as `StageDef.BoundaryTimer`/`BoundaryMessage` for `ErrorPath`/`TimerPath`/`MessagePath` attached at the subprocess level.

`CallPlanStep`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `NodeID` | `string` | `node_id` | BPMN element ID of the `callActivity`. Scopes every department the call brings in (§5.2). |
| `Name` | `string` | `name,omitempty` | The `callActivity`'s name. |
| `Plan` | `string` | `plan` | Name of the called plan in `CompiledCollaboration.Plans`. |
| `Departments` | `map[string]string` | `departments,omitempty` | Binds a department of the called plan to a department of the calling plan. A called department absent from the map keeps its own `IAMDepartmentID`. |
| `Assignees` | `map[string]string` | `assignees,omitempty` | A task → a default user for this call only, replacing that task's own `DefaultAssignees`. The key is a task `NodeID` of the called plan, or the `NodeID`s of the calls leading to a task further down, then its `NodeID`, joined by `::` (`Review_Check::Check_Task`). An outer call's entry wins over an inner call's own. |
| `ErrorPaths` / `TimerPaths` / `MessagePaths` | as on `SubWorkflowStep` | `error_paths` / `timer_paths` / `message_paths`, `omitempty` | Boundary events attached to the `callActivity`. Their `TargetDept` names a department of the calling plan. |

The step's own `IOMapping` and `Extras` carry the `callActivity`'s input/output mapping and properties, as on any other step.

Execution: never sees this step. `ExpandCalls` (§5.2) turns it into a `SubWorkflowStep`, which `execution_service.md` §2.3 runs inline.

`IOMapping` / `IOVar`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `Inputs` / `Outputs` | `[]IOVar` | `inputs,omitempty` / `outputs,omitempty` | Variable declarations of a step (a `callActivity` or pool call) or of a connector stage. |
| `Source` / `Target` (`IOVar`) | `string` | `source` / `target` | A single variable mapping. An **input**'s `Source` is `=name`, which reads the variable `name`, or any other text, which is a literal; `IOVar.InputValue(vars)` is the one place that rule lives. An **output**'s `Source` names a key of the producer's result, with or without the leading `=`; `IOVar.OutputKey()` returns the key. |

Execution: applied **entry-only** — inputs are resolved with `IOVar.InputValue` and copied into `context_json` under their `Target` before the segment runs; there is no separate exit re-application, since the segment's own steps write `context_json` directly as they execute (`execution_service.md` §2.1).

`MessagePath`:

| Field | Type | JSON tag | Purpose |
| --- | --- | --- | --- |
| `MessageName` | `string` | `message_name` | The message the boundary waits for. |
| `BoundaryID` | `string` | `boundary_id,omitempty` | The BPMN element ID of the boundary event. An outside party's answer addresses the boundary by its host and this ID (`ExternalWaits`, §5.3). |
| `Interrupting` | `bool` | `interrupting` | Whether receipt cancels the attached task/subprocess. |
| `TargetDept` | `string` | `target_dept,omitempty` | Department the message routes to on receipt. |
| `Terminates` | `bool` | `terminates,omitempty` | The path ends at an end event (as on `BoundaryTimer`, §4.3). |
| `Steps` | `[]ExecutionStep` | `steps,omitempty` | The whole path the boundary leads to. When set, an interrupting boundary runs it, in order, in the host's place and then ends its path, so nothing the host would have gone on to runs; a non-interrupting boundary runs it beside the host. When empty, the boundary names only `TargetDept`, whose department runs alone. A path that rejoins the main flow is not carried. `ExpandCalls` scopes it like any other steps of the plan the boundary belongs to, and walks it for calls, outside waits and boundaries (§5.2). |

Execution: the instance-wide, node-keyed message-correlation buffer (§4.1 above), including cross-sibling-parallel-branch correlation, with one accepted residual — a consumed message survives a force-back past its sending branch; the re-fire becomes a fresh pending entry (`execution_service.md` §8.2's worked example).

**Definition populates every struct in this subsection via** the same `bpmncore/{traverse,compile,state}.go` graph walk as §4.4, plus `element/subprocess.go` for `SubWorkflowStep`, `element/call_activity.go` for `CallPlanStep`, and `element/gateway_xor.go` for `ExclusiveBranch`.

### 4.6 `pkg/enums`: `StageType` and the BPMN element allowlist

Holds the six `StageType` string constants `pkg/dsl` needs, and `AllowedBPMNElements()`, which returns a fresh copy of the Tier-1 BPMN element allowlist Definition's compiler enforces. The list holds only elements the compiler accepts: `eventBasedGateway` and `intermediateCatchEvent`, which Definition refuses as planned and not yet implemented, are not in it. The list includes the diagram-only elements a modeler draws, which compile to nothing: `textAnnotation` with its `text`, `association`, `documentation`, and data associations with their `sourceRef`/`targetRef` and the `property` placeholder on their task.

| Constant | Value | Producing registry (Definition) | Dispatch branch (Execution) |
| --- | --- | --- | --- |
| `StageTypePrep` | `"prep"` | `stage_types.go`'s `defaultStageTypes()` | `execution_service.md` §2.4 — `PrepActivity` |
| `StageTypeReview` | `"review"` | same | §2.4 — `ReviewActivity` |
| `StageTypeApprove` | `"approve"` | same | §2.4 — `ApproveActivity` |
| `StageTypeSendTask` | `"send_task"` | `element/send_task.go` | §2.4 + §2.2 (message dispatch) |
| `StageTypeReceiveTask` | `"receive_task"` | `element/receive_task.go` | §2.4 + §2.2 (message correlation) |
| `StageTypeConnector` | `"connector"` | `definition_service.md` §4.1.2/§4.1.3.3's `serviceTask` handler | `execution_service.md` §2.4 — dispatched like `prep`/`review`/`approve`; completed by `workflow-connectors` (`workflow_connectors.md`) |

An unrecognized `StageDef.Type` value is a valid forward-compat passthrough, not a member of an exhaustive set — the validator emits an `UNKNOWN_STAGE_TYPE` warning (not an error) and compiles a passthrough `StageDef` whose `EngineNote` records why (`definition_service.md` §3.1.4, §4.1) — these six are only what the compiler's own registry currently emits, not a closed set IAM is barred from extending (§6).

`ExecutionStep`'s variants have no wire discriminator string to constantize here — as §4.4 states, "which variant" is just "which field is non-nil," already expressed in Go's type system.

### 4.7 `pkg/events` (reserved)

Reserved for event payloads shared by both services. No event is shared today (§2.2).

---

## 5. API Contract

The library's executable surface is a handful of pure functions. Both services call them, so each is the single definition of a rule the two must agree on.

### 5.1 Conventions

- **Pure.** No function reads a clock, the environment or the network, and none keeps state between calls. The same input gives the same output.
- **Inputs are not modified.** `ExpandCalls` returns a copy; `AllowedBPMNElements` and `dsltest`'s accessors return a new slice per call.
- **Errors.** Conditions a caller handles programmatically are sentinels for `errors.Is` (`ErrPlanTooLarge`, `ErrNoStageBudget`); every other refusal is a descriptive `dsl:`-prefixed error naming the plan, call or stage at fault (§5.7).
- **Documented.** Every exported identifier carries a doc comment and every package a package comment, enforced by revive's `exported` and `package-comments` rules (`.golangci.yml`); `make godoc` serves them.
- **Compatibility.** The exported API is gated by apidiff (§10.6, §11.2): an incompatible change fails any release that is not a major version.

### 5.2 `ExpandCalls`

`func ExpandCalls(c *CompiledCollaboration, maxStages int) (*CompiledCollaboration, error)` returns a copy of `c` in which every `CallPlan` step, in every plan, is replaced by the `SubWorkflowStep` the interpreter already runs. It is a pure function of `c`: the same input always gives the same output, and `c` is never modified.

- **The step.** The `SubWorkflowStep` takes the call's `NodeID`, `Name` and boundary paths. Its `Plan` holds the called plan's steps, with any calls inside them expanded the same way. Calls are found in every step list: the top level, parallel and exclusive branch `Steps`, and subprocess bodies.
- **Departments.** Each department of the called plan is cloned into the calling plan with the ID `<NodeID>::<department ID>`. A nested call composes the prefix, so a department reached through two calls is `<outer NodeID>::<inner NodeID>::<department ID>`. `CallScopeSeparator` holds `"::"`.
  - A department bound in `Departments` takes the bound department's `Label` and `IAMDepartmentID`.
  - An unbound department keeps its own.
  - `Props` and the stages are copied. A stage named in `Assignees` gets that user as its only default assignee.
- **Assignees down the call path.** A call's `Assignees` key with `::` in it is handed to the inner call it names, with the rest of the key, and wins over that call's own `Assignees`. The outermost call can therefore name the user of any task beneath it.
- **References.** Every department reference inside the called steps is rewritten to the cloned IDs: `Sequential`, `ParallelBranch.DeptID`, `ExclusiveBranch.Target`/`RevertToDept`, the `TargetDept` of every path, and each stage's `BoundaryTimer`/`BoundaryMessage`. The call's own boundary paths keep the calling plan's departments. A boundary that terminates keeps no target.
- **Identity.** A task inside a call has the node key `<NodeID>::<department ID>/<task NodeID>`. Two calls to the same plan therefore give distinct tasks.
- **Errors.** A nil collaboration; two plans with one name; a missing plan; a call cycle; a called department with an empty ID (it would have no scoped ID); a cloned ID the calling plan already has; a binding of a department the called plan lacks; a binding to a department the calling plan does not itself own (a call binds to its caller's departments, never to another call's); an `Assignees` key naming a task the called plan lacks, or leading through a call it does not make; and, in any plan, a boundary that sets both or neither of `TargetDept` and `Terminates`, so an empty target is never read as the end of a path. `ErrPlanTooLarge` is returned when a plan holds more than `maxStages` stages and calls after expansion, each call counting one. `maxStages` must be positive: `maxStages <= 0` returns `ErrNoStageBudget`. There is no "no limit", because nested calls grow exponentially and an unbounded expansion can exhaust the caller's memory.
- **Department IDs** must not contain `/`: a node key is `<department>/<task>`, and consumers split it at the first `/`.
- **Message names are not scoped.** Two calls of one plan that run at the same time share the names of the messages inside it.

Definition runs it on the plan it has just compiled, to count stages and to read tasks and departments. Execution runs it on every collaboration it decodes. Both therefore see the same node keys and IAM departments.

### 5.3 `ExternalWaits` / `BoundaryWaitKey`

**`ExternalWaits`.** `func ExternalWaits(c *CompiledCollaboration) []ExternalWait` lists, for an expanded collaboration's main plan, every receive task and message boundary whose message no send task of that plan sends. An outside party's answer completes such a wait; nothing inside the plan can.

- **Key.** A receive task is addressed by its node key. A message boundary is addressed by `BoundaryWaitKey(host, boundaryID)`, `<host>#<boundary ID>`, where the host is the stage's node key, or the `NodeID` of the sub-workflow step the boundary is attached to.
- **Not listed.** A wait fed by a send task of the plan keeps the instance's message buffer (the cross-branch correlation of §4.5). A boundary with no `BoundaryID` cannot be addressed.
- **Consumers.** Definition reads it to tell Tender which waits an instance can have, and Execution reads it to find the wait an answer addresses. Both call this one function, so they agree on what counts as an outside wait.

`ExternalWait` (in-process only — no JSON tags, never on the wire):

| Field | Type | Purpose |
| --- | --- | --- |
| `Key` | `string` | The wait's address: a receive task's node key, or `BoundaryWaitKey(host, boundaryID)` for a message boundary. |
| `Message` | `string` | The message the wait is for (`StageDef.Extras["message"]` or `MessagePath.MessageName`); empty for a receive task that names none. |
| `Boundary` | `bool` | True for a message boundary, false for a receive task. |

Order: the main plan's departments in plan order — each stage's receive-task wait before its boundary wait — then the sub-workflow boundaries inside the stages' boundary paths, then those in the main plan's steps, in step order, depth first. A sub-workflow in a stage's `BoundaryTimer` or `BoundaryMessage` path counts like any other.

`ExternalWaits` reads the plan named `MainPlan` and returns nil when `c` is nil or has no such plan. Pass it a collaboration `ExpandCalls` accepted: with two plans of one name it reads the last, where `ExpandCalls` refuses.

### 5.4 `NodeKey` / `StageDef.CreatesHumanTask`

**Node keys and human tasks.** `NodeKey(deptID, stage)` names a stage across both services: `<deptID>/<NodeID>`, or `<deptID>/<Type>` when the stage has no `NodeID`. In an expanded plan a module task's `deptID` is call-scoped (§5.2), so its key is `<call NodeID>::<department>/<NodeID>`. Execution keys tasks, `override_map` entries and the eligibility check by it; Definition keys its default-assignee rows and its node read by it. `StageDef.CreatesHumanTask()` is false for a connector, a send task and a receive task, and true for every other stage, an unrecognized `Type` included. It decides which stages get an assignee: the stages Execution checks for eligibility at instance start, and those Definition requires a default user for at publish.

### 5.5 `IOVar.InputValue` / `IOVar.OutputKey` / `ExecutionStep.BoundarySteps`

- `IOVar.InputValue(vars map[string]any) any` resolves an input: a `Source` of `=name` returns `vars["name"]` (nil when unset), any other `Source` is returned as the literal text. `IOVar.OutputKey() string` is `Source` without its optional leading `=`. They are the one place the input/output rule of §4.5 lives.
- `ExecutionStep.BoundarySteps() [][]ExecutionStep` returns the step paths of every boundary on a step — its own `MessagePaths` and those of its `SubWorkflow` or `CallPlan` — so a walker visits boundary paths without repeating the variant switch.

### 5.6 `AllowedBPMNElements`

`enums.AllowedBPMNElements() []string` returns the Tier-1 allowlist (§4.6) as a new slice on every call. It was an exported `var` until `v2.0.0`: any importer could append to or sort it and change the list every other caller in the process read. Definition's parser builds its lookup set from it and its `GET /bpmn/allowed-elements` handler returns it.

### 5.7 Error taxonomy

| Error | Returned by | Condition | Caller action |
| --- | --- | --- | --- |
| `ErrNoStageBudget` (sentinel) | `ExpandCalls` | `maxStages <= 0` | Programming error: pass the compiler's stage budget. |
| `ErrPlanTooLarge` (sentinel) | `ExpandCalls` | a plan holds more than `maxStages` stages and calls once expanded | Reject the plan; Definition maps it to `TASK_LIMIT_EXCEEDED` (`domain.BPMNErrTaskLimitExceeded`). |
| `dsl: no collaboration to expand` | `ExpandCalls` | `c == nil` | Programming error. |
| `dsl: two plans are named …` | `ExpandCalls` | duplicate `CompiledPlan.Name` | Reject the plan. |
| `dsl: call … names plan …, which is not in the collaboration` / `… closes a call cycle …` | `ExpandCalls` | unknown called plan; a call cycle | Reject the plan. |
| `dsl: call … binds department …` / `… assigns task …` / `… assigns tasks through call …` | `ExpandCalls` | a binding or assignee the called or calling plan lacks | Reject the plan. |
| `dsl: a call brings in department …` / `… a department with an empty id` | `ExpandCalls` | a cloned ID colliding with the caller's, or an empty department ID | Reject the plan. |
| `dsl: plan …: a boundary … must name a target department or terminate, not both or neither` | `ExpandCalls` | a boundary anywhere in any plan setting both or neither of `TargetDept` and `Terminates` | Reject the plan. |

| `ErrInvalidCondition` (sentinel, wrapped with the expression and the reason) | `ParseCondition` | an expression that is empty, whitespace-only, or not `[= ] field (=\|==\|!=) literal` | Reject the plan; Definition maps it to `INVALID_CONDITION_EXPRESSION`, the Execution Service fails the gateway. |

No other exported function returns an error.

### 5.8 `ParseCondition` / `Condition.Matches`

A branch's `ExclusiveBranch.ConditionExpression` is one comparison of a field of the producing task's result with a literal:

```text
[=] field (= | == | !=) literal
```

`field` starts with a letter or underscore and continues with letters, digits, `_`, `.` or `-`. `literal` is a double-quoted string (the escapes are `\"` and `\\`), a number in JSON syntax (so not `NaN`, `Inf`, a hex float, `.5` or `5.`), or `true` or `false`. The leading `=` is the designer's expression marker. `ParseCondition` returns a `Condition`, or an error wrapping `ErrInvalidCondition` for anything else, including an empty or whitespace-only expression. `Condition.Matches(values)` is pure: a field absent from `values` or nil is unequal to every literal (`==` is false, `!=` is true); a number literal compares as a number against a decoded JSON number, an integer or a `json.Number`; a boolean literal matches only a boolean; a string literal compares with the text of the value. Definition's validator and the Execution Service's gateway both call it, so a condition that publishes is a condition that evaluates.

---

## 6. Decode Policy and Key Registry

The module gives the shape of these bags (`StageDef.Extras`, `ExecutionStep.Extras`, `IOMapping.Inputs`/`Outputs`), not their meaning.

| Key | Meaning | Emitted by | Interpreted by | Passthrough? |
| --- | --- | --- | --- | --- |
| _(populate as keys are given meaning — empty at creation)_ | | | | |

Reserved: an **`exec.`** prefix for keys carrying execution-semantic meaning — routing/gating decisions the workflow function must act on, not display-only or audit-only properties.

Execution's decoder policy:

- Unknown `ExecutionStep` variant → **hard error, fail instance start** — a structural control-flow discriminator with no matching case is workflow corruption, not a forward-compat gap.
- Unknown `StageDef.Type` → **tolerate** — Definition's own compiler already treats this as forward-compat by design (`definition_service.md` §3.1.4/§4.1: `UNKNOWN_STAGE_TYPE` is a warning, not an error; IAM may introduce stage types beyond `prep`/`review`/`approve`, and the task compiles as a passthrough stage). Execution's decoder honors the same policy on its own side.
- Unknown top-level struct field → **tolerate** (Go's zero-value default is backward-safe for an additive producer change).
- Unknown `Extras`/`IOMapping` key **with** the `exec.` prefix → **hard error** (routing/gating semantics this build predates).
- Any other unknown `Extras`/`IOMapping` key → **soft-ignore, pass through, log at debug** (Zeebe custom properties are open by design; hard-failing would block Definition from adding a UI-only or audit-only property).

---

## 7. Versioning

### 7.1 DSL Schema Versioning

- `CompiledCollaboration.SchemaVersion int` is stamped by the compiler at publish time (`CompileForPublish`) — a plan is compiled once and stored immutably, so the version is captured at that moment, never re-derived later.
- The compiled-plan read returns the plan as stored, so Execution reads `SchemaVersion` from the plan itself and fails closed on a major it has no strategy for (`execution_service.md` §2.5).
- A new `ExecutionStep` variant is additive in shape but not safe for a consumer that predates it (§6: an unknown variant is a hard error). `CallPlan` (§4.5) is such a variant; its contract is that consumers run `ExpandCalls` (§5.2) before interpreting a plan, so it never reaches an interpreter.
- Orthogonal to `version_number` (the workflow template's own draft/published revision, not the DSL shape). The producer stays decoupled: Definition need not know what DSL version Execution supports; Execution self-checks the artifact it receives.

### 7.2 Event Versioning

Follows the AsyncAPI `.v2` rule already governing both services' specs: an additive payload change is a new Glue schema version, same wire `type`, and a same-shaped additive Go struct field (module minor version bump); a breaking change bumps `type` to `<name>.v2`, adds a new payload struct alongside the old (kept until retirement), and dual-publishes for one release cycle — Execution's own outbound catalogue settled this window at 30 days (`execution_service.md` §6.8). No event currently lives in this module (§4.7), so the rule is dormant — retained as the policy that would govern if an event is added back to the module. Consumers pin a module version; forward-compatibility (open schemas, `additionalProperties: true`) means a not-yet-upgraded consumer tolerates an additive producer change at runtime even before it bumps the module.

### 7.3 Module versioning

- **SemVer on the Go API and the JSON wire shape** (`VERSIONING.md`). A change to any `json:"…"` tag is a major version: the services communicate over the wire shape, not the Go names.
- **Major versions 2 and later live at a `/vN` module path** (`…/workflow-models/v2`); the release refuses a tag whose major does not match the path (§11.2).
- **apidiff decides, not judgement.** CI reports exported-API changes since the last stable tag on every run; the release fails a non-major tag with an incompatible change (§10.6, §11.2).
- Tags are never moved; `v1.2.0` and the `v1.4.0-rc.N` tags stay published at the pre-`/v2` path. This is policy, not yet enforcement: no ruleset protects `refs/tags/v*`, so anyone with write access could delete or move a tag (§12, §13).

---

## 8. Consumer Integration

### 8.1 Definition Service migration

A mechanical procedure — no behavior change, only where types are defined. Definition migrates via **direct reference**, not a type alias: every caller imports and references `pkg/dsl`/`pkg/events`/`pkg/enums` directly, and the local `domain` copies are deleted outright rather than kept alive under their old names.

1. Tag and publish `workflow-models@vX.Y.Z` (a pre-release tag is sufficient for integration testing; see `VERSIONING.md`) with `pkg/dsl` populated from `compiled_plan.go`'s current field-for-field shape (§4).
2. `go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models@vX.Y.Z` in `workflow-definition-service`; `go mod tidy && go mod vendor`.
3. Delete `internal/core/domain/compiled_plan.go` entirely — every type it declared now lives in `pkg/dsl`. Delete `TemplatePublishedPayload`/`EventTypeTemplatePublished` from `internal/core/domain/eventpayloads.go`, keeping only the Definition-specific `EventSource` constant (not part of the shared module).
4. Repoint every caller at the module directly: `domain.CompiledPlan` → `dsl.CompiledPlan`, `domain.StageDef` → `dsl.StageDef`, `domain.TemplatePublishedPayload` → `events.TemplatePublishedPayload`, `domain.EventTypeTemplatePublished` → `enums.EventTypeTemplatePublished`, and so on for every other `pkg/dsl` type. In practice this touches every file that imports `domain` for a compiled-plan or event-payload type — **247 occurrences across 27 files**, spanning `internal/bpmn_compiler/**`, `internal/core/service/**`, `internal/core/port/**` (including the generated mock), `internal/adapter/inbound/grpc/server.go`, and their test counterparts. Where a file already imports `platform-events/pkg/events` under the unaliased name `events`, alias the module's import (e.g. `wfevents`) to avoid a package-name collision — this came up once, in an integration test that used both `events.NewSNSPublisher` (platform-events) and the module's `events.TemplatePublishedPayload` in the same file.
5. Regenerate the mock (`make mock`) rather than hand-editing it, once `internal/core/port/services.go`'s signatures reference `dsl.CompiledPlan`/`dsl.CompiledCollaboration`.
6. Run the full test suite unchanged (`make test`, `make arch-lint`, `make build`) — this is a pure mechanical rename with no behavior change, so no test assertion should need updating; a failure here indicates the module's struct isn't actually field-for-field identical to what it replaced, not a bug in the test. `.go-arch-lint.yml` needs no edit — `depOnAnyVendor: true` already leaves vendored-module imports unrestricted regardless of which internal component does the importing.
7. Add the golden round-trip tests (§9) as new files; wire into CI alongside the existing `make test` target.

`TemplatePublishedPayload`/`EventTypeTemplatePublished` no longer exist in the module (`pkg/events` retired, rev 2.4 — §4.7), so steps 3–4's mappings for them no longer apply; every other mapping above (`dsl.*`) still describes the current state.

Direct reference was chosen over a type alias for one source of truth on the type with no indirection layer, at the cost of a wider one-time diff than an alias would have required (a 2-file change touching only `compiled_plan.go`/`eventpayloads.go`). See Appendix A #8 for the full trade-off.

### 8.2 Execution Service

Execution Service imports `pkg/dsl` directly — no interim hand-rolled type ever existed to retire. Its adoption — the `/v2` path (§8.3), `v2.0.1`, a stage budget of 1000, and `ExternalWaits` on the expanded collaboration — is in its open pull request #10 (`feat/service`), not yet merged.

### 8.3 Moving to `v2.0.0`

Each consumer, when it takes `v2.0.0`:

1. `go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@v2.0.0` and change every import from `…/workflow-models/pkg/…` to `…/workflow-models/v2/pkg/…`.
2. Adapt to the removals of `v1.4.0-rc.2` and the slice-holding boundary types of `v1.4.0-rc.4` (`CHANGELOG.md`).
3. Pass a positive stage budget to every `ExpandCalls` call (§5.2). Definition's compiler already passes `validator.MaxUserTasks`; its publish (`version_publish.go`) and module-contract (`module_contract.go`) paths passed `0` and must pass a budget, through a port or configuration, since `.go-arch-lint.yml` keeps `core/service` from importing `bpmn_compiler/validator`.
4. Call `enums.AllowedBPMNElements()` (§5.6).

---

## 9. Testing Strategy

### 9.1 Round-trip tests

`pkg/dsl/roundtrip_test.go` marshals a fixture holding every field → JSON → unmarshals → `reflect.DeepEqual` against the original: the drift tripwire for a field or tag that stops round-tripping. Tests use the black-box package names (`dsl_test`, `enums_test`) and sit next to the code, not in a `test/` tree.

### 9.2 Behaviour tests

| File | Covers |
| --- | --- |
| `pkg/dsl/expand_test.go` | Bindings, scoped department IDs, nested calls, call-site and path assignees, reference rewriting in every step list, every refusal of §5.7 — including an error raised inside a parallel or exclusive branch, a sub-workflow plan or path, a step or call boundary path, a stage boundary and a called module — nested boundary checks, a nil plan entry, the stage budget and a missing budget, determinism and an untouched input |
| `pkg/dsl/external_test.go` | `ExternalWaits` over stages, sub-workflows and sub-workflows on parallel and exclusive branches; unnamed send tasks; a missing main plan; `BoundaryWaitKey` |
| `pkg/dsl/stage_test.go` | `NodeKey`, `CreatesHumanTask` |
| `pkg/dsl/iomapping_test.go` | `InputValue`, `OutputKey` |
| `pkg/enums/enums_test.go` | `StageType` wire values; the allowlist has no empty or duplicate name and is returned as a copy |
| `pkg/dsl/fuzz_test.go` | `FuzzExpandCalls`: arbitrary collaborations through `ExpandCalls` and `ExternalWaits` never panic, a successful expansion leaves no `CallPlan` step, and the input is never modified. `go test` replays the seeds (the three goldens, an empty and a self-calling collaboration); `make test-fuzz` (`FUZZTIME`, default 60s) searches further (5 million inputs, no failure, 2026-10-12) |
| `pkg/dsl/example_test.go` | `ExampleExpandCalls`, `ExampleExternalWaits`: the godoc examples, their output checked as tests |

### 9.3 Golden plans — `pkg/dsl/dsltest`

`dsltest` ships compiled collaborations exactly as Definition's publish stores them, so Definition's compiler and Execution's interpreter are tested against the same bytes rather than each against a plan it built for itself.

- **`LibraryCalls() []byte`** is a workflow, `Golden`, with two lanes (Engineering and Ops, each with a catalogue `dept_id`). Each lane runs a call to library module `Process_Review` version 2: `CA_Eng`, and `CA_Ops` whose `Assignees` gives `Review_Task` a default user. `Process_Review` has no lanes; its `Review_Task` names a user and has an interrupting boundary on the module's own message `review-recalled`, declared in the module's document, that ends the module's flow. Its call `Review_Check` calls `Process_Check` version 1, whose `Check_Task` names nobody; each workflow call names that user by the path `Review_Check::Check_Task`. Once expanded, the module tasks' node keys are `CA_Eng::Process_Review/Review_Task`, `CA_Eng::Review_Check::Process_Check/Check_Task` and the same under `CA_Ops`: a laneless module's department is named by its process id, so the keys stay the same when a call moves module version. The file is `testdata/library_calls.json` (`LibraryCallsFile`).
- **`LibraryCallBoundaries() []byte`** is a workflow, `Golden Boundaries`, with one lane running `Process_Review` twice: `CA_Timer` with an interrupting P5D timer boundary, then a send task delivering message `withdraw`, then `CA_Message` with an interrupting message boundary on `withdraw`. Both boundaries lead straight to an end event, so they terminate. The workflow's `withdraw` and the module's `review-recalled` share a message id in their own documents and stay distinct. The file is `testdata/library_call_boundaries.json` (`LibraryCallBoundariesFile`).
- **Who writes them.** Only Definition's `TestGolden`, which publishes the fixture through the real compiler and library resolution. The test fails when a published plan and its golden differ; `-update-golden`, run with a Go workspace that uses a workflow-models checkout, rewrites the files. Nobody edits them by hand. On 2026-10-13 it reproduced all three goldens unchanged against `v2.0.1`; it runs in Definition's `make test`, so any drift fails Definition's CI.
- **`FlowOrder() []byte`** is a workflow, `Golden Flow`, with two lanes whose tasks run in flow order: Draft (Engineering), Check (Ops), Approve (Engineering again); an exclusive gateway whose branch on `decision == "review"` calls `Process_Review` (as in `LibraryCalls`) and whose other branch runs Fix (Ops), joining after; a parallel gateway whose two branches, Pack and Bill, are both in Ops; then Close (Engineering). Each stretch of a lane is its own department, so Approve's node key is `Engineering~2/Approve` and Close's `Engineering~3/Close`, the call is in its branch's `Steps`, and the two Ops branches have distinct departments. The file is `testdata/flow_order.json` (`FlowOrderFile`).
- **Roles.** Every human task in a golden carries one of the three department role levels, `preparator`, `reviewer` or `approver`, the only values Org & Membership accepts as a required level, so both services' checks of a role pass on every golden.
- **Who reads them.** `dsltest`'s own tests pin the facts consumers rely on after `ExpandCalls`: each call's tasks run in the caller lane's IAM department, the node keys are exact, the call-site, path and task defaults apply, the module's message keeps its own name, and each boundary call keeps its interrupting path, which terminates. Execution's tests decode, expand and run them: eligibility and `override_map` by node key, each call's tasks in the caller's department, an end-to-end run through real Temporal, and each boundary ending the instance.

A change to the compiler's output therefore shows up as a failing Definition test, and a new golden as a changed file in workflow-models that Execution's tests run against.

### 9.4 Cross-repo test plan

One test per artifact class, run in each consuming repo's own CI — not centrally in the module, since each repo's own registered schema is what its own copy must stay honest against.

| Test | Asserts | Lives in | Fails when |
| --- | --- | --- | --- |
| DSL round-trip | Marshal a `pkg/dsl.CompiledCollaboration` fixture → JSON → unmarshal → deep-equal the original; separately, unmarshal a real stored `compiled_plan_json` blob (from a real `workflow_version` row or a `design/Workflows/*.compiled.json` fixture) → the struct has no unexpected zero-valued required field | `workflow-definition-service`'s own test suite, and `workflow-models`'s own `pkg/dsl/roundtrip_test.go` | The compiler starts emitting a shape `pkg/dsl` doesn't have a field for, or a struct field's JSON tag changes without a corresponding compiler update |
| `ExpandCalls` | Bindings, scoped department IDs, nested calls, call-site assignees, reference rewriting, refusals, stage budget, determinism | `workflow-models`'s own `pkg/dsl/expand_test.go` | Expansion stops producing the node keys and IAM departments both services rely on |
| Golden plans (§9.3) | Definition's publish of each fixture equals its `dsltest` golden; the golden decodes, expands and has the tasks, departments, defaults and paths consumers rely on; Execution runs it | Definition's `test/unit/service/golden_test.go`, `workflow-models`'s `pkg/dsl/dsltest/dsltest_test.go`, Execution's workflow tests | The compiler's output changes, or a consumer stops handling what it produces |
| _Event round-trip / Execution decode-side sanity — retired rev 2.4 alongside `pkg/events`/`TemplatePublishedPayload` and the `workflow.template.published` event they tested (§4.7; see Revision history)_ | | | |

This does not replace `platform-schemagov`'s own CI validate/diff/register jobs (§1) — it's an additional, narrower check that the Go representation hasn't drifted from the wire one, running alongside the existing schema-governance pipeline, not instead of it.

### 9.5 Coverage and test targets

`make test` runs every package verbosely; `make test-ci` runs them with `-race` and cross-package coverage (`-coverpkg` over `./pkg/...`) into `coverage.out`. `Validate / Test` gates the total at **97%** with `.github/scripts/coverage-gate.sh` (`COVERAGE_THRESHOLD`, the same level as `platform-pgcommon`), uploads the profile as an artifact and passes the percentage to the PR summary; `make coverage-gate` runs the same check locally. The last run (2026-10-12) reported **98.4%**; the only statements left uncovered are `clone`'s JSON error branches, which these types cannot reach. The threshold is never lowered: a new code path brings its tests.

---

## 10. CI and Quality Gates

The `.github/` directory follows `platform-pgcommon`'s, scoped to a library that builds no image. Every third-party action is pinned to a full commit SHA with a `# vX.Y.Z` comment.

### 10.1 Workflow inventory

| File | Trigger | Purpose |
| --- | --- | --- |
| `workflows/ci.yml` | push and pull request to `main`, `master`; `workflow_dispatch` | The pipeline of §10.2–§10.8 |
| `workflows/validate-quality.yml` | `workflow_call` (from `ci.yml`, `release.yml`) | The quality gate, §10.4 |
| `workflows/validate-test.yml` | `workflow_call` (from `ci.yml`, `release.yml`) | The test gate, §10.5 |
| `workflows/changelog-check.yml` | pull request touching `pkg/**`, `go.mod`, `go.sum` | Requires a `CHANGELOG.md` change, §10.8 |
| `workflows/docs.yml` | push and pull request touching `ARCHITECTURE.md` or `docs/architecture/**` | Architecture diagram sync on documentation-only changes, which `ci.yml` skips (not a required check) |
| `workflows/release.yml` | push of a `v*.*.*` tag; `workflow_dispatch` with a tag | The release, §11.2 |

Also under `.github/`: `CODEOWNERS` (every path, `.github/workflows/` and `pkg/` explicitly, to `@BCBP-SOLUTIONS-FZC-LLC/workflow`), the pull-request template, bug-report and feature-request issue templates, and `dependabot.yml.disabled` (Dependabot is off by team decision, §13).

### 10.2 Pipeline and required checks

```text
changes ──┬─► validate-test ──────► trivy ────────┐
          ├─► validate-quality ───────────────────┤
          ├─► validate-dependencies ──────────────┤
          ├─► api-compat (informational) ─────────┤──► pr-summary (pull requests only)
          ├─► build-image* ───────────────────────┤
          └─► smoke* ─────────────────────────────┘

* no-op placeholders, required by the org ruleset only; nothing depends on them
```

| Job (id) | Check name | Needs | Gate |
| --- | --- | --- | --- |
| `changes` | Detect changes | — | Decides `run` (§10.3) |
| `validate-test` | **Validate / Test / test** (required) | `changes` | §10.5 |
| `validate-quality` | **Validate / Quality / quality** (required) | `changes` | §10.4 |
| `validate-dependencies` | Validate / Dependencies / dependency-scan | `changes` | OWASP Dependency-Check on `go.mod`, CVSS 7 |
| `api-compat` | API compatibility | `changes` | Informational, §10.6 |
| `trivy` | **Trivy CVE scan** (required) | `changes`, `validate-test` | §10.6 |
| `build-image` | **Build image (cache)** (required) | `changes` | No-op placeholder, §10.6 |
| `smoke` | **Smoke tests** (required) | `changes` | No-op placeholder, §10.6 |
| `pr-summary` | **PR summary** (required) | every job above | §10.7 |

The six required checks are set by the org-wide ruleset `BCBP-SOLUTIONS-FZC-LLC` (id 17391267) on `main`. `Build image (cache)` and `Smoke tests` exist only so that ruleset resolves: a required check that never reports leaves every pull request waiting, so they stay until org admins exempt this repository (§13). `Lint Dockerfile` is not required by the ruleset and was removed (rev 2.25).

The same ruleset also requires a pull request with **one approving review from a code owner** (`CODEOWNERS`: `@BCBP-SOLUTIONS-FZC-LLC/workflow`), dismisses an approval when new commits are pushed, and requires linear history. The team has two members, so each one's pull requests need the other's approval (§13). It is the only ruleset on the repository: it covers the `main` branch, not tags.

Concurrency: on a pull request a newer push cancels the older run; on a branch every push gets its own group, keyed by the commit, so a cancelled code commit followed by a docs-only one is never left unvalidated. Workflow permissions default to `contents: read`; a job widens them only where it must (`trivy`: `security-events: write`; `pr-summary`: `pull-requests: write`).

### 10.3 Change detection and the draft gate

The workflow always runs, and the jobs behind required checks are skipped by `if:`, never by a `paths-ignore` filter: a workflow that never starts never reports its required checks, which deadlocks a docs-only pull request. A skipped job counts as passing. The reusable validate workflows take a `skip` input and skip their own inner job, so `Validate / Test / test` still reports.

- **`detect-changes.sh`** sets `code=false` when every changed path is documentation (any `*.md`, or a `*.mmd` under `docs/architecture/`). The diff runs with `--no-renames` and reads paths NUL-separated, so renaming `pkg/x.go` to `pkg/x.md`, moving code under `docs/architecture/` or deleting a `.go` file counts as code; logged paths are sanitised so a file named `::warning::x` cannot inject a workflow command. `detect-changes_test.sh` covers 22 cases (`make ci-scripts-test`).
- **Draft gate.** `run` is `code` and, on a pull request, not a draft. A draft skips the build and test jobs until it is marked ready (`ready_for_review` re-runs the pipeline). GitHub refuses to merge a draft, so the skipped checks cannot let untested code in.
- **No `skip-ci` label.** A label on a ready pull request would skip every required check, and the skipped checks would pass, allowing a merge no job had tested (Appendix A #15).

### 10.4 Validate / Quality

`validate-quality.yml`, job `quality` (15 min). Checkout uses `CI_REPO_READ_TOKEN`, falling back to `github.token`, without persisted credentials; it is the only secret the workflow declares, passed explicitly by the callers (no `secrets: inherit`).

| Step | Command | Fails when |
| --- | --- | --- |
| Download modules | `go mod download`, root and `tools/` | a module cannot be fetched |
| Verify modules | `make mod-verify` (both modules) | a downloaded module does not match `go.sum` |
| Reject HTML-escaped operators | `grep` over `.github/workflows/`, `.github/scripts/` | a file holds `&gt;`, `&lt;` or `&amp;` |
| Require actions pinned to a commit SHA | `grep` over `.github/workflows/` | a third-party `uses:` is not `owner/action@<40-hex>` |
| Format check | `gofmt -l .` | a file is not gofmt-formatted |
| Tidy check | `make tidy-check` (`go mod tidy -diff`, both modules) | either `go.mod`/`go.sum` is not tidy |
| Vet | `make vet` | `go vet` reports |
| Lint | `make lint` (golangci-lint from `tools/`) | any linter reports, missing doc comments included |
| CI script tests | `make ci-scripts-test` | a `detect-changes.sh` case regresses |
| Architecture diagram sync | `make docs-check` | a `docs/architecture/mermaid/*.mmd` differs from its block in `ARCHITECTURE.md` |
| Vulnerability check | `make vuln-check` (govulncheck `v1.11.0` over `./pkg/...`) | a reachable known vulnerability |

### 10.5 Validate / Test

`validate-test.yml`, job `test` (10 min), same checkout and secret rules as §10.4. No private-module credential is written: the module has no private dependency, and a credential in `~/.git-credentials` would be readable by the pull request's test code.

| Step | Command | Fails when |
| --- | --- | --- |
| Tests — `pkg/...` (race + coverage) | `make test-ci` | a test fails or the race detector reports |
| Coverage threshold gate (≥ 97%) | `coverage-gate.sh` | total statement coverage is below 97% (§9.5); emits `pct` |
| Upload coverage report | `actions/upload-artifact` (30 days, always) | — |
| Architecture lint | `arch-lint.sh` (go-arch-lint `v1.19.0`, cached) | an import breaks §3.2 |
| Build (compile-check) | `make build` | a package does not compile |

### 10.6 Trivy, API compatibility and the placeholders

- **Trivy CVE scan** (`trivy`, 15 min, after `validate-test`). A filesystem scan of the repository, `tools/` skipped (§3.1): a table scan failing on CRITICAL, HIGH or UNKNOWN fixed vulnerabilities, a SARIF scan uploaded to the GitHub Security tab, and a CycloneDX SBOM uploaded as an artifact for 90 days. trivy-action caches its own database.
- **API compatibility** (`api-compat`, 10 min). `make api-compat` runs `api-compat.sh`: apidiff of every package under `pkg/` against the highest stable tag, comparing across a module-path change (`…/workflow-models` → `…/v2`). Informational in CI — it warns, never fails, because the next version is decided at release time, where the same check blocks (§11.2).
- **Build image (cache)**, **Smoke tests**: one-step no-op jobs explaining that the repository has no Dockerfile, image or runtime, kept only for the org ruleset. They need only `changes`, and no real job depends on them: Trivy scans the repository after `validate-test`.

### 10.7 PR summary

`pr-summary` runs on every pull request (`always()`), after every other job, and executes `.github/scripts/pr-summary.js` through `actions/github-script`. It writes a table of the tests, coverage percentage, quality gate, Trivy and API compatibility results to the job's step summary and posts or updates one marked comment on the pull request. A fork's read-only token makes the comment call fail with 403; that is reported as a notice, not a failure. The check fails only when `changes` did not succeed — then every gated job was skipped, and skipped required checks would otherwise pass.

### 10.8 Changelog check

`changelog-check.yml` runs on a pull request that changes `pkg/**`, `go.mod` or `go.sum` and fails unless the same pull request changes `CHANGELOG.md`: consumers read the CHANGELOG to decide how to upgrade, so every consumer-visible change needs an entry before the release's own CHANGELOG gate (§11.2). It is not a required check.

### 10.9 Local parity

`make ci` runs every gate of §10.4 and §10.5 in order — `tidy-check fmt-check vet lint arch-lint ci-scripts-test docs-check vuln-check test-ci coverage-gate build` — so a green `make ci` means a green pipeline. `make setup` downloads both modules and installs `.githooks/pre-commit`, which runs `tidy-check`, `fmt-check`, `vet` and `lint` on every commit. The Makefile uses the platform service Makefiles' section layout (CONFIG, SETUP, GO BASICS, LINT, TESTS, BUILD, CI, COVERAGE, CLEAN); `make help` lists every target, including `test-unit`, `race` and `test-fuzz`.

### 10.10 Scripts

| Script | Used by | Does |
| --- | --- | --- |
| `detect-changes.sh` | `ci.yml` `changes` | docs-only decision (§10.3) |
| `detect-changes_test.sh` | `make ci-scripts-test` | its 22 regression cases |
| `docs-mermaid-sync.sh` | `validate-quality.yml`, `docs.yml`, `make docs-check` | every diagram embedded verbatim in `ARCHITECTURE.md` |
| `coverage-gate.sh` | `validate-test.yml`, `make coverage-gate` | the 97% gate (§9.5) |
| `arch-lint.sh` | `validate-test.yml`, `make arch-lint` | installs and runs go-arch-lint (§3.2) |
| `api-compat.sh` | `ci.yml`, `release.yml`, `make api-compat` | apidiff against the last stable tag (§10.6, §11.2) |
| `pr-summary.js` | `ci.yml` `pr-summary` | the summary and comment (§10.7) |
| `verify-release-tag.sh` | `release.yml` `verify` | dispatch ref, tag at HEAD, tag on `origin/main`, major matches `/vN` (§11.2) |
| `changelog-section.sh` | sourced by the two below | which CHANGELOG section documents a tag (a pre-release may use its base version's) |
| `verify-changelog-entry.sh` | `release.yml` `verify` | fails without a section for the tag |
| `extract-release-notes.sh` | `release.yml` `publish` | release notes from that section, plus the `go get` line and how to verify |
| `build-source-archive.sh` | `release.yml` | the tag's tree without `tools/`, and its `.sha256` |
| `release-checksums.sh` | `release.yml` `publish` | re-checks the archive's `.sha256`, writes `checksums.txt` over the archive and the SBOM |
| `create-github-release.sh` | `release.yml` `publish` | the GitHub Release with every asset |

---

## 11. Build Release and Publish

### 11.1 Conventions

Publishing/versioning matches the other org private Go libs (`platform-events`/`platform-pgcommon`/`platform-gincommon`): module path `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2` (the `/vN` suffix from `v2.0.0`, §7.3), SemVer git tags, private via `GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*`, fetched with `go get …/v2@vX.Y.Z` then `go mod tidy` + `go mod vendor`. Never a local `replace` directive.

Residual build-list items not already covered by §6–§9 above:
- Populate the `Extras`/`IOMapping` key registry (§6) as real keys are identified; add the `exec.`-prefix validator.
- Build Execution's parser and event codec against the module from day one — no interim hand-rolled types. **N/A** — moot: `pkg/events` was retired (rev 2.4, §4.7) before Execution ever built one.
- ~~Extend `buf`'s breaking-change gate to cover the new `dsl_schema_version` proto field (§7.1) once added.~~ **Dropped (rev 2.13):** the field is gone with the gRPC link; the plan's own `SchemaVersion` is the one source.

### 11.2 Release pipeline

`release.yml` runs on a pushed tag `vX.Y.Z` or `vX.Y.Z-suffix` (a pre-release), or on `workflow_dispatch` naming the tag. Runs are grouped by the tag, never cancelled, so a tag push and a dispatch of the same tag never overlap.

```text
verify ──┬─► validate-test ──────┬──► trivy ─────────────────┐
         ├─► validate-quality ───┴──► build-source-archive ──┤──► publish
         ├─► validate-dependencies ──────────────────────────┤
         └─► api-compat ─────────────────────────────────────┘
```

| Job | Gate |
| --- | --- |
| `verify` — Verify tag + CHANGELOG | `verify-release-tag.sh`: a dispatch was started from `main` or from the tag itself (GitHub runs the dispatching ref's workflows); HEAD is the tag's commit; the commit is on `origin/main`; the tag's major matches the module path's `/vN`. `verify-changelog-entry.sh`: `CHANGELOG.md` has the version's section. |
| `validate-test`, `validate-quality` | §10.5 and §10.4 at the tag. |
| `validate-dependencies` | OWASP Dependency-Check on `go.mod` at the tag: CVSS 7 fails the release. Suppressions only in `config/dependency-check-suppressions.xml`, each with a reason, an owner and an expiry. |
| `api-compat` | `make api-compat API_NEW_VERSION=<tag>`: **blocking** — an incompatible exported-API change since the highest stable tag below this one fails unless the tag bumps the major version. |
| `trivy` | Filesystem scan, `tools/` skipped: CRITICAL, HIGH or UNKNOWN fixed vulnerabilities fail the release; SARIF to the Security tab; CycloneDX SBOM artifact. |
| `build-source-archive` | After both validate gates: `git archive` of the tag without `tools/` — the tree the module proxy serves — and its `.sha256`. |
| `publish` — GitHub Release | After every job: release notes from the CHANGELOG section; `checksums.txt` over the archive and the SBOM; Cosign keyless `sign-blob` of `checksums.txt` and verification of the bundle against the signer identity before anything is published; the GitHub Release with the archive, SBOM, `checksums.txt` and `checksums.txt.sigstore.json`. Only this job has `contents: write` and `id-token: write`. |

Nothing is published until every gate has passed at the tagged commit. The Go module itself is published by the tag: consumers fetch it through the module proxy, and the GitHub Release is the signed, verifiable record of it.

Two settings the pipeline does not enforce: tags are not protected (no ruleset on `refs/tags/v*`) and releases are not immutable (`v2.0.0` and `v2.0.1` report `isImmutable: false`, so assets could be replaced; the Cosign signature over `checksums.txt` exposes a replaced asset to anyone who verifies). Both are open in §13.

### 11.3 Verifying a release

`checksums.txt` covers the source archive and the SBOM and is Cosign keyless-signed; the Sigstore bundle is `checksums.txt.sigstore.json`, written by Cosign v3 (Cosign 2.x cannot read it). The signer identity is `https://github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/.github/workflows/release.yml@refs/tags/vX.Y.Z` (or `@refs/heads/main` for a dispatch from `main`), issuer `https://token.actions.githubusercontent.com`:

```bash
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/\.github/workflows/release\.yml@refs/(tags/v.+|heads/main)$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
sha256sum -c checksums.txt
```

---

## 12. Security

- **Attack surface.** Passive data types and pure functions: no I/O, no network, no secrets, no external code. Decoding untrusted JSON, and bounding its size, depth and field counts, is the consuming service's responsibility (`SECURITY.md`, Trust model).
- **Resource bound.** `ExpandCalls` is the one code path whose cost depends on its input: nested calls multiply. It refuses a missing budget (`ErrNoStageBudget`) and stops at the budget (`ErrPlanTooLarge`), so a crafted or mistaken plan cannot exhaust a consumer's memory (§5.2).
- **No shared mutable state.** No exported variable can be changed by one importer to affect another; the allowlist is a function returning a copy (§5.6).
- **Dependencies.** None in the library (§3.1). govulncheck runs on every change (§10.4), and Trivy and OWASP Dependency-Check on every change and every release (§10.6, §11.2).
- **Supply chain.** Every action is pinned to a commit SHA and the quality gate fails an unpinned one; checkouts never persist credentials; the validate workflows receive one read-only secret, passed explicitly; releases are Cosign-signed and verified before publishing (§11.2); `CODEOWNERS` requires the workflow team's review on every path.
- **Known gaps in release integrity.** No ruleset protects the release tags, and GitHub releases are mutable. A moved tag is caught by an existing consumer's `go.sum`, but this private module is fetched with `GONOSUMDB`, so a fresh `go get` would not consult the public checksum database and would receive the moved tag's code. Protecting `refs/tags/v*` against update and deletion, and enabling immutable releases, closes both (§13).
- **Reporting.** By email, per `SECURITY.md`, never in a public issue.

---

## 13. Open Questions and Sign-off Register

| Item | Owner | Status |
| --- | --- | --- |
| ~~`CompiledCollaboration.SchemaVersion`~~ | Definition Service | **Closed:** Definition stamps it at publish and Execution checks it against `CurrentSchemaVersion` (§7.1). One major exists, so the per-major strategy layer of `execution_service.md` §2.5 is not built; it is added with the second major. |
| ~~`Extras`/`IOMapping` key registry~~ | Definition Service / Execution team | **Closed:** the registry is empty by design; a key is added to §6 when it is given a meaning. |
| ~~`platform-models` naming collision~~ | IAM | **Closed (rev 2.21):** IAM dropped `platform-models` without building it, so no collision remains and `workflow-models` stays the one home of the types it holds (Appendix A #1). |
| ~~This module's own event `.v2` dual-publish window~~ | Execution team | **Closed (N/A):** `pkg/events` was retired (rev 2.4, §4.7) before this was needed; Execution's 30-day outbound precedent (`execution_service.md` §6.8) is the number to carry over if an event is ever added back (§7.2). |
| ~~`CompiledPlan.TaskQueue` tier-based routing~~ | Definition Service | **Closed (decided):** Definition stamps the default queue; tier routing is not built and the field is documented intent (§4.2). |
| ~~`DepartmentDef.IAMDepartmentID` never populated~~ | Definition Service | **Closed:** Definition fills it from the lane's `dept_id` (§4.2). |
| ~~Merge and tag `v2.0.0`~~ | Workflow team | **Closed (2026-10-12):** PR #5 (`develop` → `main`) merged and `v2.0.0` tagged on `main`; the release workflow published it (§11.2). |
| Definition on `/v2` with a stage budget everywhere | Definition Service | **In review:** pull request #5 (`feat/service`) pins `v2.1.1-rc.1` and passes `domain.MaxPlanStages` (1000) on every expansion (§8.3); closes when it merges to Definition's `main`, which does not import the module yet. |
| Execution imports the module | Execution Service | **In review:** pull request #10 (`feat/service`) imports `pkg/dsl` at `v2.0.1` on the `/v2` path, passes the 1000-stage budget and calls `ExternalWaits` on expanded collaborations (§8.2, §8.3); closes when it merges to Execution's `main`, which does not import the module yet. |
| ~~Branch protection on `develop`~~ | Org admins | **Closed:** `develop` is retired (rev 2.26) and all work branches from `main`, which has the rules. An org admin deletes the remote branch. |
| Dockerfile-less repository exemption | Org admins | **Accepted, not a blocker.** Requested — the org ruleset (id 17391267) requires `Build image (cache)` and `Smoke tests` on `main`; an exemption would let `ci.yml` drop its two remaining no-op jobs. `Lint Dockerfile` is not required and is gone (rev 2.25). |
| Dependabot | Workflow team | **Accepted, not a blocker.** Off by decision (`dependabot.yml.disabled`, as in `platform-pgcommon` and `iam-org-membership`). Enabling it needs the `/` gomod and `github-actions` entries already in that file; `tools/` is not given to Dependabot and is bumped by hand (§3.1). |
| Published copy of this document | Workflow team | **Open:** the design repo's copy matched through rev 2.27; revs 2.28–2.29 are synced from this one after they merge. The copy is in no local checkout here, so the sync is a manual step. |
| Release tags unprotected | Repository admins | **Open (security):** no ruleset covers `refs/tags/v*`; anyone with write access can delete or move `v2.0.0`/`v2.0.1`, and a fresh `go get` (with `GONOSUMDB`) would not detect a moved tag. Add a tag ruleset blocking update and deletion (§11.2, §12). |
| GitHub releases mutable | Repository admins | **Open:** `v2.0.0` and `v2.0.1` are not immutable releases, so their assets can be replaced; enable immutable releases (§11.2). |
| Code-owner approvals depend on two people | Workflow team / org admins | **Open:** `main` needs one code-owner approval and the `workflow` team has two members, so neither can merge their own work while the other is unavailable. Add a member or an emergency bypass (§10.2). |
| `go 1.26.9` directive | Workflow team | **Noted:** a patch-level minimum forces every consumer's `go` line to at least `1.26.9`; both are already there. Loosening it (e.g. `go 1.26`) would be a deliberate change. |


### Sign-off

| Check | Evidence |
| --- | --- |
| Code and gates | `make ci` passes (tidy, format, vet, lint, architecture rules, diagram sync, vulnerability scan, race tests, 97% coverage gate at 98.5%); the API-compatibility check is blocking at release (§10) |
| Contract | The golden plans round-trip, and Definition's `TestGolden` reproduces all three byte-for-byte against `v2.0.1` (2026-10-13) and the later pin; both consumers pin `v2.1.1-rc.1` and pass a 1000-stage budget on every `ExpandCalls` in open, unmerged `feat/service` pull requests (Definition #5, Execution #10); neither service's `main` imports the module yet (§8) |
| Documents | This LLD, `README.md`, `ARCHITECTURE.md`, `VERSIONING.md` and `CHANGELOG.md` were checked against the code, the workflows and the tags; the design repo's copy of this LLD is identical (pair diff empty) |
| Register | Two items in review — the consumer adoptions, closing when Definition #5 and Execution #10 merge; four open — unprotected release tags, mutable releases, the two-person approval dependency and the LLD's design-repo sync; one noted (the `go 1.26.9` directive); two accepted — the org-admin exemption and Dependabot |

**Signed off:** Workflow team, 2026-10-13, for `v2.0.1`.

---

## Appendix A — Design Decisions

| # | Decision | Rationale |
| --- | --- | --- |
| 1 | Named `workflow-models`, not `platform-workflow-dsl` or `platform-models` | Broadens the earlier DSL-only name once the module also holds event and enum types; `platform-models` is IAM's own unbuilt, platform-wide name (`iam-hld.md` §15.4) carrying a cross-team-review requirement this actively-changing, 2-service module doesn't need — referred to IAM (`IAM/platform-models-status-sync.md`), not claimed here. **Update (rev 2.21):** IAM dropped `platform-models` without building it; the referral is closed and the name stays `workflow-models`. |
| 2 | A shared Go module, not a hand-maintained JSON Schema or proto message | The Go structs are already the source of truth; publishing them as an imported module makes a new field/element a compile-time Go error the instant a consumer bumps the dependency. Proto was rejected for the plan shape specifically: `ExecutionStep` is a 7-way, recursive, variant-heavy union, both consumers are already Go, and a `.proto` would itself become a second hand-synced source of truth. |
| 3 | Wire contract and in-process contract are two separate, both-required artifacts for events | The Glue-registered JSON Schema stays the cross-language wire authority (governed by `platform-schemagov`); this module's Go struct is the Go-side compile authority. A golden round-trip test (§9) is the tripwire that fails CI if they diverge — this module complements schema governance, it doesn't replace it. |
| 4 | Moving `TemplatePublishedPayload` here changes nothing about `platform-schemagov`'s extraction pipeline | Moot — `TemplatePublishedPayload`/`pkg/events` no longer exist (rev 2.4, §4.7); retained as the historical record of the original placement rationale. |
| 5 | The module's real value is working around Go's `internal/` package visibility, not reducing AsyncAPI/Glue-side duplication | Moot — the concrete case this decision was built around (`TemplatePublishedPayload`) no longer exists; `pkg/events` was retired at rev 2.4 (§4.7). Retained as the historical record of the module's original justification. |
| 6 | Scope rule: only what both services actually need | A type only one side reads or writes stays in that service's own domain package; the rule governs `pkg/enums` alone today (§2.2) — `pkg/events` no longer exists (§4.7). Execution's 18 outbound + 5 inbound payloads and their enums remain Execution-only (§2.2). |
| 7 | `platform-events`' `Envelope[T]` is not re-exported | Both services already import `platform-events` directly for it; a re-export is a minor convenience, not something either service requires from this module. |
| 8 | Definition migrates via direct reference to the module, not a type alias | Direct reference gives one source of truth for the type with no indirection layer through `domain`, at the cost of a wider one-time diff — 247 occurrences across 27 files, versus the alias approach's 2-file change (`compiled_plan.go`/`eventpayloads.go`). `.go-arch-lint.yml`'s import-direction rules need no edit either way: `depOnAnyVendor: true` leaves vendored-module imports unrestricted regardless of which internal component does the importing (§8). |
| 9 | `Extras`/`IOMapping` unknown-key decode policy is asymmetric by prefix, not uniform | An unrecognized `exec.`-prefixed key is routing/gating semantics this build predates and must hard-fail; any other unrecognized key is a Zeebe custom property that must soft-ignore, since hard-failing on it would block Definition from adding a UI-only or audit-only property (§6). |
| 10 | Unknown `ExecutionStep` variant is a hard error; unknown `StageDef.Type` tolerates | A missing control-flow discriminator is workflow corruption with no safe default; a new stage type beyond `prep`/`review`/`approve` is an intentional, forward-compat product surface IAM may extend, matching the compiler's own `UNKNOWN_STAGE_TYPE` warning-not-error policy (§6). |
| 11 | `StageDef.ConnectorType` is a dedicated field, not parsed out of a compound `Type` string (`"connector:<name>"`) at runtime | Definition Service already parses the BPMN `connector:` prefix once, at compile time (`definition_service.md` §4.1.2); carrying the raw compound string forward would make Execution Service re-parse it, a repeated-parsing pattern the module has no other precedent for. Matches `department_id`'s own "needs efficient filtering, deserves a real field" precedent. `StageDef.IOMapping` reuses `ExecutionStep`'s existing `IOMapping`/`IOVar` shape rather than inventing a second one, for the same reason `ExecutionStep.IOMapping` itself was reused instead of a bespoke shape when it was first introduced. |
| 12 | golangci-lint lives in a separate `tools/` module | A `tool` line is an ordinary requirement; in the root `go.mod` it put ~200 linter modules into every consumer's module graph, where they could move the consumer's own versions and surface in its vulnerability scans. The root module now has no requirements (§3.1), as in `platform-pgcommon`. |
| 13 | `ExpandCalls` has no "no limit" | Nested calls grow exponentially (a test expands 2^14 calls), so an unbounded expansion of a crafted or mistaken plan can exhaust the caller's memory. `maxStages <= 0` is refused with `ErrNoStageBudget` rather than read as unlimited (§5.2). |
| 14 | The BPMN allowlist is a function returning a copy | An exported slice variable let any importer change the list every other caller in the process read (§5.6). |
| 15 | No `skip-ci` label | A skipped required check counts as passing, so a label on a ready pull request allowed a merge no job had tested. Drafts still skip: GitHub refuses to merge one (§10.3). |
| 16 | Coverage gated at 97% | The same level as `platform-pgcommon`; the library's executable code is small and pure, and every error path is reachable from a test (§9.5). |
| 17 | CI keeps only the no-op jobs the org ruleset requires | `Build image (cache)` and `Smoke tests` stay in `ci.yml` because the ruleset on `main` (id 17391267) requires them and a required check that never reports blocks every pull request; nothing depends on them. `Lint Dockerfile` (not required) and every placeholder in `release.yml` (tags are not branch-protected) are gone (§10.2, §10.6). |
| 18 | Architecture diagrams are kept in sync by a check, not by hand | `iam-org-membership` keeps its embedded diagrams in sync by hand; here `make docs-check` (`platform-pgcommon`'s `docs-mermaid-sync.sh`) fails CI when an `ARCHITECTURE.md` block and its `.mmd` source differ, and `docs.yml` runs it on documentation-only changes (§10.4). |

## Appendix B — Section Map (rev 2.19 → rev 2.20)

Other documents (`definition_service.md`, this repo's README) and the revision rows up to 2.19 cite the old numbering. Old → new:

| Rev 2.19 | Rev 2.20 |
| --- | --- |
| §1 Overview & Status | §1 Document Overview (§1.1 problem, §1.2 status, §1.3 HTTP contracts, §1.4 wire vs. in-process) |
| §2 Package Reference: `pkg/dsl` | §4 Data Model (types) and §5 API Contract (functions) |
| §2.1–§2.5 | §4.1–§4.5 |
| §2.3 node keys and human tasks | §5.4 |
| §2.6 `ExpandCalls` | §5.2; its `ExternalWaits` part §5.3 |
| §2.7 `pkg/dsl/dsltest`: Golden Plans | §9.3 |
| §3 `pkg/events` | §4.7 |
| §4 `pkg/enums`, §4.1 `StageType` | §4.6 |
| §5 Scope Boundary | §2.2 |
| §6 Versioning, §6.1, §6.2 | §7, §7.1, §7.2 |
| §7 `Extras` / `IOMapping` Key Registry | §6 |
| §8 Definition Service Migration | §8.1 (Execution: §8.2) |
| §9 Test Plan | §9.4 |
| §10 Package / File Layout | §3 |
| §11 Build & Publish Conventions | §11.1 |
| §12 Repo Scaffolding | §3.3 |
| §13 Relationship to `compiled_plan_contract.md` | §1.5 |
| Appendix A: Design Decisions | Appendix A (rows 1–11 unchanged) |
| Appendix B: Open Items | §13 |
