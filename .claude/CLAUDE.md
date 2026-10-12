# CLAUDE.md

This file provides guidance to Claude Code when working with code in this repository.

## What This Repo Is

`workflow-models` is a **private Go shared library** (module: `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2`, Go 1.26) — data types plus a few pure functions (`dsl.ExpandCalls`, `dsl.ExternalWaits`, `dsl.NodeKey`, `StageDef.CreatesHumanTask`, `enums.AllowedBPMNElements`); no runtime, never deployed as a server. It carries every type that crosses the boundary between `workflow-definition-service` (producer) and the Execution Service (consumer): the compiled-plan DSL and the shared enum/constant discriminators.

Scope rule: a type only one side reads or writes stays in that service's own domain package, not here. See `README.md` § Scope boundary for the exact list of what's deliberately excluded (Execution's 18 outbound events, its 5 IAM-owned inbound payloads, `platform-events`' `Envelope[T]`).

The root `go.mod` has no requirements: golangci-lint lives in a separate `tools/` module, because a `tool` line in the root `go.mod` would put its ~200 requirements into the module graph of every consuming service. Never add a tool or test-only dependency to the root module.

Consuming services set `GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*` and `go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@vX.Y.Z` (v2+ lives at the `/v2` module path) — never a local `replace` directive. Callers import `pkg/dsl`/`pkg/enums` directly, with no type alias indirection. Today `workflow-definition-service` is on `v1.2.0` (pre-`/v2` path) and the Execution Service does not import the module yet; both move to `/v2` from `v2.0.0`.

## Common Commands

```bash
make setup           # go mod download, root + tools/ (no .env / runtime config — this module has none)
make tidy            # go mod tidy, root + tools/
make fmt             # go fmt ./...
make fmt-check       # verify gofmt formatting, no changes applied (what CI runs)
make vet             # go vet ./...
make lint            # golangci-lint, run from the separate tools/ module (go tool -modfile=tools/go.mod)
make vuln-check      # govulncheck on library packages
make mod-verify      # go mod verify, root + tools/
make test            # verbose test run
make test-ci         # race detector + coverage.out (what CI runs)
make test-unit       # all tests, no race detector (fast)
make race            # all tests with -race, no coverage
make test-fuzz       # fuzz ExpandCalls/ExternalWaits (FUZZTIME=60s default)
make coverage-gate   # CI's 97% coverage threshold on coverage.out
make build           # compile-check only — no cmd/ binary exists in this module
make ci              # every CI gate (incl. vuln-check, coverage gate, docs-check) — run before pushing
make docs-check      # ARCHITECTURE.md embeds docs/architecture/mermaid/*.mmd verbatim
make cover / cover-func   # coverage profile — see "Testing model" below
make godoc            # serve docs locally via pkgsite (http://localhost:8080)
make clean
make help            # every target with a one-line description
```

The Makefile follows the platform service Makefiles' section layout (iam-org-membership: CONFIG, SETUP, GO BASICS, LINT, TESTS, BUILD, CI, COVERAGE, CLEAN); service-only sections (RUN, DOCKER, SCHEMA GOVERNANCE, swag) have no counterpart in a types library.

## Architecture

Two packages with one edge — `pkg/dsl` imports `pkg/enums` (`stage.go`, `external.go`) — plus `pkg/dsl/dsltest`, which only tests import. `.go-arch-lint.yml` permits exactly `dsl → enums` and `dsltest → dsl`:

```mermaid
graph LR
    enums(["pkg/enums<br/>(leaf)"])
    dsl(["pkg/dsl"])
    dsltest(["pkg/dsl/dsltest"])
    dsl --> enums
    dsltest --> dsl
```

`ARCHITECTURE.md` holds the full picture (package model, produce/consume, `ExpandCalls` and `ExternalWaits` flows, data model, failure domains, threat model), its diagrams sourced from `docs/architecture/mermaid/*.mmd` and kept identical by `make docs-check`.

- Every exported identifier has a doc comment (revive `exported` and `package-comments` are on in `.golangci.yml`); `make godoc` serves them.
- `pkg/dsl` — the compiled-plan DSL (`CompiledCollaboration` → `CompiledPlan` → `DepartmentDef` → `StageDef` → `ExecutionPlan`/`ExecutionStep`) and `ExpandCalls`. Definition's BPMN compiler produces every field; Execution's workflow function consumes every field — the full contract, not a curated subset.
- `pkg/dsl/dsltest` — golden compiled collaborations, written by Definition's `TestGolden` and run by Execution's tests (LLD §9.3).
- `pkg/enums` — `StageDef.Type` discriminator values (`StageTypePrep`/`Review`/`Approve`/`SendTask`/`ReceiveTask`/`Connector`) and `AllowedBPMNElements()`, the Tier-1 BPMN element allowlist (a function returning a copy, so no caller can change it for another).

Full field-by-field tables: `README.md` § Package reference. Rationale/history for every shape decision: `ARCHITECTURE.md` (this repo) and the workflow-models LLD (`docs/lld/`, with its published copy in the design repo) — that LLD is the authoritative source; don't let this file or the README drift from it.

## Key Design Decisions

Condensed from the LLD's Appendix A — load that doc for the full rationale on any of these:

- **A shared Go module, not a hand-maintained JSON Schema or proto message.** The Go structs are the source of truth; a new field/element becomes a compile-time error the instant a consumer bumps the dependency. Proto was rejected specifically for `ExecutionStep` — a 7-way, recursive, variant-heavy union that would just become a second hand-synced source of truth.
- **`ExecutionStep` is mutually exclusive optional fields, not a tagged union** — which variant applies is just which field is non-nil, already expressed in Go's type system.
- **`Extras`/`IOMapping` unknown-key decode policy is asymmetric by prefix, not uniform** — an unrecognized `exec.`-prefixed key is routing/gating semantics a consumer predates and must hard-fail; any other unrecognized key is a Zeebe custom property that must soft-ignore.
- **Unknown `ExecutionStep` variant is a hard error; unknown `StageDef.Type` tolerates** — a missing control-flow discriminator is workflow corruption with no safe default; a new stage type is an intentional, forward-compat product surface.
- **A `json:"..."` tag change is always a MAJOR version bump** — Definition and Execution communicate over the JSON wire shape, not the Go struct/field name.
- **`platform-events`' `Envelope[T]` is not re-exported** — both services already import `platform-events` directly for it; re-exporting buys neither service anything neither can already reach.
- **Definition's migration is direct-reference, not a type alias** (revised from the LLD's original alias-based plan) — `internal/core/domain/compiled_plan.go` was deleted outright and every caller repoints at `pkg/dsl`/`pkg/enums`, trading a wider one-time diff (247 occurrences / 27 files) for zero indirection through `domain`. See LLD §8 and Appendix A #8.

## Testing model

`pkg/dsl` has a `roundtrip_test.go`: marshal a fixture → JSON → unmarshal → `reflect.DeepEqual` against the original — the drift tripwire. The test uses the black-box package name (`dsl_test`) and stays co-located with source (`pkg/dsl/roundtrip_test.go`), not moved to a `test/` tree — idiomatic Go, not the sibling libs' layout. `pkg/dsl/expand_test.go` covers `ExpandCalls` and `pkg/dsl/stage_test.go` covers `NodeKey` and `CreatesHumanTask`, the only executable code; everything else in `pkg/dsl` and `pkg/enums` is a declaration. `pkg/dsl/fuzz_test.go` (`FuzzExpandCalls`: no panic, no `CallPlan` left after expansion, input untouched) and `pkg/dsl/example_test.go` (godoc examples, output checked) complete it. CI gates total statement coverage at 97%, as platform-pgcommon does (`.github/scripts/coverage-gate.sh` on the `coverage.out` that `make test-ci` writes) — never lower it; a new code path needs its tests, including errors raised inside nested branches and boundary paths.

## Versioning and releases

See `VERSIONING.md` for the full SemVer policy and release process; `CHANGELOG.md` for per-version history. Tag and push triggers `release.yml` automatically (CI runs on pushes and PRs to `main` and `develop`; draft PRs skip build/test until marked ready — there is deliberately no `skip-ci` label, since a skipped required check counts as passing; `make setup` installs the pre-commit hook); a tag with a `-` suffix (e.g. `v0.1.0-beta.1`) is a pre-release.

`ci.yml`/`release.yml` job names are shaped by an **org-wide branch-protection ruleset** requiring 7 named checks (`Build image (cache)`, `Lint Dockerfile`, `Trivy CVE scan`, `Smoke tests`, `Validate / Quality / quality`, `Validate / Test / test`, `PR summary`). This repo has no Dockerfile, no deployable image, and no runtime (pure types library), so `Build image (cache)`/`Lint Dockerfile`/`Smoke tests` are documented no-op placeholders in `ci.yml` (a local-replace "import as external consumer" smoke check was tried and dropped — it didn't test anything `Validate / Test` doesn't already cover); the other 4 are real. Request a Dockerfile-less-repo exemption from org admins when possible.

## See also

| Document | Description |
| --- | --- |
| `README.md` | Scope, quick start, full package-reference field tables |
| `ARCHITECTURE.md` | Package dependency graph, testing model, key invariants |
| `VERSIONING.md` | SemVer rules, supported versions, release process |
| `CHANGELOG.md` | Per-version changes |
| `CONTRIBUTING.md` | Development setup, PR checklist |
| `SECURITY.md` | Vulnerability reporting, trust model |
| The workflow-models LLD (`docs/lld/workflow_models_lib.md`, published in the design repo) | Full field-by-field design rationale — the authoritative source for everything above |
