# Changelog

All notable changes to `workflow-models` are documented here. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versioning follows [SemVer 2.0.0](https://semver.org/spec/v2.0.0.html) as [VERSIONING.md](./VERSIONING.md) applies it — the public contract is the Go API of `pkg/dsl`/`pkg/enums` **and** the JSON wire shape, so a `json:"..."` tag change is a major version.

This is a library: a version is a git tag consumers `go get` (`…/workflow-models/v2` from `v2.0.0`), never a deployment. `[2.0.0]` is released: `release.yml` published it as the release notes when `v2.0.0` was tagged on `main`. Each section lists what consumers must change; the *Known gaps* of the current section are the cross-repo items still open (LLD §13).

## [Unreleased]

### Changed

- The library is built and tested with Go 1.27.5 (`toolchain` in `go.mod`), with golangci-lint v2.16.0 and govulncheck v1.11.0. The `go` directive, the minimum a consumer needs, stays at 1.26.9.

### Security

- **CI runs OWASP Dependency-Check on `go.mod`** (`validate-dependencies.yml`), as the platform libraries do. A finding of CVSS 7 or above fails the pull request, `main` and the release. A suppression lives only in `config/dependency-check-suppressions.xml`, one CVE at a time, with its reason, owner and an expiry of 16 March 2027. It needs the organization secret `NVD_API_KEY`; a pull request without access to it is skipped with a notice.
- **A pull request shows only the required checks and the dependency scan.** The CHANGELOG check and the API report are steps of the quality job, and Trivy waits for the same jobs as in the IAM services. The separate `Detect changes`, `API compatibility`, changelog and docs checks are gone, with `detect-changes.sh` and `make ci-scripts-test`, and the scan results reach the Security tab from `main` only. A draft still skips the jobs; a pull request that changes only documentation now runs them.

## [2.1.1] - 2026-11-03

Shipped first as `v2.1.1-rc.1`. No type, function or wire change; the content of one list changes.

### Changed

- The documents name `v2.1.1-rc.1` as the consumers' pin.
- `enums.AllowedBPMNElements()` no longer lists `eventBasedGateway` and `intermediateCatchEvent`. Definition's compiler refuses both as planned and not yet implemented (`UNSUPPORTED_ELEMENT`), so listing them told designers they were allowed. The compiler's behaviour is unchanged; only the list its allowed-elements route serves shrinks.

## [2.1.0] - 2026-10-21

Shipped first as `v2.1.0-rc.1` (2026-10-14); `v2.1.0-rc.2` is the same code plus the design-sync check below, and `v2.1.0-rc.3` (2026-10-21) the same plus the role levels in the goldens. The release folds the three: the Definition and Execution pull requests pin `v2.1.0-rc.3`, whose code is this release's. Additive: no type or wire change; consumers on `v2.0.x` upgrade to read the shared condition parser.

### Added

- A check that the documents this repository keeps in the design repository still match their copies there: `make design-sync-check` (`DESIGN_DIR` reads a local checkout, otherwise `GH_TOKEN` reads `Haroon-BCBP/design`) compares the pairs listed in `scripts/design-sync.manifest`, and `make design-sync-check-test` tests the script. CI does not run it: the design repository is a personal repository that CI does not read, so the check runs locally only.
- `dsl.ParseCondition`, `dsl.Condition` (with `Matches`) and `dsl.ErrInvalidCondition`: the one branch-condition form, `[= ] field (=|==|!=) literal` with a string, number or boolean literal. Definition's validator refuses any other `ConditionExpression`, and the Execution Service's gateway evaluates with the same code, so a published condition always evaluates. A field absent from the result is unequal to every literal. Additive.

### Changed

- `dsltest`'s flow-order golden carries the condition `= decision = "review"`, the form the designer guide documents.
- The three golden plans give every human task a department role level, `preparator`, `reviewer` or `approver`, where they carried `engineering`, `ops` and `checker`; the services accept no other role (LLD rev 2.33). Only `role` values change.

## [2.0.2] - 2026-10-13

A documentation release: no behaviour, API or wire change (apidiff: none since `v2.0.1`; every JSON tag unchanged). `pkg/dsl` changes only in doc comments and gofmt alignment. Consumers on `v2.0.1` need not upgrade; `v2.0.2` carries the corrected godoc.

### Changed

- `ExecutionStep.MessagePaths` is documented as reserved: Definition's compiler never produces it (message boundaries go on `SubWorkflowStep`/`CallPlanStep`) and `ExternalWaits` does not read it. `ExternalWaits`' doc comment states the order of its result and is wrapped. No behaviour or API change.
- The documents record the repository's release-integrity and governance gaps (LLD rev 2.29, §13): no ruleset protects the release tags, GitHub releases are mutable, and `main`'s code-owner approval rests on a two-member team. "Tags are immutable" is stated as policy, not enforcement, until the tag ruleset exists.
- The documents state the consumers' real position: both adoptions are open pull requests (Definition #5, Execution #10) pinning `v2.0.1`; neither service's `main` imports the module yet. LLD rev 2.28 reopens the two register rows as in review; `ARCHITECTURE.md`'s outside-waits diagram shows boundary-path waits before step waits, as `ExternalWaits` returns them.

## [2.0.1] - 2026-10-13

### Fixed

- `ExternalWaits` also walks the `Steps` of a stage's `BoundaryTimer` and `BoundaryMessage`, so a sub-workflow with a message boundary inside a stage boundary's path is listed as an outside wait. Additive.

### Changed

- The `develop` branch is retired: CI runs on pushes and pull requests to `main` and `master`, and all work branches from `main`.
- The documents state the release position: Definition and the Execution Service are on `v2.0.0`, each with a stage budget of 1000 on every expansion.

## [2.0.0] - 2026-10-12

A new major version at module path `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2`. Relative to `v1.1.0` the exported API changed incompatibly (the removals listed under `[1.4.0-rc.2]` and the `Steps` changes under `[1.4.0-rc.3]` and `[1.4.0-rc.4]`), so under semantic versioning it is a major release and Go requires the `/v2` suffix. To upgrade, change every import from `.../workflow-models/pkg/...` to `.../workflow-models/v2/pkg/...`, then adapt to the removals below. The `v1.2.0` and `v1.4.0-rc.N` tags stay published at the old module path and are never moved.

### Breaking

- **Module path** is `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2`.
- **Removed** `CompiledCollaboration.Messages`, `MessageDef`, `CompiledPlan.Ignored`, `DepartmentDef.Ignore`, `ExecutionStep.CallPool` and `CallPoolStep` (see `[1.4.0-rc.2]`).
- **Changed** the boundary types (`BoundaryTimer`, `MessagePath`, `TimerPath`, `ErrorPath`) hold slices, so they are no longer comparable with `==` (see `[1.4.0-rc.4]`).
- **Changed** `ExpandCalls(c, maxStages)` refuses `maxStages <= 0` with the new `ErrNoStageBudget` instead of reading it as "no limit": nested calls grow exponentially, so an unbounded expansion could exhaust the caller's memory. Pass a positive budget (Definition's compiler already passes `MaxUserTasks`; its publish and module-contract paths passed `0`).
- **Changed** `enums.AllowedBPMNElements` is a function returning a new slice per call (`enums.AllowedBPMNElements()`), so no caller can change the allowlist another one reads.

### Added

- CI follows platform-pgcommon's structure: a `changes` job that skips documentation-only changes and draft pull requests and re-runs when a draft is marked ready; the validate workflows take a `skip` input. There is no `skip-ci` label: a skipped required check counts as passing, so a label would let a ready pull request merge with no test run.
- CI runs on pushes and pull requests to `develop` as well as `main` (and `master`).
- CI runs only the no-op jobs the org ruleset requires: `Lint Dockerfile` (never required) is removed, `release.yml` has no placeholder jobs (tags are not branch-protected), and Trivy depends only on `validate-test` instead of a placeholder image build.
- `Validate / Test` gates total statement coverage at 97% (`make test-ci` writes `coverage.out`; the PR summary shows the percentage) and runs arch-lint (go-arch-lint v1.19.0). New tests cover `ExpandCalls` errors raised inside branches, sub-workflows, boundary paths and called modules, a nil plan entry and the stage budget, and `ExternalWaits` through parallel and exclusive branches (coverage 92.4% → 98.4%).
- `ErrNoStageBudget`.
- `FuzzExpandCalls` (arbitrary input never panics, a successful expansion leaves no `CallPlan` step, the input is never modified) and godoc examples for `ExpandCalls` and `ExternalWaits`.
- Doc comments on every exported identifier and a package comment per package, enforced by revive's `exported` and `package-comments` rules.
- An API-compatibility check (apidiff): informational in CI, and a blocking gate in the release workflow that fails a non-major release whose exported API changed incompatibly.
- A release `verify` job (tag on `main`, major version matches the module path, CHANGELOG section present), a source archive with checksums, and a Cosign keyless-signed GitHub Release.
- `make tidy-check`, `make arch-lint` (`.go-arch-lint.yml`: `enums` is a leaf, `dsl` may import `enums`), `make ci-scripts-test` and `make api-compat`.

### Changed

- Every GitHub Action is pinned to a full commit SHA, and the quality gate fails an unpinned one.
- Go 1.26.9.
- The root `go.mod` has no requirements: golangci-lint lives in its own `tools/` module (`make lint` runs it with `go tool -modfile=tools/go.mod`), so its ~200 requirements stay out of the module graph of every service that imports this library. Trivy's filesystem scan, the SBOM and the release source archive leave `tools/` out.
- The reusable validate workflows receive only `CI_REPO_READ_TOKEN`, passed explicitly, and every checkout uses it with `github.token` as the fallback. The job ids are `build-image` and `smoke`; trivy-action caches its own database. The PR summary is written to the step summary too, does not fail on a fork's read-only token, and fails when change detection fails.
- `VERSIONING.md` and `SECURITY.md` follow the platform services' structure: the public contract now covers JSON tags, the node-key and scope formats, `ExpandCalls`'s refusals and output, and the goldens, not only exported names; the release process, tag scheme, verification commands and a compatibility matrix are spelled out; the security scope names the sensitive areas (`ExpandCalls`, department binding, node keys, shared state, supply chain).
- `README.md` follows the platform services' README structure (mental model, why, API overview with every function and wire type, input validation, architecture, integrating, local development, testing the contract locally, testing, configuration, security, observability, releases, CI, cross-service dependencies, out of scope, contributing). Its quick-start example used a department ID containing `/` and a non-ISO-8601 duration; the new one is compiled and run as part of this change.
- `ARCHITECTURE.md` follows the platform services' architecture document (package model, dependency graph, produce/consume, `ExpandCalls` and `ExternalWaits` flows, data model, decode policy, failure domains, invariants, distribution, testing, consumer checklist, threat model), with nine diagrams under `docs/architecture/mermaid/` kept identical by `make docs-check` (Validate / Quality, new `docs.yml`). It no longer claims `pkg/dsl` and `pkg/enums` have no edge.
- `make ci` runs every CI gate, `vuln-check` and `make coverage-gate` included; the pre-commit hook also runs `make vet`. The Makefile follows the platform service Makefiles' section layout and adds `make test-unit`, `make race`, `make test-fuzz` and a complete `make help`.

### Fixed

- `ExternalWaits(nil)` returns nil instead of panicking.
- Documentation that contradicted the code: `ARCHITECTURE.md`, `README.md` and `.claude/CLAUDE.md` said `pkg/dsl` and `pkg/enums` have no import edge (`pkg/dsl` imports `pkg/enums`); LLD §5.7 named Definition's task-limit code `BPMN_TASK_LIMIT_EXCEEDED` (it is `TASK_LIMIT_EXCEEDED`); the README's example used a department ID containing `/` and a non-ISO-8601 duration.

### Known gaps

- **Definition passes `0` to `ExpandCalls`** on its publish (`version_publish.go`) and module-contract (`module_contract.go`) paths, and is on `v2.0.0-rc.1`, which predates the budget check. Moving to `v2.0.0` it must pass a positive budget — through a port or configuration, since its `.go-arch-lint.yml` keeps `core/service` from importing `bpmn_compiler/validator` (LLD §8.3).
- **The Execution Service is on `v1.2.0`** at the pre-`/v2` path and passes `0` to `ExpandCalls` in its plan loading; moving to `v2.0.0` it takes the `/v2` imports and a positive budget.
- **`develop` has no branch protection** — CI runs there but is advisory until org admins add the rules `main` has.
- **Two no-op required checks** — `ci.yml` keeps `Build image (cache)` and `Smoke tests` because the org ruleset (id 17391267) requires them on `main`; they go once org admins grant a Dockerfile-less-repository exemption.
- **Dependabot stays off** by team decision (`dependabot.yml.disabled`); dependency and action bumps are manual.
- **The design repo's published copy of the LLD** needs revs 2.20–2.24.

### Current architecture notes

- Two public packages with one edge (`pkg/dsl → pkg/enums`), plus the test-data package `pkg/dsl/dsltest`; the root `go.mod` has no requirements (`ARCHITECTURE.md`).
- Definition stores collaborations unexpanded; both services run `ExpandCalls` with a positive budget, then key tasks by `NodeKey` and outside waits by `ExternalWaits`.
- The goldens in `pkg/dsl/dsltest/testdata/` are written only by Definition's `TestGolden` from its real publish.
- Coverage 98.4% against a 97% gate; `FuzzExpandCalls` ran 5 million inputs without a failure (2026-10-12).

## [1.2.0] - 2026-10-09

### Added

- `pkg/enums` tests pin the stage-type wire values and the BPMN allowlist.
- `.editorconfig`, `.githooks/pre-commit` (`make setup` installs it), a `changelog-check` workflow, and CI on `develop`.

### Changed

- The revive `exported` and `package-comments` rules are off; `exhaustive`, `nilerr`, `noctx`, `unconvert` and `unparam` are on.
- `README.MD` is now `README.md`. Comments are trimmed to the non-obvious.

## [1.4.0-rc.4] - 2026-10-08

### Added

- `BoundaryTimer`, `MessagePath`, `TimerPath` and `ErrorPath` carry `Steps`, the whole path the boundary leads to, and `BoundaryID`. An interrupting boundary runs its steps and ends its path; a non-interrupting one runs them beside the host. `ExecutionStep.BoundarySteps()` lists the paths of a step's boundaries.

### Changed

- `ExpandCalls` scopes and expands the steps of boundary paths, and its call, outside-wait and boundary walks look into them.
- The boundary types hold slices, so they are no longer comparable with `==`.

## [1.4.0-rc.3] - 2026-10-07

### Added

- `IOVar.InputValue(vars)` and `IOVar.OutputKey()`: the one rule for an `IOMapping`. An input `Source` of `=name` reads the variable `name` and any other text is a literal; an output `Source` names a key of the producer's result, `=` optional. Connector and call inputs read the author's `=name` through it.
- `MessagePath.BoundaryID`: the BPMN element ID of a message boundary event.
- `ExternalWaits(c)`, `ExternalWait` and `BoundaryWaitKey`: the receive tasks and message boundaries of an expanded main plan that no send task feeds, so only an outside party's answer completes them.

## [1.4.0-rc.2] - 2026-10-02

### Removed

- `CompiledCollaboration.Messages` and `MessageDef`, `CompiledPlan.Ignored`, `DepartmentDef.Ignore`, and `ExecutionStep.CallPool` with `CallPoolStep`. A document runs one pool; outside parties' pools and lanes produce nothing, so nothing sets them.

### Changed

- `AllowedBPMNElements` admits the diagram-only elements a modeler draws: `textAnnotation`, `text`, `association`, `documentation`, `property`, `dataInputAssociation`, `dataOutputAssociation`, `sourceRef` and `targetRef`.
- The goldens no longer carry `"messages": []`.

## [1.4.0-rc.1] - 2026-10-02

### Added

- `ExclusiveBranch.Steps`: a forward branch's work up to the gateway's join, run instead of `Target`.
- `dsltest.FlowOrder`: a golden whose tasks run in flow order across two lanes, with a return to a lane, a call on an exclusive branch, and a parallel fork whose branches share a lane.

### Changed

- `ExpandCalls` expands calls inside exclusive branch steps, follows `Assignees` paths through them, and checks their boundaries.
- A `DepartmentDef` is a stretch of one lane on one path, keyed by the lane's name, then `<lane>~<n>`.

## [1.3.0-rc.3] - 2026-10-01

### Added

- `NodeKey(deptID, stage)`: a stage's key in both services, `<deptID>/<NodeID>` or `<deptID>/<Type>` without a `NodeID`.
- `StageDef.CreatesHumanTask`: false for a connector, a send task and a receive task.
- `StageDef.Name`: the BPMN task's name.

### Changed

- The goldens are re-made by Definition's publish and carry each stage's name.

## [1.3.0-rc.2] - 2026-09-26

### Added

- `dsltest.LibraryCallBoundaries`: a golden with an interrupting timer boundary and an interrupting message boundary on calls, each leading to an end event.
- `Terminates` on `BoundaryTimer`, `MessagePath`, `ErrorPath` and `TimerPath`: the boundary's path ends at an end event. Every boundary sets exactly one of `TargetDept` and `Terminates`.
- `CallPlanStep.Assignees` keys may be a path of calls to a task further down (`Review_Check::Check_Task`); the outermost call's entry wins.

### Changed

- `ExpandCalls` refuses a boundary that sets both or neither of `TargetDept` and `Terminates`, and an `Assignees` path through a call the plan does not make. An empty target no longer stands for the end of a path.
- The goldens are re-made by Definition's publish: a laneless module's node keys name it by process id without its version (`CA_Eng::Process_Review/Review_Task`), every task has a default user, the module keeps its own message, and boundaries to an end event terminate.

## [1.3.0-rc.1] - 2026-09-25

### Added

- `ExecutionStep.CallPlan` / `CallPlanStep`: a `callActivity` that calls another plan of the collaboration, compiled once, with its department bindings, call-site default assignees and boundary paths.
- `ExpandCalls` and `ErrPlanTooLarge`: the shared, pure expansion of `CallPlan` steps into `SubWorkflowStep`s with call-scoped department IDs (`<NodeID>::<department>`). Definition and Execution both run it, so node keys and IAM departments agree. A consumer must run it before interpreting a plan: an interpreter that meets a `call_plan` step treats it as an unknown variant.
- `pkg/dsl/dsltest` with `LibraryCalls`: a golden compiled collaboration written by Definition's publish and run by Execution's tests.

## [1.2.0-rc.4] - 2026-08-29

### Removed

- `pkg/events` (`TemplatePublishedPayload`) and `enums.EventTypeTemplatePublished` — the `workflow.template.published` event is retired; its only real behavior (Execution's compiled-plan cache prewarm) was already dead code, leaving nothing but payload validation and dedup-recording. Definition Service no longer publishes it, and Execution Service no longer consumes it.

### Added

- `enums.AllowedBPMNElements` — the shared Tier-1 BPMN element allowlist (`design/LLD/definition_service.md` §4.1.2), read by Definition Service's compiler for enforcement and by its new `GET /bpmn/allowed-elements` discovery endpoint (§3.3.20) for the modeler UI's palette. Previously defined only as inline logic in Definition Service's own `bpmn_compiler` package with no shared representation. Audited against Definition Service's actual parser (`bpmncore`) before this list was wired as real enforcement there: added `task`, `dataStoreReference`, `timerEventDefinition`, `errorEventDefinition`, `messageEventDefinition`, `timeDuration`, `incoming`, `outgoing` — all already-supported elements the first pass of this list omitted, which would otherwise have started rejecting them the moment the compiler began enforcing this list.

## [1.2.0-rc.2] - 2026-08-14

### Added

- `CompiledCollaboration.SchemaVersion` — the DSL schema major version, stamped by the compiler at publish time. `dsl.CurrentSchemaVersion` is the value this module encodes.
- `enums.StageTypeConnector` and `StageDef.ConnectorType`/`StageDef.IOMapping` — the connector-task DSL shape (`design/LLD/workflow_connectors.md` §3), reusing the existing `IOMapping`/`IOVar` shape rather than a new one.

## [1.0.0] - 2026-07-27

### Added

- `pkg/dsl` — the compiled-plan DSL (`CompiledCollaboration`, `CompiledPlan`, `DepartmentDef`, `StageDef`, `ExecutionPlan`/`ExecutionStep` and its branch/step variants).
- `pkg/events` — `TemplatePublishedPayload`, the shared `workflow.template.published` event payload.
- `pkg/enums` — `StageType` constants and `EventTypeTemplatePublished`.
- Golden round-trip tests for `pkg/dsl` and `pkg/events`.
