# workflow-models

The shared compiled-plan contract of the Workflow subsystem — the **single definition of every type that crosses the boundary between `workflow-definition-service` and the Execution Service**. Definition's BPMN compiler produces every field of a compiled plan; Execution's workflow function consumes every field. This library holds those types, the discriminators both need, and the few pure functions both must compute identically: call expansion (`ExpandCalls`), node keys (`NodeKey`), outside waits (`ExternalWaits`) and the input/output source rule (`IOVar`). Nothing else.

**Repository:** `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models`
**Module:** `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2` · Go 1.26.9 · private module · a passive library: no runtime, no I/O, no binary, no image, no dependencies — consumed by git tag through the Go module proxy
**Design:** LLD rev 2.32 (`docs/lld/workflow_models_lib.md`, content-identical to the design repo's published copy) — the authoritative source; this README, `ARCHITECTURE.md` and the doc comments follow it.
**Status:** `v2.1.0-rc.3` is the latest functional tag and the one both services pin: the release candidate that adds the shared branch-condition parser and gives the goldens department role levels (CHANGELOG `[2.1.0]`; `rc.1` is the parser alone and `rc.2` adds the design-sync check; the three tags are on `feat/condition-grammar-and-role-levels`, the stable tag follows the merge to `main`); `v2.0.2` is the latest stable release (CHANGELOG `[2.0.2]`, documentation only — same code as `v2.0.1`), tagged on `main`. Definition and the Execution Service pin `v2.1.0-rc.3` and pass a 1000-stage budget on every `ExpandCalls` in open, unmerged `feat/service` pull requests (Definition #5, Execution #10); neither service's `main` imports the module yet (LLD §13).

---

## Mental model

| This library owns | It does NOT own |
|---|---|
| `pkg/dsl` wire types — `CompiledCollaboration` → `CompiledPlan` → `DepartmentDef` → `StageDef` → `ExecutionPlan`/`ExecutionStep`, the step variants, boundaries and mappings | Compiling BPMN, validating a diagram, storing or serving plans (Definition Service) |
| The JSON wire shape — every `json:"..."` tag is the contract | Running a plan, task creation, SLA timers, message correlation (Execution Service) |
| `ExpandCalls` — one expansion of `CallPlanStep`s into call-scoped `SubWorkflowStep`s, for both services | Decoding untrusted JSON and bounding its size or depth (each consuming service) |
| `NodeKey`, `StageDef.CreatesHumanTask` — a stage's key and whether it gets an assignee | Enforcing the decode policy — unknown variant / `exec.` key hard-fail (Execution's decoder) |
| `ExternalWaits`, `BoundaryWaitKey` — the waits only an outside party can complete | The meaning of `Extras`/`IOMapping` keys (Definition and Execution jointly, LLD §6) |
| `IOVar.InputValue`/`OutputKey` — the one `=name`-or-literal rule | Execution's 18 outbound events and the 5 IAM-owned inbound events it decodes, with their enums (Execution's own domain package) |
| `pkg/enums` — the six `StageType` values and the Tier-1 BPMN element allowlist | `platform-events`' `Envelope[T]` (imported directly by both services) |
| `pkg/dsl/dsltest` — golden compiled plans both services test against | Writing the goldens — only Definition's `TestGolden` does, from its real publish |

A type only one side reads or writes stays in that service's own domain package, not here. IAM's planned `platform-models` library was dropped without being built, so no other library shares this scope.

---

## Why this library exists

The compiled plan travels between the two services as JSON. Before this module each service hand-mirrored its types, and drift was found only when an instance failed at runtime — `eventBasedGateway` silently dropped by parsing, `inclusiveGateway` handled inconsistently, and two diverging copies of the node-key rule. Publishing the real Go types as one imported module means:

- A new field, step variant or stage type is a **compile error in a consumer** the moment it bumps the dependency, not a runtime surprise.
- Call expansion, node keys and outside waits are **computed by one function** both services call, so the keys Definition assigns defaults to are exactly the keys Execution creates tasks under.
- A golden round-trip test **fails CI** if the Go types drift from the wire shape, and golden plans from Definition's real publish run in Execution's tests.
- A JSON tag change is **gated as a major version** by apidiff at release, so a breaking wire change can never ship as a minor bump.

This is enforced structurally: the root `go.mod` has no requirements, `.go-arch-lint.yml` permits exactly two edges (`dsl → enums`, `dsltest → dsl`), and every exported identifier must carry a doc comment.

---

## API overview

**12 exported functions and methods, 17 wire types (plus the in-process `ExternalWait`), 2 error sentinels and 2 constants**, across `pkg/dsl` and `pkg/enums`, plus `pkg/dsl/dsltest`'s goldens. Source of truth: the doc comments (`make godoc`); full contract: LLD §4–§5.

### Functions — `pkg/dsl`

| # | Signature | Purpose |
|---|---|---|
| F-1 | `ExpandCalls(c *CompiledCollaboration, maxStages int) (*CompiledCollaboration, error)` | Copy of `c` with every `CallPlanStep` replaced by a `SubWorkflowStep`; called departments cloned as `<NodeID>::<dept>` and bound to the caller's IAM departments; `maxStages` must be positive |
| F-2 | `ExternalWaits(c *CompiledCollaboration) []ExternalWait` | Receive tasks and message boundaries of the main plan whose message no send task of the plan sends; nil for a nil `c` or no main plan |
| F-3 | `BoundaryWaitKey(host, boundaryID string) string` | `<host>#<boundaryID>` — the key of a boundary wait |
| F-4 | `NodeKey(deptID string, s *StageDef) string` | `<deptID>/<NodeID>`, or `<deptID>/<Type>` for a stage with no `NodeID` |
| F-5 | `(*StageDef).CreatesHumanTask() bool` | False for a connector, send task and receive task; true for every other stage, an unknown `Type` included |
| F-6 | `(ExecutionStep).BoundarySteps() [][]ExecutionStep` | The step paths of every boundary on a step (its own and its sub-workflow's or call's) |
| F-7 | `(IOVar).InputValue(vars map[string]any) any` | `=name` reads variable `name` (nil when unset); any other `Source` is the literal text |
| F-8 | `(IOVar).OutputKey() string` | The producer-result key an output reads: `Source` without its optional `=` |

### Functions — `pkg/enums` and `pkg/dsl/dsltest`

| # | Signature | Purpose |
|---|---|---|
| F-9 | `enums.AllowedBPMNElements() []string` | The Tier-1 BPMN element allowlist Definition's compiler enforces — a new slice per call |
| F-10 | `dsltest.LibraryCalls()` · `LibraryCallBoundaries()` · `FlowOrder() []byte` | Golden compiled collaborations (copies), with their `*File` path constants |

### Wire types — `pkg/dsl`

```text
CompiledCollaboration                 (root artifact: main_plan · plans · schema_version)
 ├─ Plans   []*CompiledPlan
 │            ├─ Departments []DepartmentDef
 │            │                ├─ Stages []StageDef
 │            │                │            ├─ BoundaryTimer  *BoundaryTimer
 │            │                │            ├─ BoundaryMessage *MessagePath
 │            │                │            └─ IOMapping *IOMapping (connector stages)
 │            │                └─ (props map)
 │            ├─ Execution ExecutionPlan
 │            │              └─ Steps []ExecutionStep
 │            │                         ├─ Parallel  []ParallelBranch      → Steps []ExecutionStep (recursive)
 │            │                         ├─ Exclusive []ExclusiveBranch     → Steps []ExecutionStep (recursive)
 │            │                         ├─ SubWorkflow *SubWorkflowStep
 │            │                         │                ├─ Plan ExecutionPlan (recursive)
 │            │                         │                ├─ ErrorPaths []ErrorPath
 │            │                         │                ├─ TimerPaths []TimerPath
 │            │                         │                └─ MessagePaths []MessagePath
 │            │                         ├─ CallPlan  *CallPlanStep       → a plan in Plans, by name (see ExpandCalls)
 │            │                         ├─ IOMapping *IOMapping → Inputs/Outputs []IOVar
 │            │                         └─ MessagePaths []MessagePath
 │            └─ VisualElements []VisualElementDef
```

`ExecutionStep` is a struct of mutually exclusive optional fields, not a tagged union — which variant applies is just which field is non-nil. Every boundary type carries `Steps`, the whole path it leads to.

| Type | Fields |
| --- | --- |
| `CompiledCollaboration` | `MainPlan string`, `Plans []*CompiledPlan`, `SchemaVersion int` (`CurrentSchemaVersion` = `1`) |
| `CompiledPlan` | `Name`, `TaskQueue string,omitempty`, `Departments []DepartmentDef`, `Execution ExecutionPlan`, `VisualElements []VisualElementDef,omitempty` |
| `VisualElementDef` | `Kind`, `ID`, `Name,omitempty` |
| `DepartmentDef` | `ID`, `Label`, `IAMDepartmentID string,omitempty`, `Props map[string]string,omitempty`, `Stages []StageDef` |
| `StageDef` | `Type string` (holds `enums.StageType*` values), `Activity`, `NodeID,omitempty`, `Name,omitempty`, `Role`, `DefaultAssignees []string,omitempty`, `DueDate,omitempty`, `FollowUpDate,omitempty`, `BoundaryTimer *BoundaryTimer,omitempty`, `BoundaryMessage *MessagePath,omitempty`, `EngineNote,omitempty`, `Extras map[string]string,omitempty`, `IsZeebeUserTask bool,omitempty`, `ConnectorType string,omitempty`, `IOMapping *IOMapping,omitempty` |
| `BoundaryTimer` | `BoundaryID,omitempty`, `Duration` (ISO 8601), `Interrupting bool`, `TargetDept,omitempty`, `Terminates bool,omitempty`, `Steps []ExecutionStep,omitempty` |
| `ExecutionPlan` | `Steps []ExecutionStep` |
| `ExecutionStep` | `Sequential []string,omitempty`, `Parallel []ParallelBranch,omitempty`, `Exclusive []ExclusiveBranch,omitempty`, `SubWorkflow *SubWorkflowStep,omitempty`, `CallPlan *CallPlanStep,omitempty`, `IOMapping *IOMapping,omitempty`, `Extras map[string]string,omitempty`, `MessagePaths []MessagePath,omitempty` |
| `MessagePath` | `MessageName`, `BoundaryID,omitempty`, `Interrupting bool`, `TargetDept,omitempty`, `Terminates bool,omitempty`, `Steps []ExecutionStep,omitempty` |
| `IOMapping` | `Inputs []IOVar,omitempty`, `Outputs []IOVar,omitempty` |
| `IOVar` | `Source`, `Target` |
| `ParallelBranch` | `DeptID` (`dept`), `Steps []ExecutionStep` (recursive) |
| `ExclusiveBranch` | `Target,omitempty`, `TargetStage,omitempty`, `TargetNodeID,omitempty`, `TargetName,omitempty`, `ConditionExpression` (no omitempty), `Terminates bool,omitempty`, `Steps []ExecutionStep,omitempty`, `RevertToDept/RevertToStage/RevertToNodeID/RevertToName,omitempty` |
| `SubWorkflowStep` | `NodeID,omitempty`, `Name`, `Plan ExecutionPlan` (recursive), `ErrorPaths []ErrorPath,omitempty`, `TimerPaths []TimerPath,omitempty`, `MessagePaths []MessagePath,omitempty` |
| `CallPlanStep` | `NodeID`, `Name,omitempty`, `Plan`, `Departments map[string]string,omitempty`, `Assignees map[string]string,omitempty`, `ErrorPaths`/`TimerPaths`/`MessagePaths,omitempty` |
| `ErrorPath` | `BoundaryID,omitempty`, `ErrorCode,omitempty`, `ShortCircuit bool` (no omitempty), `TargetDept,omitempty`, `Terminates bool,omitempty`, `Steps []ExecutionStep,omitempty` |
| `TimerPath` | `BoundaryID,omitempty`, `Duration`, `Interrupting bool`, `TargetDept,omitempty`, `Terminates bool,omitempty`, `Steps []ExecutionStep,omitempty` |
| `ExternalWait` | `Key`, `Message`, `Boundary bool` — in-process only, no JSON tags |

### Discriminators — `pkg/enums`

| Constant | Value | Dispatch (Execution) |
| --- | --- | --- |
| `StageTypePrep` | `"prep"` | `PrepActivity` |
| `StageTypeReview` | `"review"` | `ReviewActivity` |
| `StageTypeApprove` | `"approve"` | `ApproveActivity` |
| `StageTypeSendTask` | `"send_task"` | message dispatch |
| `StageTypeReceiveTask` | `"receive_task"` | message correlation |
| `StageTypeConnector` | `"connector"` | completed by `workflow-connectors` |

An unrecognised `StageDef.Type` is a valid forward-compatible passthrough, not membership in a closed set — the compiler emits `UNKNOWN_STAGE_TYPE` as a warning and compiles a passthrough `StageDef`. `StageDef.Type` is a plain `string`: populate it with a constant's value (`string(enums.StageTypeReceiveTask)`).

---

## Input validation

The library validates only what it computes: `ExpandCalls` refuses a collaboration it cannot expand safely, before returning anything, and never modifies its input. Conditions a caller handles programmatically are sentinels for `errors.Is`; every other refusal is a `dsl:`-prefixed error naming the plan, call or stage at fault (full taxonomy: LLD §5.7).

```go
out, err := dsl.ExpandCalls(c, maxStages)
switch {
case errors.Is(err, dsl.ErrPlanTooLarge):  // over budget — Definition reports TASK_LIMIT_EXCEEDED
case errors.Is(err, dsl.ErrNoStageBudget): // maxStages <= 0 — a programming error
case err != nil:                           // a broken collaboration — reject the plan
}
```

### Notable validation rules

| Rule | Enforcement |
|---|---|
| Expansion is bounded — there is no "no limit" | `maxStages <= 0` → `ErrNoStageBudget`; each call counts one, each stage one, the plan's own stages first → `ErrPlanTooLarge` past `maxStages` |
| A call names a plan that exists and does not call itself back | `dsl: call … names plan …, which is not in the collaboration` / `… closes a call cycle …` |
| Plan names are unique | `dsl: two plans are named …` |
| A binding names a department the called plan has and the calling plan owns (never another call's) | `dsl: call … binds department …` |
| An assignee names a task of the called plan, or a call it makes on the way down | `dsl: call … assigns task …` / `… assigns tasks through call …` |
| A cloned department never collides with the caller's, and no called department has an empty ID | `dsl: a call brings in department …` / `… a department with an empty id` |
| Every boundary sets exactly one of `TargetDept` and `Terminates`, in every plan, step list and boundary path | `dsl: plan …: a boundary … must name a target department or terminate, not both or neither` |
| Department IDs never contain `/` | A node key is `<department>/<task>` and is split at the first `/`; Definition's compiler forbids `~`, `/` and `::` in lane names |

---

## Architecture

```mermaid
graph LR
    enums(["pkg/enums<br/>(leaf)"])
    dsl(["pkg/dsl"])
    dsltest(["pkg/dsl/dsltest"])
    dsl --> enums
    dsltest --> dsl
```

Full narrative with nine diagrams — package model, produce/consume flow, `ExpandCalls` and `ExternalWaits` flows, data model, CI and release pipelines: [ARCHITECTURE.md](ARCHITECTURE.md).

### Dependency rules (enforced by `go-arch-lint` in CI)

| Component | May depend on |
|---|---|
| `enums` (`pkg/enums`) | Nothing internal — a leaf |
| `dsl` (`pkg/dsl`) | `enums` only |
| `dsltest` (`pkg/dsl/dsltest`) | `dsl` only |

Test files are excluded, so `dsl_test` may import `dsltest`. `depOnAnyVendor: false` plus a requirement-free root `go.mod` make any new third-party import fail both `make tidy-check` and arch-lint.

### Wire format and distribution

| Concern | Technology | Notes |
|---|---|---|
| **Wire format** | JSON, `encoding/json` | The struct tags are the contract; a tag change is a major version |
| **Schema version** | `CompiledCollaboration.SchemaVersion` | Major only, stamped `CurrentSchemaVersion` at publish; Execution fails closed on a major it has no strategy for |
| **Transport** | Definition's internal HTTP compiled-plan read | Owned by the services' OpenAPI documents, not this library |
| **Storage** | Definition's `workflow_version` row | The **unexpanded** collaboration — calls stay `CallPlanStep`s |
| **Distribution** | Go module proxy, git tags | Private (`GOPRIVATE`); `/v2` module path from `v2.0.0`; signed GitHub Release per tag |

### Dependencies

None. The root `go.mod` has no `require` block and `go.sum` is empty. golangci-lint lives in a separate module, `tools/go.mod`, so its ~200 modules never enter a consumer's module graph. govulncheck (`v1.1.4`), go-arch-lint (`v1.19.0`) and apidiff are pinned and run with `go run`/`go install`.

---

## Integrating with other services

### 1. Prerequisites

- `GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*` (and `GONOSUMDB`), with an SSH key or token able to read the org's private repos.
- Import by tag, never by `replace`:

```bash
go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@vX.Y.Z   # v2+ lives at the /v2 module path
go mod tidy
go mod vendor   # if the consuming service vendors dependencies
```

### 2. Definition Service — the producer

Its BPMN compiler builds a `CompiledCollaboration` (one runnable pool and every process it calls), stamps `SchemaVersion: dsl.CurrentSchemaVersion`, runs `ExpandCalls` with its stage budget (`validator.MaxUserTasks`, 1000) to count stages and read tasks and departments, and stores the collaboration **unexpanded**. It references `pkg/dsl`/`pkg/enums` directly — no local copy, no alias (LLD §8.1).

### 3. Execution Service — the consumer

Fetches the compiled plan once per instance over the internal HTTP read, decodes it, checks `SchemaVersion`, runs `ExpandCalls`, then drives `runSteps` off one variant per step. It never dispatches a `CallPlanStep`.

### 4. Expanding calls

Always run `ExpandCalls(c, budget)` with a **positive** budget before interpreting a plan. The result is a copy; `c` is untouched. A task inside a call is keyed `<call NodeID>::<department>/<task NodeID>`, so two calls of one module give distinct tasks.

### 5. Node keys and assignees

Key tasks, default-assignee rows and `override_map` entries by `NodeKey(dept.ID, &stage)` over the **expanded** plan; decide which stages get an assignee with `stage.CreatesHumanTask()`. Never reimplement either — the two services' own copies had already drifted before they moved here.

### 6. Outside waits

`ExternalWaits(expanded)` lists what only an outside party's answer completes. Address a receive task by its node key and a message boundary by `BoundaryWaitKey(host, boundaryID)`. A wait fed by a send task of the same plan is not listed — the instance's own message buffer correlates it.

### 7. Decoding rules

| Input your decoder does not recognise | Policy |
|---|---|
| `ExecutionStep` variant | **hard error, fail instance start** |
| `StageDef.Type` value | tolerate — passthrough stage |
| Top-level struct field | tolerate (do not use `DisallowUnknownFields`) |
| `Extras`/`IOMapping` key with the `exec.` prefix | **hard error** |
| Any other `Extras`/`IOMapping` key | soft-ignore, pass through, log at debug |

Bound payload size and nesting depth in your own decoder; this library never decodes untrusted JSON.

### 8. Handling errors

Use `errors.Is` for `ErrPlanTooLarge` and `ErrNoStageBudget`; treat any other `ExpandCalls` error as a broken collaboration. See [Input validation](#input-validation) and LLD §5.7.

### 9. Testing against the goldens

Decode, expand and run `dsltest.LibraryCalls()`, `LibraryCallBoundaries()` and `FlowOrder()` in your own tests. A change in Definition's compiler output reaches you as a changed golden file in a new tag.

### 10. Moving to `v2.0.0`

Change imports to `…/workflow-models/v2/pkg/…`; adapt to the `v1.4.0-rc.2` removals and slice-holding boundary types (`CHANGELOG.md`); pass a positive budget to every `ExpandCalls` call; call `enums.AllowedBPMNElements()` as a function (LLD §8.3).

---

## Local development

### Prerequisites

- Go 1.26.9+
- `GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*` (`GONOSUMDB` too) — only needed to work in a Go workspace with a consuming service; this module has no private dependency
- No Docker, database, `.env` or running service — the library has no runtime

### Setup

```bash
git clone git@github.com:BCBP-SOLUTIONS-FZC-LLC/workflow-models.git
cd workflow-models
make setup   # go mod download (root + tools/) and install the pre-commit hook
make ci      # every CI gate, locally
```

### Common commands

| Command | Description |
|---|---|
| `make setup` | Download both modules (root + `tools/`) and install the `.githooks/pre-commit` hook (tidy-check, fmt-check, vet, lint) |
| `make install-hooks` | (Re)install the pre-commit hook only |
| `make tidy` / `make tidy-check` | `go mod tidy` for both modules / fail if either is not tidy (CI) |
| `make fmt` / `make fmt-check` / `make vet` | Go basics; `fmt-check` mirrors CI, does not modify files |
| `make lint` | golangci-lint from the `tools/` module — doc comments on every exported identifier enforced |
| `make arch-lint` | go-arch-lint against `.go-arch-lint.yml` (the same script CI runs) |
| `make ci-scripts-test` | Regression tests for `detect-changes.sh` (22 cases) |
| `make docs-check` | Every `docs/architecture/mermaid/*.mmd` embedded verbatim in `ARCHITECTURE.md` |
| `make api-compat` | apidiff of the exported API since the last stable tag (`API_NEW_VERSION=vX.Y.Z` makes it blocking, as at release) |
| `make mod-verify` | `go mod verify`, both modules |
| `make vuln-check` | govulncheck `v1.1.4` on `./pkg/...` |
| `make test` | All tests, verbose |
| `make test-ci` | All tests with `-race` + cross-package coverage into `coverage.out` (used in CI) |
| `make test-unit` | All tests, no race detector (fast) |
| `make race` | All tests with `-race`, no coverage |
| `make test-fuzz` | Fuzz `ExpandCalls`/`ExternalWaits` for `FUZZTIME` (default 60s) |
| `make coverage-gate` | Fail if `coverage.out` is below 97% (the CI gate) |
| `make build` | Compile-check every package — no binary ships |
| `make cover` / `make cover-func` | Coverage HTML report / per-function summary |
| `make design-sync-check` / `make design-sync-check-test` | Fail when a document kept here and in the design repository differs (`DESIGN_DIR=<checkout>`, or `GH_TOKEN` reads `Haroon-BCBP/design`); local only, because CI does not read the personal design repository |
| `make ci` | Every CI gate: design-sync-check-test, tidy-check, fmt-check, vet, lint, arch-lint, ci-scripts-test, docs-check, vuln-check, test-ci, coverage-gate, build |
| `make godoc` | Serve the package docs and examples via pkgsite at `http://localhost:8080` |
| `make help` | Every target with a one-line description |
| `make clean` | Remove coverage artefacts |

### Running a single test

```bash
go test ./pkg/dsl -run TestExpandCalls_RefusesBrokenCalls -v
go test ./pkg/dsl/dsltest -run TestLibraryCalls -v
go test ./pkg/dsl -run '^$' -fuzz FuzzExpandCalls -fuzztime 30s
```

### Using the API locally

```go
import (
    "encoding/json"
    "fmt"

    "github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl"
    "github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/enums"
)

c := &dsl.CompiledCollaboration{
    MainPlan:      "Bid-No-Bid Review",
    SchemaVersion: dsl.CurrentSchemaVersion,
    Plans: []*dsl.CompiledPlan{{
        Name: "Bid-No-Bid Review",
        Departments: []dsl.DepartmentDef{{
            ID:    "Tender Business", // a lane segment's ID — never contains '/'
            Label: "Tender Business",
            Stages: []dsl.StageDef{{
                Type:     string(enums.StageTypeReceiveTask),
                Activity: "ReceiveActivity",
                NodeID:   "RFQ_Received",
                Role:     "tender-business",
                Extras:   map[string]string{"message": "rfq"},
                BoundaryTimer: &dsl.BoundaryTimer{
                    Duration: "PT72H", Interrupting: true, Terminates: true, // ISO 8601
                },
            }},
        }},
        Execution: dsl.ExecutionPlan{Steps: []dsl.ExecutionStep{
            {Sequential: []string{"Tender Business"}},
        }},
    }},
}

b, _ := json.Marshal(c) // the wire shape Definition stores and Execution fetches
var decoded dsl.CompiledCollaboration
_ = json.Unmarshal(b, &decoded)

expanded, err := dsl.ExpandCalls(&decoded, 1000)
if err != nil {
    // reject the plan — see Input validation
}
for _, w := range dsl.ExternalWaits(expanded) {
    fmt.Println(w.Key, w.Message) // Tender Business/RFQ_Received rfq
}
```

Two checked examples (`ExampleExpandCalls`, `ExampleExternalWaits`) live in `pkg/dsl/example_test.go` and render in `make godoc`.

### Developer tools

There is no server, Swagger UI or event catalog — the API is Go. `make godoc` serves the doc comments and the checked examples:

```bash
make godoc   # http://localhost:8080 → github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2
```

---

## Testing the contract locally

How a change here reaches the two services before it is tagged.

### How the pipeline works

```text
Definition TestGolden ──publish fixture through the real compiler──► dsltest/testdata/*.json (this repo)
                                                                      │
                     dsltest_test.go pins node keys, departments, ◄───┤
                     defaults and boundary paths after ExpandCalls    │
                                                                      ▼
                                          Execution's tests decode, expand and run them
```

### Step 1 — Point a consuming service at your checkout

Use a Go workspace, never a committed `replace`:

```bash
cd ../workflow-definition-service
go work init . ../workflow-models
```

### Step 2 — Regenerate the goldens from Definition's real publish

```bash
go test ./test/unit/service -run TestGolden -update-golden   # with GOWORK naming the workflow-models checkout
```

The goldens are never edited by hand; a changed file under `pkg/dsl/dsltest/testdata/` is the reviewable diff of the compiler's output.

### Step 3 — Run this module's checks on the new goldens

```bash
cd ../workflow-models
make ci                      # dsltest_test.go re-pins what consumers rely on
make test-fuzz FUZZTIME=2m   # search further for inputs that break ExpandCalls
```

### Troubleshooting

| Symptom | Cause |
|---|---|
| `TestGolden` fails in Definition | The compiler's output changed — run it with `-update-golden`, review the diff, commit it here |
| `dsltest_test.go` fails after a regen | A fact consumers rely on changed (node key, department, default user, boundary path) — a breaking change to discuss, not a test to update blindly |
| `go: module … found, but does not contain package …/v2/…` | The consumer still imports the pre-`/v2` path — see [Moving to v2.0.0](#10-moving-to-v200) |
| apidiff warns in CI | The exported API changed incompatibly — fine for a major version, blocking otherwise |

---

## Testing

### Canonical tests (do not break)

- **`pkg/dsl/roundtrip_test.go`** — `TestCompiledCollaboration_RoundTrip`: a fixture holding every field survives JSON → struct → JSON unchanged. The drift tripwire for a field or tag.
- **`pkg/dsl/dsltest/dsltest_test.go`** — `TestLibraryCalls`, `TestLibraryCallBoundaries`, `TestFlowOrder`: after `ExpandCalls`, the exact node keys, each call's tasks in the caller lane's IAM department, call-site, path and task defaults, the module's own message name, and each boundary's terminating path.
- **`pkg/dsl/expand_test.go`** — `TestExpandCalls_RefusesBrokenCalls`, `…_RefusesABrokenCallWhereverItSits`, `…_RefusesABoundaryThatNeitherTargetsNorTerminates`, `…_RefusesAMissingBudget`, `…_IsDeterministicAndLeavesItsInputAlone`: every refusal, the budget and determinism.
- **`pkg/dsl/fuzz_test.go`** — `FuzzExpandCalls`: arbitrary input never panics `ExpandCalls` or `ExternalWaits`, no `CallPlanStep` survives a successful expansion, the input is never modified.
- **`pkg/enums/enums_test.go`** — `TestStageTypeWireValues`: the six wire values never change.

### Coverage

`make test-ci` writes cross-package coverage over `./pkg/...`; `.github/scripts/coverage-gate.sh` fails below `COVERAGE_THRESHOLD` (default **97%**, the same level as `platform-pgcommon`). The last run reported **98.4%** — the only uncovered statements are `clone`'s JSON error branches, which these types cannot reach. Never lower the threshold.

---

## Configuration

There are **no environment variables**: the library reads no configuration at run time. The Makefile's variables:

| Variable | Default | Purpose |
|---|---|---|
| `GO` | `go` | Go toolchain binary |
| `GOPRIVATE` / `GONOSUMDB` | `github.com/BCBP-SOLUTIONS-FZC-LLC/*` | Exported for Go workspaces with sibling private modules |
| `FUZZTIME` | `60s` | `make test-fuzz` duration |
| `API_NEW_VERSION` | — | `make api-compat`: empty = informational, `vX.Y.Z` = blocking unless a major bump |
| `GOVULNCHECK_VERSION` / `APIDIFF_VERSION` | `v1.1.4` / pinned pseudo-version | Tool pins |
| `COVERAGE_THRESHOLD` | `97` | Read by `coverage-gate.sh` |

CI reads one optional secret, `CI_REPO_READ_TOKEN` (checkout of a private repo; `github.token` is the fallback), passed explicitly to the validate workflows. No `GO_PRIVATE_TOKEN` is needed: the module has no private dependency.

---

## Security

| Topic | Guidance |
|---|---|
| **Passive library** | No I/O, network, secrets or external code; decoding untrusted JSON and bounding it is the consumer's job (`SECURITY.md`, Trust model) |
| **Bounded expansion** | `ExpandCalls` refuses a missing budget and stops at the budget, so a crafted or mistaken plan cannot exhaust a consumer's memory with nested calls |
| **No shared mutable state** | No exported variable can be changed by an importer: the allowlist and the goldens are returned as copies |
| **Supply chain** | No dependencies; every CI action pinned to a commit SHA (enforced); checkouts never persist credentials; one read-only secret, passed explicitly |
| **Signed releases** | `checksums.txt` (source archive + SBOM) is Cosign keyless-signed and verified before publishing; verify with VERSIONING.md *Verifying a release* |
| **Known gaps** | No ruleset protects the release tags and GitHub releases are mutable: a moved tag would reach a fresh `go get` undetected, since this private module is fetched with `GONOSUMDB`. Open in LLD §13 — fix: a `refs/tags/v*` ruleset blocking update and deletion, and immutable releases |
| **Reporting** | By email per `SECURITY.md` — never a public issue |

---

## Observability

None by design: the library emits no logs, metrics or traces and holds no logger. Consumers observe its effects — Definition reports `ErrPlanTooLarge` as `TASK_LIMIT_EXCEEDED`; Execution fails an instance at start on an undecodable or unexpandable plan — in their own telemetry.

---

## Releases

### What ships

A git tag `vX.Y.Z` at the `/v2` module path, served by the Go module proxy, and a GitHub Release carrying the source archive (without `tools/`), a CycloneDX SBOM, `checksums.txt` and its Sigstore bundle. No image, binary or chart.

### Cutting a release

See [VERSIONING.md](./VERSIONING.md). Summary:

| Version bump | When |
| --- | --- |
| **MAJOR** | Breaking/renamed exported identifier in `pkg/dsl` or `pkg/enums`; any JSON tag change; the module path then gains `/vN` |
| **MINOR** | New backward-compatible field, function or `StageType` |
| **PATCH** | Doc-only correction, internal test fixture update |

```bash
# Cut on the merged commit on main, never inside a pull request; never move or delete a
# published tag — no ruleset enforces this yet (LLD §13).
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

`release.yml` then verifies the tag (on `main`, major matches `/vN`) and the CHANGELOG section, re-runs every gate at the tag, blocks an incompatible non-major release (apidiff), scans with Trivy, builds the source archive, and publishes the signed GitHub Release.

---

## CI

Six workflow files:

- **`ci.yml`** — orchestrator, on pushes and pull requests to `main` and `master`. A `changes` job skips the expensive jobs for documentation-only changes and draft pull requests (there is no `skip-ci` label: a skipped required check counts as passing), then runs `validate-test.yml` and `validate-quality.yml` in parallel with API compatibility (apidiff, informational), a Trivy filesystem scan + SBOM (after `validate-test`), two no-op jobs required by the org ruleset (`Build image (cache)`, `Smoke tests` — no Dockerfile or runtime exists; nothing depends on them) and the PR summary.
- **`validate-test.yml`** (reusable) — `make test-ci` (`-race`, coverage) → coverage gate (**97%**) → coverage artifact → arch-lint → `make build`.
- **`validate-quality.yml`** (reusable) — module download and verify (root + `tools/`) → HTML-escaped-operator check → actions pinned to commit SHAs → format → tidy → vet → lint (doc comments enforced) → CI-script tests → architecture diagram sync → govulncheck.
- **`changelog-check.yml`** — fails a pull request touching `pkg/**`, `go.mod` or `go.sum` without a `CHANGELOG.md` update.
- **`docs.yml`** — architecture diagram sync on documentation-only changes, which `ci.yml` skips.
- **`release.yml`** — tag-triggered: verify → re-validate → blocking API compatibility → Trivy → source archive → Cosign-signed GitHub Release.

The six required checks on `main` (`Build image (cache)`, `Trivy CVE scan`, `Smoke tests`, `Validate / Quality / quality`, `Validate / Test / test`, `PR summary`) come from the org-wide ruleset (id 17391267); the two no-ops go once org admins exempt this repo. Details: LLD §10–§11. Merging also needs one approving review from a code owner (`@BCBP-SOLUTIONS-FZC-LLC/workflow`, two members), dismissed on new pushes.

---

## Cross-service dependencies

### 1. Synchronous outbound calls (this library → other services)

**None.** The library makes no network call of any kind.

### 2. Importers (other services → this library)

| Importer | Packages used | Version today | Purpose |
|---|---|---|---|
| **workflow-definition-service** | `pkg/dsl`, `pkg/enums`; `dsltest` in tests | `v2.1.0-rc.1` in PR #5 (`feat/service`, unmerged) | Compile BPMN into the DSL; `ExpandCalls`, `NodeKey`, `ExternalWaits` for node reads and stage counting; the BPMN allowlist; write the goldens |
| **Execution Service** | `pkg/dsl`, `pkg/enums`; `dsltest` in tests | `v2.1.0-rc.1` in PR #10 (`feat/service`, unmerged) | Decode, expand and run plans; key tasks and outside waits |

Both pull requests pass `domain.MaxPlanStages` (1000) to every `ExpandCalls`; neither service's `main` imports the module until they merge (LLD §8.3, §13).

### 3. Async event dependencies

**None.** No event lives in this module (`pkg/events` was retired at LLD rev 2.4); event payloads stay in each service's own domain package.

### 4. Infrastructure dependencies

| System | Role |
|---|---|
| **GitHub** (`BCBP-SOLUTIONS-FZC-LLC/workflow-models`) | Source, tags, Actions CI and release, GitHub Releases |
| **Go module proxy / checksum database** | Serves tagged versions to consumers (private: `GOPRIVATE`/`GONOSUMDB`) |
| **Sigstore** (Fulcio, Rekor) | Keyless signing of each release's `checksums.txt` |

---

## Out of scope

| Concern | Where it lives |
|---|---|
| Compiling BPMN, diagram validation, publishing, serving plans | Definition Service |
| Running a plan, tasks, SLA timers, message correlation | Execution Service |
| Running connector stages | `workflow-connectors` |
| Decoding untrusted JSON, size/depth limits, decode-policy enforcement | Each consuming service |
| Execution's 18 outbound events, the 5 IAM-owned inbound events and their enums | Execution's own domain package |
| The event envelope `Envelope[T]` | `platform-events` |
| Logging, metrics, tracing, database or event code | Nowhere in this library — it has none |

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, adding a type or field, testing requirements, and the PR checklist.

| Document | Description |
|---|---|
| [`.claude/CLAUDE.md`](.claude/CLAUDE.md) | Top-level guidance for Claude Code working in this repo |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Detailed architecture narrative with diagrams |
| [`docs/lld/workflow_models_lib.md`](docs/lld/workflow_models_lib.md) | Full LLD — §4 types, §5 API and error taxonomy, §6 decode policy, §10 CI, §11 release, §13 open-question register, Appendix A design decisions |
| [`docs/architecture/`](docs/architecture/README.md) | Standalone Mermaid diagrams |
| [`VERSIONING.md`](VERSIONING.md) | SemVer rules, wire-format guarantee, supported versions, release process |
| [`CHANGELOG.md`](CHANGELOG.md) | Per-version changes |
| [`SECURITY.md`](SECURITY.md) | Vulnerability reporting, trust model |

---

## License / ownership

BCBP Solutions FZC LLC — internal platform library, owned by the workflow team ([CODEOWNERS](./.github/CODEOWNERS)). Private; no `LICENSE` file. Not for external distribution.
