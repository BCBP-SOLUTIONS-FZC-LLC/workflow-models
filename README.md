# workflow-models

Shared compiled-plan types for the workflow engine: everything that crosses the boundary between Definition Service and Execution Service, defined once.

**Repository:** `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models`  
**Module:** Go 1.26.9+ · private module · a pure types library: no runtime, no I/O, no logging, metrics, tracing, database or event code · not deployed on its own

---

## Mental model

| Package | What it owns | What it does NOT own |
|---------|-------------|----------------------|
| `pkg/dsl` | The compiled-plan DSL: `CompiledCollaboration` down to `StageDef` and `ExecutionStep`, `ExpandCalls`, `NodeKey`, `ExternalWaits`, `IOVar` source rules | Compiling BPMN (Definition) and running a plan (Execution) |
| `pkg/dsl/dsltest` | Golden compiled plans both services test against | Regenerating them: only Definition's golden test writes them |
| `pkg/enums` | `StageDef.Type` discriminator values and the BPMN element allowlist | Any enum only one side reads or writes |

**Source of truth for one platform-wide contract:** the JSON wire shape of a compiled plan. Definition's compiler produces every field; Execution's workflow function consumes every field.

---

## Why this library exists

Without a shared module each service hand-mirrors the plan types, and a new field lands on one side only. Here a new field or element is a compile error in a consumer the moment it bumps the dependency, and a golden round-trip test fails CI if the Go types drift from the wire shape.

A type only one side reads or writes stays in that service's own domain package, not here.

---

## Contents

- [Mental model](#mental-model)
- [Why this library exists](#why-this-library-exists)
- [Architecture](#architecture)
  - [Package dependency graph](#package-dependency-graph)
  - [Scope boundary](#scope-boundary)
- [Consuming this module](#consuming-this-module)
- [Quick start — pkg/dsl](#quick-start--pkgdsl)
- [Package reference — pkg/dsl](#package-reference--pkgdsl)
- [Package reference — pkg/enums](#package-reference--pkgenums)
- [Key invariants](#key-invariants)
- [Local development](#local-development)
- [Testing](#testing)
- [CI](#ci)
- [Versioning and releases](#versioning-and-releases)
- [Out of scope](#out-of-scope)
- [See also](#see-also)

---

## Architecture

### Package dependency graph

Neither package imports the other:

```mermaid
graph LR
    dsl(["pkg/dsl"])
    enums(["pkg/enums"])
```

### Scope boundary

- Definition Service imports `pkg/dsl` and `pkg/enums` directly; it keeps no copy of these types and no type alias (design doc §8.1).
- Execution's 18 outbound events (`workflow.instance.*`, `workflow.task.*` — e.g. `workflow.instance.paused`, `workflow.task.reassigned`, `workflow.task.sla-breached`) belong to Execution's own domain package; consumers are Audit, Notification, Tender, LLM, and the Dashboard Stream Gateway, not Definition.
- The 5 IAM-owned inbound events Execution decodes — `DelegationStarted`, `DelegationEnded`, `TenantStateChanged`, `UserDeleted`, `UserAvailabilityChanged` — and their enum values (`initiator`, tenant `status`, delegation `scope`/`ended_reason`, force-route `direction`) live in Execution's own domain package.
- `platform-events`' `Envelope[T]` is not re-exported here — both services import `platform-events` directly for it.

## Consuming this module

This is a **private module**:

```bash
go env -w GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*
```

```bash
go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@vX.Y.Z   # v2+ lives at the /v2 module path
go mod tidy
go mod vendor   # if the consuming service vendors dependencies
```

Never add a local `replace` directive pointing at a filesystem path — always consume a tagged version.

## Quick start — pkg/dsl

```go
import "github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl"

plan := &dsl.CompiledCollaboration{
    MainPlan: "Bid-No-Bid Review",
    Plans: []*dsl.CompiledPlan{
        {
            Name: "Bid-No-Bid Review",
            Departments: []dsl.DepartmentDef{
                {
                    ID:    "Bid-No-Bid Review/Tender Business",
                    Label: "Tender Business",
                    Stages: []dsl.StageDef{
                        {
                            Type:     "receive_task", // enums.StageTypeReceiveTask
                            Activity: "RFQ received",
                            Role:     "tender-business",
                            BoundaryTimer: &dsl.BoundaryTimer{
                                Duration:     "72h",
                                Interrupting: true,
                            },
                        },
                    },
                },
            },
            Execution: dsl.ExecutionPlan{
                Steps: []dsl.ExecutionStep{
                    {Sequential: []string{"Bid-No-Bid Review/Tender Business"}},
                },
            },
        },
    },
}

b, err := json.Marshal(plan)
// ...
var decoded dsl.CompiledCollaboration
err = json.Unmarshal(b, &decoded)
```

`StageDef.Type` is a plain `string` field, not `enums.StageType` — populate it with an `enums.StageType*` constant's value (`enums.StageTypeReceiveTask`) or the equivalent raw string.

## Package reference — pkg/dsl

```text
CompiledCollaboration                 (root artifact)
 ├─ Plans   []*CompiledPlan
 │            ├─ Departments []DepartmentDef
 │            │                ├─ Stages []StageDef
 │            │                │            ├─ BoundaryTimer  *BoundaryTimer
 │            │                │            └─ BoundaryMessage *MessagePath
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

`ExecutionStep` is a struct of mutually exclusive optional fields, not a tagged union — which variant applies is just which field is non-nil.

| Type | Fields |
| --- | --- |
| `CompiledCollaboration` | `MainPlan string`, `Plans []*CompiledPlan`, `SchemaVersion int` |
| `CompiledPlan` | `Name`, `TaskQueue string,omitempty`, `Departments []DepartmentDef`, `Execution ExecutionPlan`, `VisualElements []VisualElementDef,omitempty` |
| `VisualElementDef` | `Kind`, `ID`, `Name,omitempty` |
| `DepartmentDef` | `ID`, `Label`, `IAMDepartmentID string,omitempty`, `Props map[string]string,omitempty`, `Stages []StageDef` |
| `StageDef` | `Type string` (holds `enums.StageType*` values), `Activity`, `NodeID,omitempty`, `Name,omitempty`, `Role`, `DefaultAssignees []string,omitempty`, `DueDate,omitempty`, `FollowUpDate,omitempty`, `BoundaryTimer *BoundaryTimer,omitempty`, `BoundaryMessage *MessagePath,omitempty`, `EngineNote,omitempty`, `Extras map[string]string,omitempty`, `IsZeebeUserTask bool,omitempty`, `ConnectorType string,omitempty`, `IOMapping *IOMapping,omitempty` |
| `BoundaryTimer` | `Duration`, `Interrupting bool`, `TargetDept,omitempty`, `Terminates bool,omitempty`, `BoundaryID,omitempty`, `Steps []ExecutionStep,omitempty` |
| `ExecutionPlan` | `Steps []ExecutionStep` |
| `ExecutionStep` | `Sequential []string,omitempty`, `Parallel []ParallelBranch,omitempty`, `Exclusive []ExclusiveBranch,omitempty`, `SubWorkflow *SubWorkflowStep,omitempty`, `CallPlan *CallPlanStep,omitempty`, `IOMapping *IOMapping,omitempty`, `Extras map[string]string,omitempty`, `MessagePaths []MessagePath,omitempty` |
| `MessagePath` | `MessageName`, `Interrupting bool`, `TargetDept,omitempty`, `Terminates bool,omitempty`, `BoundaryID,omitempty`, `Steps []ExecutionStep,omitempty` |
| `IOMapping` | `Inputs []IOVar,omitempty`, `Outputs []IOVar,omitempty` |
| `IOVar` | `Source`, `Target` |
| `ParallelBranch` | `DeptID`, `Steps []ExecutionStep` (recursive) |
| `ExclusiveBranch` | `Target,omitempty`, `TargetStage,omitempty`, `TargetNodeID,omitempty`, `TargetName,omitempty`, `ConditionExpression` (no omitempty), `Terminates bool,omitempty`, `Steps []ExecutionStep,omitempty`, `RevertToDept/RevertToStage/RevertToNodeID/RevertToName,omitempty` |
| `SubWorkflowStep` | `NodeID,omitempty`, `Name`, `Plan ExecutionPlan` (recursive), `ErrorPaths []ErrorPath,omitempty`, `TimerPaths []TimerPath,omitempty`, `MessagePaths []MessagePath,omitempty` |
| `ErrorPath` | `ErrorCode,omitempty`, `ShortCircuit bool` (no omitempty), `TargetDept,omitempty`, `Terminates bool,omitempty`, `BoundaryID,omitempty`, `Steps []ExecutionStep,omitempty` |
| `TimerPath` | `Duration`, `Interrupting bool`, `TargetDept,omitempty`, `Terminates bool,omitempty`, `BoundaryID,omitempty`, `Steps []ExecutionStep,omitempty` |
| `CallPlanStep` | `NodeID`, `Name,omitempty`, `Plan`, `Departments map[string]string,omitempty`, `Assignees map[string]string,omitempty`, `ErrorPaths`/`TimerPaths`/`MessagePaths,omitempty` |

`ExecutionStep.BoundarySteps()` lists the paths of a step's boundaries. `ExternalWaits(c)` lists the receive tasks and message boundaries of the main plan that no send task in the plan feeds, each as an `ExternalWait{Key, Message, Boundary}`; `BoundaryWaitKey(host, boundaryID)` builds the key of a boundary wait. `IOVar.InputValue(vars)` and `IOVar.OutputKey()` carry the one rule for an `IOMapping` source: `=name` reads a variable, any other text is a literal.

`ExpandCalls(c, maxStages)` returns a copy of a collaboration with every `CallPlan` step replaced by the `SubWorkflowStep` Execution runs, and the called plan's departments cloned into the caller as `<NodeID>::<department>`, bound to the caller's IAM departments. Both services run it, so they agree on node keys. A call's `Assignees` key names a task of the called plan, or a path of calls to one further down (`Review_Check::Check_Task`), the outermost call's entry winning. Every boundary sets exactly one of `TargetDept` and `Terminates`, and `ExpandCalls` refuses one that does not. `maxStages` must be positive (`ErrNoStageBudget` otherwise — there is no "no limit", since nested calls grow exponentially); `ErrPlanTooLarge` reports a plan over `maxStages` stages after expansion, each call counting as one. See the design doc §5.2.

## Package reference — pkg/enums

| Constant | Value |
| --- | --- |
| `StageTypePrep` | `"prep"` |
| `StageTypeReview` | `"review"` |
| `StageTypeApprove` | `"approve"` |
| `StageTypeSendTask` | `"send_task"` |
| `StageTypeReceiveTask` | `"receive_task"` |
| `StageTypeConnector` | `"connector"` |

`AllowedBPMNElements()` returns the Tier-1 BPMN element allowlist Definition's compiler enforces, as a new slice per call, so no caller can change the list another one reads.

An unrecognized `StageDef.Type` value is a valid forward-compat passthrough, not membership in a closed set — the compiler emits `UNKNOWN_STAGE_TYPE` as a warning, not an error, and compiles a passthrough `StageDef`.

## Key invariants

| Invariant | Why it matters |
| --- | --- |
| `Extras`/`IOMapping` unknown-key decode policy is asymmetric by prefix | An unrecognized `exec.`-prefixed key is routing/gating semantics a consumer predates and must hard-fail; any other unrecognized key is a Zeebe custom property that must soft-ignore. |
| Unknown `ExecutionStep` variant is a hard error; unknown `StageDef.Type` tolerates | A missing control-flow discriminator is workflow corruption with no safe default. A new stage type beyond `prep`/`review`/`approve` is an intentional, forward-compat product surface. |
| A `json:"..."` tag change is a MAJOR version bump | Definition and Execution communicate over the JSON wire shape, not the Go struct/field name. |

## Local development

```bash
export GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*
make setup      # downloads modules (root and tools/) and installs the pre-commit hook (tidy, fmt-check, vet, lint)
make ci         # every CI gate: tidy, fmt-check, vet, lint, arch-lint, CI script tests, vuln-check, test-ci (race + coverage), coverage gate, build
make test       # tests only
make vuln-check # govulncheck on pkg/...
make cover-func # coverage by function
```

Tests live next to the code (`dsl_test` and `enums_test` packages), not in a `test/` tree. There is no `.env`, no Docker and no database.

## Testing

`pkg/dsl` has a `roundtrip_test.go`: marshal a fixture → JSON → unmarshal → `reflect.DeepEqual` against the original — the drift tripwire. `expand_test.go` covers `ExpandCalls` and `stage_test.go` covers `NodeKey` and `StageDef.CreatesHumanTask`, the package's executable code; everything else in `pkg/dsl` and `pkg/enums` is a declaration. CI gates total statement coverage at 97% (`.github/scripts/coverage-gate.sh`). `fuzz_test.go`'s `FuzzExpandCalls` pins that arbitrary input never panics `ExpandCalls` or `ExternalWaits` (`go test` replays its seeds; `go test -fuzz FuzzExpandCalls ./pkg/dsl` searches further), and `example_test.go` holds the godoc examples, their output checked as tests.

`pkg/dsl/dsltest` holds golden compiled plans, written only by Definition's golden test from its real publish and run by Execution's tests, so both services test one contract (design doc §9.3). `LibraryCalls()` is a workflow calling one library module from two lanes, with call-site assignees, a nested module whose task the workflow's calls name by path, and a module that keeps its own message. `LibraryCallBoundaries()` adds an interrupting timer and message boundary on calls, each leading to an end event and so terminating. `FlowOrder()` runs its tasks in flow order across two lanes, with a return to a lane, a call on an exclusive branch and a parallel fork whose branches share a lane.

## CI

Workflows in `.github/workflows/`: `ci.yml` runs on pushes and pull requests to `main` and `develop`, starting with a `changes` job that skips documentation-only changes and draft pull requests (there is no `skip-ci` label: a skipped required check counts as passing), then quality (format, tidy, vet, lint via the separate `tools/` module, CI script tests, vulnerabilities, SHA-pinned actions), test (race detector, 97% coverage gate, arch-lint, build), a Trivy filesystem scan and an informational API-compatibility check (apidiff). `changelog-check.yml` requires a CHANGELOG entry on a PR that touches `pkg/` or the module files. `release.yml` verifies the tag and the CHANGELOG section, re-runs the gates, blocks a non-major release with an incompatible API change, builds a source archive and publishes a Cosign-signed GitHub Release. `Build image (cache)`, `Lint Dockerfile` and `Smoke tests` are no-op jobs that satisfy the org branch-protection ruleset, since a types library has no image.

## Versioning and releases

See [VERSIONING.md](./VERSIONING.md) for the full release process. Summary:

| Version bump | When |
| --- | --- |
| **MAJOR** | Breaking/renamed exported field in `pkg/dsl` or `pkg/enums`; a wire-format (JSON tag) change; the module path then gains `/vN` |
| **MINOR** | New backward-compatible field or `StageType` |
| **PATCH** | Doc-only correction, internal test fixture update |

```bash
# Cut on the merged commit on main, never inside a pull request; a published tag is never moved.
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

## Out of scope

- Execution's 18 outbound events and their enums, and the 5 IAM-owned inbound events it decodes: Execution's own domain package.
- Compiling BPMN, validating a diagram, or serving plans: Definition Service.
- Running a plan: Execution Service.
- Any logging, metrics, tracing, database or event code: this module has none.

Ownership: the workflow team (see [CODEOWNERS](./.github/CODEOWNERS)). The repo is private and carries no `LICENSE` file.

## See also

| Document | Description |
| --- | --- |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | Package dependency graph, testing model, key invariants |
| [VERSIONING.md](./VERSIONING.md) | SemVer rules, supported versions, release process |
| [CHANGELOG.md](./CHANGELOG.md) | Per-version changes |
| [CONTRIBUTING.md](./CONTRIBUTING.md) | Development setup, PR checklist |
| [SECURITY.md](./SECURITY.md) | Vulnerability reporting, trust model |
