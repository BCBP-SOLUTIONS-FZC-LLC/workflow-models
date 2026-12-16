# Architecture

This document describes the internal structure, dependency rules, and the produce/consume data flows of `workflow-models`.

`workflow-models` is a **private Go shared library** (`github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2`, Go 1.26.9) — never deployed, consumed by git tag through the Go module proxy — refining the compiled-plan contract between the Workflow subsystem's two services (LLD rev 2.32, `docs/lld/workflow_models_lib.md`, kept content-identical to the design repo's published copy). It carries every type that crosses the boundary between `workflow-definition-service` (producer: the BPMN compiler writes every field) and the Execution Service (consumer: the workflow function reads every field), the discriminators both need, and the few pure functions both must compute identically.

The module is **passive**: two packages of JSON-tagged structs and pure functions, plus a test-data package. It performs no I/O, holds no state and no secrets, opens no connection and has no runtime, no binary and no image. Its root `go.mod` has **no requirements**.

**Does not own:** decoding untrusted JSON or bounding its size/depth (each consuming service); the decode policy's enforcement — unknown `ExecutionStep` variant hard-fails, unknown `exec.` key hard-fails (Execution's decoder, LLD §6); Execution's 18 outbound events and the 5 IAM-owned inbound payloads it decodes, with their enums (Execution's own domain package); `platform-events`' `Envelope[T]` (imported directly by both services); the internal HTTP calls between the services (each service's OpenAPI document); the `Extras`/`IOMapping` key meanings (Definition and Execution jointly, LLD §6). IAM's planned `platform-models` library was dropped without being built, so no other library shares this one's scope (LLD §13).

---

## Package model

The module is organised as two public packages with one permitted edge, a test-data package, and a separate tools module. Both consuming services import the public packages directly — no type alias, no wrapper.

> Source: [`docs/architecture/mermaid/package-model.mmd`](docs/architecture/mermaid/package-model.mmd)

```mermaid
graph TD
    subgraph consumers["Consuming services — import the module by tag, never a replace directive"]
        def["workflow-definition-service<br/>BPMN compiler PRODUCES every DSL field<br/>runs ExpandCalls with its stage budget"]
        exe["Execution Service<br/>workflow function CONSUMES every DSL field<br/>runs ExpandCalls before interpreting"]
    end

    subgraph dsl["pkg/dsl — compiled-plan DSL (github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2)"]
        types["Wire types<br/>CompiledCollaboration · CompiledPlan · DepartmentDef · VisualElementDef<br/>StageDef · BoundaryTimer · ExecutionPlan · ExecutionStep<br/>ParallelBranch · ExclusiveBranch · SubWorkflowStep · CallPlanStep<br/>MessagePath · ErrorPath · TimerPath · IOMapping · IOVar"]
        funcs["Pure functions<br/>ExpandCalls (ErrPlanTooLarge · ErrNoStageBudget)<br/>ExternalWaits · BoundaryWaitKey · NodeKey<br/>StageDef.CreatesHumanTask · ExecutionStep.BoundarySteps<br/>IOVar.InputValue · IOVar.OutputKey"]
    end

    subgraph enums["pkg/enums — shared discriminators"]
        st["StageType: prep · review · approve<br/>send_task · receive_task · connector"]
        allow["AllowedBPMNElements()<br/>Tier-1 allowlist, a new slice per call"]
    end

    subgraph dsltest["pkg/dsl/dsltest — test data only"]
        golden["LibraryCalls · LibraryCallBoundaries · FlowOrder<br/>golden JSON written by Definition's TestGolden"]
    end

    subgraph tools["tools/ — separate module, never shipped"]
        lint["golangci-lint<br/>go tool -modfile=tools/go.mod"]
    end

    def --> types
    def --> funcs
    exe --> types
    exe --> funcs
    funcs --> types
    types --> st
    funcs --> st
    def --> allow
    golden -.->|"decoded by tests in"| def
    golden -.->|"decoded by tests in"| exe
```

| Package | Holds | Executable code |
|---|---|---|
| `pkg/dsl` | The compiled-plan wire types: `CompiledCollaboration` (root) → `CompiledPlan` (one per process that runs: the workflow's and each module's) → `DepartmentDef` (one per lane segment) → `StageDef` (one per task) → `ExecutionPlan`/`ExecutionStep` (control flow), and the variant, boundary and mapping types (LLD §4) | `ExpandCalls`, `ExternalWaits`, `BoundaryWaitKey`, `NodeKey`, `StageDef.CreatesHumanTask`, `ExecutionStep.BoundarySteps`, `IOVar.InputValue`/`OutputKey` (LLD §5) |
| `pkg/enums` | Six `StageType` constants (`prep`/`review`/`approve`/`send_task`/`receive_task`/`connector`) and the Tier-1 BPMN element allowlist (LLD §4.6) | `AllowedBPMNElements()` — returns a new slice per call |
| `pkg/dsl/dsltest` | Golden compiled collaborations, `//go:embed`ded (LLD §9.3) | `LibraryCalls()`, `LibraryCallBoundaries()`, `FlowOrder()` — each returns a copy |
| `tools/` | A separate module holding golangci-lint | none — never shipped, left out of the module zip and the release archive |

---

## Package dependency graph

Arrows represent Go `import` relationships (module-internal only) — this graph mirrors `.go-arch-lint.yml` component-by-component, which `Validate / Test` enforces with go-arch-lint v1.19.0 (`make arch-lint`).

> Source: [`docs/architecture/mermaid/package-dependencies.mmd`](docs/architecture/mermaid/package-dependencies.mmd)

```mermaid
graph LR
    enums(["pkg/enums<br/>(leaf)"])
    dsl(["pkg/dsl"])
    dsltest(["pkg/dsl/dsltest"])
    dsl_test(["pkg/dsl *_test.go<br/>(package dsl_test)"])

    dsl --> enums
    dsltest --> dsl
    dsl_test -.->|"tests only — excluded from arch-lint"| dsltest
```

| Component | Path | May depend on | Actually imports |
|---|---|---|---|
| `enums` | `pkg/enums` | nothing | standard library only (`slices`) |
| `dsl` | `pkg/dsl` | `enums` | `enums` (`stage.go`, `external.go`) + standard library |
| `dsltest` | `pkg/dsl/dsltest` | `dsl` | standard library only (`bytes`, `embed`) — the edge is permitted, unused |

Test files are excluded from the rules (`excludeFiles: '.*_test\.go$'`), so `dsl_test` and `dsltest_test` may import `dsltest`. `depOnAnyVendor: false` and the requirement-free root `go.mod` mean a new third-party import fails twice: `make tidy-check` and arch-lint.

---

## Produce/consume flow

Unlike a layered service, this module's architecture is a producer/consumer relationship across a service boundary. Definition compiles a BPMN version into a `CompiledCollaboration` and stores it **unexpanded** — calls stay `CallPlanStep`s referencing plans by name, so a module is compiled once however often it is called. Both services run the same `ExpandCalls` on it, so they derive identical node keys, IAM departments and outside waits without ever exchanging them.

> Source: [`docs/architecture/mermaid/produce-consume-flow.mmd`](docs/architecture/mermaid/produce-consume-flow.mmd)

```mermaid
sequenceDiagram
    participant Author as Workflow author
    participant Def as Definition Service (BPMN compiler)
    participant DSL as workflow-models (pkg/dsl)
    participant Store as workflow_version.compiled_plan_json
    participant Exe as Execution Service (workflow function)

    Author->>Def: publish BPMN version
    Def->>Def: compile one runnable pool + every called process
    Def->>DSL: build CompiledCollaboration{SchemaVersion: CurrentSchemaVersion}
    Def->>DSL: ExpandCalls(c, MaxUserTasks = 1000)
    alt over budget / broken call / bad boundary
        DSL-->>Def: ErrPlanTooLarge or dsl: error
        Def-->>Author: publish rejected (TASK_LIMIT_EXCEEDED, ...)
    else expands
        DSL-->>Def: expanded copy (input untouched)
        Def->>DSL: NodeKey · CreatesHumanTask · ExternalWaits
        Def->>Store: store the unexpanded collaboration as JSON
    end

    Exe->>Def: GET compiled plan (internal HTTP, OpenAPI)
    Def-->>Exe: JSON object, as stored
    Exe->>Exe: decode (unknown field: tolerate · unknown variant: fail)
    Exe->>Exe: SchemaVersion has a strategy? else fail closed
    Exe->>DSL: ExpandCalls(c, budget)
    DSL-->>Exe: SubWorkflowSteps with call-scoped departments
    Exe->>DSL: NodeKey · CreatesHumanTask · ExternalWaits
    Exe->>Exe: runSteps — one variant per step
```

The compiled plan travels as a JSON object over the internal HTTP compiled-plan read; the module's JSON tags are the wire contract, which is why a `json:"..."` tag change is always a major version (VERSIONING.md). The Execution Service does not import the module yet (LLD §8.2) — the right-hand half of the diagram is its specified design; Definition is on `v1.2.0` and moves to `/v2` per LLD §8.3.

---

## Call expansion flow

`ExpandCalls(c, maxStages)` is the one code path whose cost depends on its input: nested calls multiply, so a module called twice by a module called twice is four expansions. Every refusal happens before any output is returned; the input is never modified.

> Source: [`docs/architecture/mermaid/expand-calls-flow.mmd`](docs/architecture/mermaid/expand-calls-flow.mmd)

```mermaid
flowchart TD
    start(["ExpandCalls(c, maxStages)"]) --> nilc{"c == nil?"}
    nilc -->|yes| e1["error: no collaboration"]
    nilc -->|no| budget{"maxStages <= 0?"}
    budget -->|yes| e2["ErrNoStageBudget"]
    budget -->|no| plans["index plans by name<br/>skip nil · refuse duplicates<br/>checkBoundaries: TargetDept XOR Terminates, every path"]
    plans --> clone["clone c (JSON copy) — the input is never modified"]
    clone --> each["for each plan"]
    each --> ownstages["count the plan's own stages"]
    ownstages --> walk["walk every step list:<br/>top level · parallel/exclusive branches · sub-workflow plans<br/>stage, step, sub-workflow and call boundary paths"]
    walk --> iscall{"CallPlan step?"}
    iscall -->|no| next["next step"]
    iscall -->|yes| lookup{"plan exists?<br/>not already on the call chain?"}
    lookup -->|no| e3["error: unknown plan / call cycle"]
    lookup -->|yes| prep["clone called plan<br/>split Assignees: direct vs down the call path<br/>checkCalled · bindings"]
    prep --> count["count 1 for the call"]
    count --> adopt["adopt each called department as NodeID::dept<br/>bound: caller's Label + IAMDepartmentID<br/>scope boundary targets · apply assignees · count stages"]
    adopt --> budgetcheck{"over maxStages?"}
    budgetcheck -->|yes| e4["ErrPlanTooLarge"]
    budgetcheck -->|no| recurse["expand the called plan's own steps (nested calls)"]
    recurse --> sw["replace with SubWorkflowStep{NodeID, Name, Plan, paths}"]
    sw --> next
    next --> walk
```

- **Scoping.** A called department becomes `<call NodeID>::<department>` (`CallScopeSeparator`), composed through nested calls (`<outer>::<inner>::<department>`), so two calls of one module give distinct tasks and a task's node key is `<scoped department>/<NodeID>` (`NodeKey`).
- **Binding.** `CallPlanStep.Departments` binds a called department to a caller department; the clone takes the caller's `Label` and `IAMDepartmentID`. An unbound department keeps its own.
- **Assignees.** A key naming a task of the called plan replaces that task's default assignees for this call; a key with `::` is handed down the call path, the outermost call's entry winning.
- **Budget.** Each call counts one, each adopted stage one, the plan's own stages first. `maxStages <= 0` is refused (`ErrNoStageBudget`) — there is no "no limit".
- **Determinism.** Map-keyed inputs are walked in sorted order; the same input always yields byte-identical output.

---

## Outside waits flow

`ExternalWaits` names the waits only an outside party's answer can complete, once, for both services: Definition tells Tender which waits an instance can have, Execution finds the wait an answer addresses.

> Source: [`docs/architecture/mermaid/external-waits-flow.mmd`](docs/architecture/mermaid/external-waits-flow.mmd)

```mermaid
flowchart TD
    start(["ExternalWaits(c)"]) --> main{"c != nil and a plan named MainPlan?"}
    main -->|no| none["nil"]
    main -->|yes| sent["collect messages the main plan's send tasks send"]
    sent --> stages["1 · for each department, each stage, in order"]
    stages --> recv{"receive task whose message is not sent?"}
    recv -->|yes| w1["wait: Key = NodeKey(dept, stage)"]
    stages --> bnd{"BoundaryMessage with BoundaryID, message not sent?"}
    bnd -->|yes| w2["wait: Key = BoundaryWaitKey(NodeKey, BoundaryID), Boundary"]
    stages --> paths["2 · then sub-workflows inside each stage's<br/>BoundaryTimer / BoundaryMessage Steps"]
    paths --> subs["3 · then sub-workflows in the plan's steps, depth first:<br/>top level · parallel/exclusive branches · boundary paths"]
    paths --> sbnd{"sub-workflow MessagePath with BoundaryID, message not sent?"}
    subs --> sbnd
    sbnd -->|yes| w3["wait: Key = BoundaryWaitKey(sub-workflow NodeID, BoundaryID), Boundary"]
```

A wait whose message a send task of the same plan sends is not listed — the instance's own message buffer correlates it (LLD §4.5). A boundary with no `BoundaryID` cannot be addressed and is not listed. Pass an expanded collaboration: with two plans of one name the function reads the last, where `ExpandCalls` refuses.

---

## Data model

The wire shape, root to leaf. Every edge is a JSON field; `ExecutionStep` is a struct of mutually exclusive optional fields, not a tagged union — the variant is whichever field is set. Field-by-field tables with Go types, JSON tags and both services' usage: LLD §4.

> Source: [`docs/architecture/mermaid/data-model.mmd`](docs/architecture/mermaid/data-model.mmd)

```mermaid
graph TD
    collab["CompiledCollaboration<br/>main_plan · plans · schema_version"]
    plan["CompiledPlan<br/>name · task_queue · departments · execution · visual_elements"]
    dept["DepartmentDef<br/>id · label · iam_department_id · props · stages"]
    vis["VisualElementDef<br/>kind · id · name"]
    stage["StageDef<br/>type · activity · node_id · name · role · default_assignees<br/>due_date · follow_up_date · engine_note · extras<br/>is_zeebe_user_task · connector_type · io_mapping"]
    timer["BoundaryTimer<br/>boundary_id · duration · interrupting<br/>target_dept XOR terminates · steps"]
    msg["MessagePath<br/>message_name · boundary_id · interrupting<br/>target_dept XOR terminates · steps"]
    eplan["ExecutionPlan<br/>steps"]
    step["ExecutionStep — exactly one variant<br/>sequential · parallel · exclusive · sub_workflow · call_plan<br/>+ io_mapping · extras · message_paths"]
    par["ParallelBranch<br/>dept · steps"]
    exc["ExclusiveBranch<br/>target* · condition_expression · terminates<br/>steps · revert_to_*"]
    sub["SubWorkflowStep<br/>node_id · name · plan<br/>error_paths · timer_paths · message_paths"]
    callp["CallPlanStep<br/>node_id · name · plan · departments · assignees<br/>error_paths · timer_paths · message_paths"]
    errp["ErrorPath<br/>boundary_id · error_code · short_circuit<br/>target_dept XOR terminates · steps"]
    timp["TimerPath<br/>boundary_id · duration · interrupting<br/>target_dept XOR terminates · steps"]
    io["IOMapping → IOVar<br/>inputs / outputs: source · target"]

    collab -->|"plans[]"| plan
    plan -->|"departments[]"| dept
    plan -->|"visual_elements[]"| vis
    plan -->|execution| eplan
    dept -->|"stages[]"| stage
    stage -->|boundary_timer| timer
    stage -->|boundary_message| msg
    stage -->|io_mapping| io
    eplan -->|"steps[]"| step
    step -->|"parallel[]"| par
    step -->|"exclusive[]"| exc
    step -->|sub_workflow| sub
    step -->|call_plan| callp
    step -->|"message_paths[]"| msg
    step -->|io_mapping| io
    par -->|"steps[] (recursive)"| step
    exc -->|"steps[] (recursive)"| step
    sub -->|"plan.steps[] (recursive)"| step
    sub --> errp
    sub --> timp
    sub --> msg
    callp -->|"plan: by name"| plan
    callp --> errp
    callp --> timp
    callp --> msg
    errp -->|"steps[]"| step
    timp -->|"steps[]"| step
    msg -->|"steps[]"| step
    timer -->|"steps[]"| step
```

| Rule | Detail |
|---|---|
| One variant per step | `Sequential`, `Parallel`, `Exclusive`, `SubWorkflow` or `CallPlan`; `IOMapping`, `Extras` and `MessagePaths` may accompany it |
| Every boundary ends somewhere | `BoundaryTimer`, `MessagePath`, `ErrorPath`, `TimerPath` set exactly one of `TargetDept` and `Terminates`; `ExpandCalls` refuses both or neither |
| A boundary carries its whole path | `Steps` runs in the host's place (interrupting) or beside it; empty means only `TargetDept` runs |
| Calls are by name | `CallPlanStep.Plan` names a plan in `CompiledCollaboration.Plans`; `ExpandCalls` resolves it — no interpreter ever sees a `CallPlanStep` |
| Schema version is major-only | `SchemaVersion` is stamped `CurrentSchemaVersion` (`1`) at publish; Execution fails closed on a major it has no strategy for |
| Boundary types hold slices | Since `v1.4.0-rc.4` they are not comparable with `==` |

---

## Decode policy

The module defines the shape; each consumer's decoder enforces the policy on its side (LLD §6, Appendix A #9–#10).

| Input the decoder does not recognise | Policy | Why |
|---|---|---|
| `ExecutionStep` variant | **hard error, fail instance start** | A control-flow discriminator with no matching case is workflow corruption, not a forward-compat gap |
| `StageDef.Type` value | **tolerate** — a passthrough stage | A new stage type is an intentional, forward-compatible product surface; the compiler emits `UNKNOWN_STAGE_TYPE` as a warning |
| Top-level struct field | **tolerate** | Go's zero value is backward-safe for an additive producer change |
| `Extras`/`IOMapping` key with the `exec.` prefix | **hard error** | Routing/gating semantics this build predates |
| Any other `Extras`/`IOMapping` key | **soft-ignore, pass through, log at debug** | Zeebe custom properties are open by design |

---

## Failure domains

**Consistency invariants (CONS-1..3):**
- **CONS-1** — Both services derive node keys, IAM departments and outside waits from one function each (`ExpandCalls`, `NodeKey`, `ExternalWaits`), never from their own copies — the copies had already drifted before they moved here (LLD rev 2.12).
- **CONS-2** — The stored plan is the source; the expansion is derived. Definition stores the unexpanded collaboration and both sides expand it, so a module change never rewrites a published version.
- **CONS-3** — Golden plans are produced only by Definition's real publish (`TestGolden`) and run by Execution's tests: a change in the compiler's output is a failing Definition test, a new golden a changed file Execution's tests run.

**Failure invariants (FAIL-1..4):**
- **FAIL-1** — A broken collaboration fails as a whole. `ExpandCalls` returns an error and no partial output; its input is untouched (pinned by `FuzzExpandCalls`).
- **FAIL-2** — Expansion is bounded. A missing budget or a plan over budget is refused before memory grows with the call tree.
- **FAIL-3** — A consumer that predates a new control-flow variant fails the instance at start, never mid-run with a silently skipped step (decode policy).
- **FAIL-4** — No input crashes the library. Nil collaborations and nil plan entries are handled; 5 million fuzzed inputs produced no panic (LLD §9.2).

**Producer/consumer skew matrix:**

| Change | Old consumer, new producer | Outcome |
|---|---|---|
| New optional field | tolerates (zero value) | additive — minor version |
| New `StageType` value | passthrough stage | additive — minor version |
| New `ExecutionStep` variant | hard error at instance start | needs the consumer upgraded first |
| New `exec.` key | hard error | needs the consumer upgraded first |
| JSON tag renamed or removed | field silently lost | **major version**; apidiff and review gate it |
| `SchemaVersion` major bump | fails closed without a strategy | Execution's Factory/Strategy layer (`execution_service.md` §2.5) |

---

## Key invariants

| Invariant | Where enforced |
|---|---|
| The root module has no requirements | `go.mod` (no `require`); golangci-lint in `tools/go.mod`; `make tidy-check` and arch-lint (`depOnAnyVendor: false`) |
| Only `dsl → enums` and `dsltest → dsl` edges exist | `.go-arch-lint.yml`, checked in `Validate / Test` |
| A `json:"..."` tag change is a major version | VERSIONING.md; `api-compat` (apidiff) blocks an incompatible non-major release |
| `ExpandCalls` never modifies its input | `clone` before any rewrite; `TestExpandCalls_IsDeterministicAndLeavesItsInputAlone`, `FuzzExpandCalls` |
| `ExpandCalls` is deterministic | Sorted map traversal; `TestExpandCalls_IsDeterministicAndLeavesItsInputAlone` |
| Expansion is bounded | `ErrNoStageBudget` on `maxStages <= 0`, `ErrPlanTooLarge` past it; `TestExpandCalls_RefusesAMissingBudget`, `..._OverTheStageBudget_IsPlanTooLarge`, `..._CallsCountTowardTheBudget` |
| No `CallPlanStep` survives expansion | `ExpandCalls` replaces every one, in every step list and boundary path; `FuzzExpandCalls` |
| Every boundary sets exactly one of `TargetDept` and `Terminates` | `checkBoundaries`/`checkStepBoundaries`; `TestExpandCalls_RefusesABoundaryThatNeitherTargetsNorTerminates`, `..._RefusesABadBoundaryNestedInAPath` |
| No exported state can be changed by an importer | `AllowedBPMNElements()` and `dsltest` accessors return copies; `TestAllowedBPMNElementsReturnsACopy` |
| A node key is `<department>/<task>`, and department IDs never contain `/` | `NodeKey`; lane names without `~`, `/` or `::` enforced by Definition's compiler |
| Every exported identifier is documented | revive `exported` + `package-comments` (`.golangci.yml`), in `Validate / Quality` |
| Coverage never drops below 97% | `.github/scripts/coverage-gate.sh` in `Validate / Test` |

---

## Distribution

### Module, not image

There is no container image, binary or Helm chart: the module is published by its git tag and fetched through the Go module proxy (`go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@vX.Y.Z`, `GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*`, never a `replace` directive). The module zip leaves `tools/` out, since it is its own module. `make build` is a compile-check only.

### CI pipeline

Every push and pull request to `main` or `master` runs `ci.yml`. Six checks are required on `main` by the org-wide ruleset (id 17391267). Two of them, `Build image (cache)` and `Smoke tests`, are no-op jobs kept only so the ruleset resolves — there is no Dockerfile, image or runtime; nothing depends on them, and they go once org admins exempt this repo. The release pipeline has none (LLD §10–§11).

> Source: [`docs/architecture/mermaid/ci-pipeline.mmd`](docs/architecture/mermaid/ci-pipeline.mmd)

```mermaid
graph LR
    changes["Detect changes<br/>docs-only? draft PR?"]
    vt["Validate / Test / test<br/>race + coverage ≥ 97% · arch-lint · build"]
    vq["Validate / Quality / quality<br/>mod-verify · SHA pins · fmt · tidy · vet · lint · CI-script tests · diagram sync · govulncheck"]
    vd["Validate / Dependencies<br/>OWASP Dependency-Check · CVSS 7"]
    api["API compatibility<br/>apidiff — informational"]
    trivy["Trivy CVE scan<br/>fs scan · SARIF · SBOM (tools/ skipped)"]
    bi["Build image (cache)<br/>no-op — org ruleset only"]
    smoke["Smoke tests<br/>no-op — org ruleset only"]
    prs["PR summary<br/>pull requests only"]

    changes --> vt & vq & vd & api & bi & smoke
    vt --> trivy
    vt & vq & vd & api & trivy & bi & smoke --> prs
```

### Release pipeline

A pushed `vX.Y.Z` tag runs `release.yml`: nothing is published until every gate has passed at the tagged commit, and the GitHub Release is the signed record of the tag the module proxy serves (LLD §11).

> Source: [`docs/architecture/mermaid/release-pipeline.mmd`](docs/architecture/mermaid/release-pipeline.mmd)

```mermaid
graph LR
    verify["Verify tag + CHANGELOG<br/>tag at HEAD · on origin/main · major = /vN"]
    vt["Validate / Test"]
    vq["Validate / Quality"]
    vd["Validate / Dependencies<br/>OWASP Dependency-Check · CVSS 7"]
    api["API compatibility<br/>BLOCKING unless major bump"]
    trivy["Trivy CVE scan<br/>fails on CRITICAL/HIGH/UNKNOWN · SBOM"]
    src["Build source archive<br/>git archive without tools/ + .sha256"]
    pub["GitHub Release<br/>notes · checksums.txt · Cosign sign-blob + verify"]

    verify --> vt & vq & vd & api
    vt --> trivy
    vt & vq --> src
    verify & vt & vq & vd & api & trivy & src --> pub
```

### Versioning safety

Major versions 2 and later live at a `/vN` path; the release refuses a tag whose major does not match. Tags are never moved; `v1.2.0` and `v1.4.0-rc.N` stay published at the pre-`/v2` path. That is policy, not enforcement: no ruleset protects `refs/tags/v*` and the GitHub releases are mutable (LLD §13).

---

## Testing strategy

- **Round-trip** (`pkg/dsl/roundtrip_test.go`) — marshal a fixture holding every field → JSON → unmarshal → `reflect.DeepEqual`: the drift tripwire for a field or tag that stops round-tripping.
- **Behaviour** — `expand_test.go` (bindings, scoping, nested calls, call-path assignees, reference rewriting in every step list, every refusal including errors raised inside branches, sub-workflows, boundary paths and called modules, the budget, determinism, an untouched input); `external_test.go` (stages, sub-workflows, sub-workflows on parallel and exclusive branches, nil input); `stage_test.go`; `iomapping_test.go`; `enums_test.go` (wire values, an allowlist with no empty or duplicate name, returned as a copy).
- **Fuzz** (`fuzz_test.go`, `FuzzExpandCalls`) — arbitrary collaborations through `ExpandCalls` and `ExternalWaits`: no panic, no `CallPlanStep` after a successful expansion, input never modified. `go test` replays the seeds; `make test-fuzz` searches further.
- **Examples** (`example_test.go`) — `ExampleExpandCalls`, `ExampleExternalWaits`: the godoc examples, their output checked as tests.
- **Golden plans** (`pkg/dsl/dsltest`) — three compiled collaborations from Definition's real publish; `dsltest_test.go` pins, after `ExpandCalls`, the exact node keys, each call's tasks in the caller lane's IAM department, call-site, path and task defaults, and each boundary's terminating path. Execution's tests run them end to end through Temporal.

Tests sit next to the code in black-box packages (`dsl_test`, `enums_test`) — idiomatic Go, not the services' `test/unit/` tree; there is no integration or e2e tier because there is no I/O. `make test-ci` runs everything with `-race` and cross-package coverage into `coverage.out`; `.github/scripts/coverage-gate.sh` gates it at **97%** (last run **98.4%**; the only uncovered statements are `clone`'s unreachable JSON error branches).

---

## Consumer conformance checklist

Before a service builds on `pkg/dsl`, verify the following.

**Dependency**
- [ ] Import `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/...` at a tagged version — never a local `replace`, never a vendored copy of the types, never a type alias layer.
- [ ] Read CHANGELOG.md before bumping; a major version is a breaking change by definition.

**Decoding**
- [ ] Decode with plain `encoding/json` — do not use `DisallowUnknownFields()`: an unknown top-level field must be tolerated.
- [ ] Fail the instance at start on an `ExecutionStep` with no variant you handle; never skip the step.
- [ ] Treat an unrecognised `StageDef.Type` as a passthrough stage, not an error.
- [ ] Hard-fail on an unknown `exec.`-prefixed `Extras`/`IOMapping` key; pass any other unknown key through.
- [ ] Check `SchemaVersion` against the majors you support and fail closed otherwise.
- [ ] Bound payload size and nesting depth yourself — the module never decodes untrusted JSON.

**Expansion and keys**
- [ ] Run `ExpandCalls` with a positive budget before interpreting a plan; never interpret a `CallPlanStep`.
- [ ] Key tasks, assignees and overrides by `NodeKey`, decide assignees by `StageDef.CreatesHumanTask`, and address outside waits by `ExternalWaits`/`BoundaryWaitKey` — never by a local reimplementation.
- [ ] Do not split a node key anywhere but at its first `/`.

**Testing**
- [ ] Run your code against `dsltest`'s goldens, so a change in Definition's output reaches your tests as a changed file.

---

## Schema lifecycle

The compiled-plan DSL has no separate wire schema: the Go structs and their JSON tags are the only authority (LLD §1.4). `CompiledCollaboration.SchemaVersion` carries the DSL's **major** version, stamped `CurrentSchemaVersion` by the compiler at publish and stored immutably with the plan; additive changes never bump it. A breaking shape change bumps it and the module's major version together, and the consumer adds a strategy for the new major before the producer emits it. apidiff (`make api-compat`) reports every exported-API change since the last stable tag, informationally in CI and blocking at release. The event-versioning rule (`.v2` wire types, dual-publish) is dormant: no event lives in the module (LLD §7.2).

---

## Threat model

STRIDE analysis of `workflow-models`. A passive library has a small surface; every row is grounded in a mechanism in this repo.

| STRIDE | Threat | Component | Mitigation |
|--------|--------|-----------|------------|
| **Spoofing** | A tampered build of the module is substituted for a release | Release artifacts | `checksums.txt` over the source archive and SBOM is Cosign keyless-signed and verified against `release.yml@refs/tags/vX.Y.Z` before publishing; existing consumers' `go.sum` pins each version's hash. **Gap:** tags are unprotected and releases mutable — a moved tag reaches a fresh `go get` undetected (`GONOSUMDB`); fix in LLD §13 |
| **Tampering** | A third-party action in CI is retargeted to malicious code | `.github/workflows/` | Every action pinned to a 40-hex commit SHA; `Validate / Quality` fails an unpinned one; checkouts never persist credentials |
| **Tampering** | A crafted plan makes a consumer rewrite departments or assignees it should not | `ExpandCalls` | Bindings must name departments the caller owns; assignees must name tasks or calls the called plan has; cloned IDs may not collide with the caller's — each refused with an error |
| **Repudiation** | A breaking change ships without record | Release process | CHANGELOG section required by the release gate; apidiff blocks an incompatible non-major tag; signed GitHub Release per tag |
| **Repudiation** | A merge to `main` lands without an independent review | `main` ruleset | One code-owner approval required and dismissed on new pushes; the code-owner team has two members, so availability — not policy — is the weak point (LLD §13) |
| **Information Disclosure** | Secrets leak through CI into pull-request code | `Validate / Test`, `Validate / Quality` | Only `CI_REPO_READ_TOKEN` is passed, explicitly — no `secrets: inherit`; no private-module credential is ever written to disk |
| **Denial of Service** | A plan with nested calls expands exponentially and exhausts a consumer's memory | `ExpandCalls` | `ErrNoStageBudget` (no unbounded mode) and `ErrPlanTooLarge`; 4,000 calls expand in ~47 ms within budget |
| **Denial of Service** | Malformed input panics a consumer | `ExpandCalls`, `ExternalWaits` | Nil-safe; `FuzzExpandCalls` (5 million inputs, no panic) |
| **Elevation of Privilege** | One importer changes shared state another relies on (e.g. widens the BPMN allowlist) | `pkg/enums`, `pkg/dsl/dsltest` | No exported mutable variable: the allowlist and goldens are returned as copies |

**Out of scope (consumer and platform controls):** decoding untrusted JSON and bounding its size and depth; authorization of who may publish a workflow; transport security of the compiled-plan read; the `Extras`/`IOMapping` key semantics — each owned by the consuming services. Vulnerability reports follow SECURITY.md.

---

## Developer tools

There is no server, so no Swagger UI or AsyncAPI catalog; the API is Go, browsed as godoc.

| Command | Purpose |
|---|---|
| `make help` | Every target with a one-line description |
| `make godoc` | Serves the package docs, doc comments and checked examples via pkgsite at `http://localhost:8080` |
| `make ci` | Every CI gate locally: design-sync-check-test, tidy-check, docs-check, fmt-check, vet, lint, arch-lint, CI-script tests, vuln-check, test-ci, coverage-gate, build |
| `make test-fuzz` | Fuzzes `ExpandCalls`/`ExternalWaits` for `FUZZTIME` (default 60s); a failing input lands in `pkg/dsl/testdata/fuzz/` |
| `make api-compat` | Exported-API changes since the last stable tag (apidiff) |
| `make cover` / `make cover-func` | Coverage report (HTML / by function) |
| `make docs-check` | Every diagram under `docs/architecture/mermaid/` is embedded verbatim in this document |

`make setup` downloads both modules and installs `.githooks/pre-commit` (tidy-check, fmt-check, vet, lint).

---

## Session-specific decisions

Judgment calls made while bringing the module to `v2.0.0`, where the LLD was silent or had gone stale. Each is recorded in the LLD's Appendix A or revision history as well as here:

1. **golangci-lint in its own module.** Go treats a `tool` line as an ordinary requirement, so in the root `go.mod` it put ~200 linter modules into every consumer's module graph, where minimal version selection could move the consumer's own versions. It moved to `tools/go.mod`; the root has no requirements (Appendix A #12).
2. **No "no limit" expansion.** `maxStages <= 0` had meant unlimited, and Definition passed `0` on its publish and module-contract paths. It now returns `ErrNoStageBudget`; Definition passes a budget when it moves to `/v2` (Appendix A #13, LLD §8.3).
3. **The allowlist became a function.** An exported `[]string` let any importer change the list every other caller read (Appendix A #14).
4. **No `skip-ci` label.** A skipped required check counts as passing, so the label let a ready pull request merge untested; drafts still skip (Appendix A #15).
5. **Coverage gated at 97%,** `platform-pgcommon`'s level, once tests for errors raised deep inside branches and paths took coverage from 92.4% to 98.4% (Appendix A #16).
6. **`platform-models` dropped.** IAM never built it; the naming referral is closed and the module keeps its name (LLD rev 2.21).
7. **`ExternalWaits(nil)` returns nil,** matching `ExpandCalls(nil)`'s error instead of panicking — found by probing every exported function with nil input (LLD rev 2.23).
8. **CI keeps only the no-op jobs the org ruleset requires.** The ruleset on `main` (id 17391267) requires `Build image (cache)` and `Smoke tests`, which stay as no-ops nothing depends on; `Lint Dockerfile` was never required and is gone, and `release.yml` has no placeholders because tags are not branch-protected (Appendix A #17).
9. **Diagrams kept in sync by a check.** `iam-org-membership` syncs its embedded diagrams by hand; here `make docs-check` (from `platform-pgcommon`) fails CI on any difference, and `docs.yml` covers documentation-only changes (Appendix A #18). Writing them also showed that Mermaid reserves `call` as a word — node IDs avoid Mermaid keywords.

---

## Documentation assets

Architecture diagrams live as standalone Mermaid source files under `docs/architecture/mermaid/` and are embedded into this document verbatim as fenced code blocks; each section above carries a `> Source:` link back to its `.mmd` file. `make docs-check` (`.github/scripts/docs-mermaid-sync.sh`, also run by `Validate / Quality` and by `docs.yml` on documentation-only changes) fails when a block and its file differ — edit the `.mmd` file, then copy it into the block.

> Source: [`docs/architecture/mermaid/documentation-assets.mmd`](docs/architecture/mermaid/documentation-assets.mmd)

```mermaid
graph LR
    subgraph sources["Documentation sources"]
        mmd["docs/architecture/mermaid/<br/>9 × .mmd source diagrams"]
        arch["ARCHITECTURE.md<br/>embeds mermaid blocks + prose"]
        lld["docs/lld/workflow_models_lib.md<br/>LLD — authoritative design"]
        readme["README.md<br/>scope · quick start · package reference"]
        claude[".claude/CLAUDE.md<br/>repo guidance for Claude Code"]
        godoc["doc comments + example_test.go<br/>enforced by lint, examples checked by tests"]
        policy["VERSIONING.md · CHANGELOG.md<br/>CONTRIBUTING.md · SECURITY.md"]
    end

    subgraph rendered["Rendered by"]
        github["GitHub<br/>Markdown + Mermaid preview"]
        ide["IDE<br/>Mermaid Preview plugin"]
        live["mermaid.live<br/>online renderer"]
        pkgsite["make godoc<br/>pkgsite at localhost:8080"]
        claude_ai["Claude Code<br/>context-aware assistance"]
    end

    mmd -->|"embedded verbatim<br/>(make docs-check)"| arch
    arch --> github & ide
    mmd --> live & ide
    lld --> github & claude_ai
    readme --> github
    claude --> claude_ai
    godoc --> pkgsite
    policy --> github
```

| Document | Description |
|----------|-------------|
| [`docs/lld/workflow_models_lib.md`](docs/lld/workflow_models_lib.md) | Full LLD — field-by-field types (§4), API contract and error taxonomy (§5), decode policy (§6), CI (§10), release (§11), open-question register (§13), design decisions (Appendix A) |
| [`docs/architecture/README.md`](docs/architecture/README.md) | Standalone Mermaid diagram set index (the 9 `.mmd` files embedded above) |
| [`README.md`](README.md) | Scope, quick start, package reference |
| [`VERSIONING.md`](VERSIONING.md) | SemVer rules, the wire-format guarantee, release process, verifying a release |
| [`CHANGELOG.md`](CHANGELOG.md) | Per-version changes |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Development setup, adding a type or field, PR checklist |
| [`SECURITY.md`](SECURITY.md) | Vulnerability reporting, trust model |
| [`.claude/CLAUDE.md`](.claude/CLAUDE.md) | Repo guidance for Claude Code |

Render a diagram locally: open any `.mmd` file in a Mermaid-aware IDE (VS Code + Mermaid Preview, IntelliJ + Mermaid plugin) or paste into [mermaid.live](https://mermaid.live).
