# CLAUDE.md

This file provides guidance to Claude Code when working with code in this repository.

## What This Repo Is

`workflow-models` is a **private Go shared library** (module `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2`, Go 1.26.9) — JSON-tagged data types plus a few pure functions; no runtime, never deployed, no image. It carries every type that crosses the boundary between `workflow-definition-service` (producer: its BPMN compiler writes every field) and the Execution Service (consumer: its workflow function reads every field): the compiled-plan DSL (`pkg/dsl`), the shared discriminators (`pkg/enums`), and golden plans for tests (`pkg/dsl/dsltest`).

The executable surface: `dsl.ExpandCalls`, `dsl.ExternalWaits`, `dsl.BoundaryWaitKey`, `dsl.ParseCondition`/`Condition.Matches`, `dsl.NodeKey`, `StageDef.CreatesHumanTask`, `ExecutionStep.BoundarySteps`, `IOVar.InputValue`/`OutputKey`, `enums.AllowedBPMNElements()`, and `dsltest`'s three golden accessors. Sentinels: `dsl.ErrPlanTooLarge`, `dsl.ErrNoStageBudget`.

Scope rule: a type only one side reads or writes stays in that service's own domain package, not here. Deliberately excluded (README § Mental model / § Out of scope): Execution's 18 outbound events, its 5 IAM-owned inbound payloads, `platform-events`' `Envelope[T]`. IAM's planned `platform-models` was dropped unbuilt, so nothing else shares this scope.

The root `go.mod` has **no requirements** and `go.sum` is empty: golangci-lint lives in a separate `tools/` module, because a `tool` line in the root `go.mod` would put its ~200 requirements into every consumer's module graph. Never add a tool or test-only dependency to the root module.

Consumers set `GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*` and `go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@vX.Y.Z` — never a local `replace` (use `go work` for cross-repo development). Callers import `pkg/dsl`/`pkg/enums` directly, no type alias.

## Current Status

- **Release:** `v2.1.0-rc.1` is the latest functional tag and the one both services pin: the release candidate that adds the shared branch-condition parser (CHANGELOG `[2.1.0]`; `rc.2` is the same code plus the design-sync check and is not pinned; both tags are on `feat/condition-grammar`, the stable tag is cut on `main` after merge); `v2.0.2` is the latest stable release (CHANGELOG `[2.0.2]`, documentation only — same code as `v2.0.1`), tagged on `main`. All work branches from `main`; there is no `develop`.
- **Consumers:** `workflow-definition-service` and the Execution Service pin `v2.1.0-rc.1` and pass a 1000-stage budget on every `ExpandCalls` in open, unmerged `feat/service` pull requests (Definition #5, Execution #10); neither service's `main` imports the module yet. A zero budget is refused (`ErrNoStageBudget`). Verify with `gh api repos/BCBP-SOLUTIONS-FZC-LLC/<repo>/contents/go.mod` before claiming a service is on a version.
- **Open items** (LLD §13, CHANGELOG `[2.0.0]` Known gaps): the two consumer adoptions are in review (Definition #5, Execution #10 — both on `v2.1.0-rc.1`); open — no ruleset protects the release tags (`refs/tags/v*`) and the GitHub releases are mutable, and `main`'s code-owner approval rests on a two-member team (you cannot approve your own PR); two no-op required checks await an org exemption; Dependabot is off by team decision.

## Common Commands

```bash
make setup           # go mod download (root + tools/) and install the pre-commit hook — no .env, no runtime config
make ci              # every CI gate: design-sync-check-test tidy-check fmt-check vet lint arch-lint ci-scripts-test docs-check vuln-check test-ci coverage-gate build
make help            # every target with a one-line description

make tidy / tidy-check     # go mod tidy for root + tools/ / fail if either is not tidy
make fmt / fmt-check       # gofmt -l -w . / verify formatting (CI)
make vet                   # go vet ./...
make lint                  # golangci-lint from tools/ (go tool -modfile=tools/go.mod) — doc comments enforced
make arch-lint             # go-arch-lint v1.19.0 against .go-arch-lint.yml
make ci-scripts-test       # detect-changes.sh regression tests (22 cases)
make design-sync-check     # documents kept in the design repository equal their copies (DESIGN_DIR=<checkout>, or GH_TOKEN reads Haroon-BCBP/design; local only, CI does not read the personal design repository); design-sync-check-test is its own test
make docs-check            # ARCHITECTURE.md embeds every docs/architecture/mermaid/*.mmd verbatim
make api-compat            # apidiff vs the last stable tag; API_NEW_VERSION=vX.Y.Z makes it blocking (release)
make mod-verify            # go mod verify, root + tools/
make vuln-check            # govulncheck v1.1.4 on ./pkg/...
make test / test-unit      # all tests, verbose / without -race
make test-ci / race        # -race + coverage.out (CI) / -race without coverage
make test-fuzz             # fuzz ExpandCalls/ExternalWaits (FUZZTIME=60s)
make coverage-gate         # fail below 97% on coverage.out
make build                 # compile-check — no binary ships
make cover / cover-func    # coverage HTML / per function
make godoc                 # pkgsite at http://localhost:8080 (doc comments + checked examples)
make install-hooks / clean
```

The Makefile follows the platform service Makefiles' section layout (`iam-org-membership`: CONFIG, SETUP, GO BASICS, LINT, TESTS, BUILD, CI, COVERAGE, CLEAN); the service-only sections (RUN, DOCKER, SCHEMA GOVERNANCE, swag) have no counterpart here.

## Architecture

Two packages with one edge — `pkg/dsl` imports `pkg/enums` (`stage.go`, `external.go`) — plus `pkg/dsl/dsltest`, which only tests import. `.go-arch-lint.yml` permits exactly `dsl → enums` and `dsltest → dsl` (test files excluded):

```mermaid
graph LR
    enums(["pkg/enums<br/>(leaf)"])
    dsl(["pkg/dsl"])
    dsltest(["pkg/dsl/dsltest"])
    dsl --> enums
    dsltest --> dsl
```

- `pkg/dsl` — wire types `CompiledCollaboration` → `CompiledPlan` → `DepartmentDef` → `StageDef` → `ExecutionPlan`/`ExecutionStep` (+ variants, boundaries, mappings) in `collaboration.go`/`plan.go`/`stage.go`/`execution_step.go`; `ExpandCalls` in `expand.go`; `ExternalWaits`/`BoundaryWaitKey` in `external.go`; `IOVar` rules in `iomapping.go`; package comment in `doc.go`.
- `pkg/dsl/dsltest` — golden compiled collaborations (`LibraryCalls`, `LibraryCallBoundaries`, `FlowOrder`), written only by Definition's `TestGolden` (`go test ./test/unit/service -run TestGolden -update-golden` in Definition, with `go work` naming this checkout) and run by Execution's tests (LLD §9.3). Never edit them by hand.
- `pkg/enums` — the six `StageType` values and `AllowedBPMNElements()` (a function returning a copy, so no importer can change the list for another).
- Every exported identifier has a doc comment; revive `exported` and `package-comments` are on in `.golangci.yml`.

Definition stores collaborations **unexpanded** (calls stay `CallPlanStep`s); both services run `ExpandCalls` with a positive budget, then key tasks by `NodeKey` and outside waits by `ExternalWaits`. `maxStages <= 0` returns `ErrNoStageBudget` — there is no "no limit".

## Documentation Layout

| Document | Holds |
| --- | --- |
| `docs/lld/workflow_models_lib.md` | **The authoritative source** (rev 2.32), iam-LLD format: §4 types, §5 API and error taxonomy, §6 decode policy, §7 versioning, §8 consumer integration, §9 testing, §10 CI, §11 release, §13 open items, Appendix A decisions, Appendix B old→new section map. In-repo copy of the design repo's; keep them content-identical |
| `ARCHITECTURE.md` | iam-architecture format: package model, flows, data model, failure domains, invariants, threat model. Its nine diagrams are sourced from `docs/architecture/mermaid/*.mmd` (index: `docs/architecture/README.md`) — edit the `.mmd`, copy it into its block; `make docs-check` fails on any difference. Never use Mermaid keywords (`call`, `end`, `click`, `style`, `class`, `default`) as node IDs |
| `README.md` | iam-README format: mental model, API overview (every function and wire type), input validation, integrating, local development, CI, cross-service dependencies |
| `VERSIONING.md` / `CHANGELOG.md` / `SECURITY.md` / `CONTRIBUTING.md` | Contract and release process / per-version history with Known gaps / reporting and sensitive areas / PR checklist |

Don't let `README.md`, `ARCHITECTURE.md` or this file drift from the LLD; when a fact changes, update the LLD (with a revision row) and these together.

## Key Design Decisions

Condensed from the LLD's Appendix A — load it for the full rationale:

- **A shared Go module, not a hand-maintained JSON Schema or proto.** The structs are the source of truth; a new field/element is a compile error the instant a consumer bumps the dependency. Proto was rejected for `ExecutionStep`, a 7-way recursive union.
- **`ExecutionStep` is mutually exclusive optional fields, not a tagged union** — the variant is whichever field is non-nil.
- **Decode policy (enforced by consumers):** unknown `ExecutionStep` variant → hard error; unknown `StageDef.Type` → tolerate; unknown `exec.`-prefixed `Extras`/`IOMapping` key → hard error; any other unknown key → soft-ignore.
- **A `json:"..."` tag change is always a MAJOR version** — the services communicate over the JSON wire shape.
- **`Envelope[T]` is not re-exported; Definition migrated by direct reference, not a type alias** (LLD §8.1, Appendix A #7–#8).
- **`tools/` module** (#12), **no unbounded expansion** (#13), **allowlist as a copying function** (#14), **no `skip-ci` label** (#15), **97% coverage gate** (#16), **only ruleset-required no-op CI jobs** (#17), **diagrams kept in sync by `make docs-check`** (#18).

## Testing Model

Tests sit next to the code in black-box packages (`dsl_test`, `enums_test`), not a `test/` tree. Executable code is `expand.go`, `external.go`, `stage.go` (`NodeKey`, `CreatesHumanTask`), `iomapping.go`, `execution_step.go` (`BoundarySteps`) and `enums.AllowedBPMNElements`; everything else is declarations.

- `roundtrip_test.go` — `TestCompiledCollaboration_RoundTrip`, the wire-drift tripwire.
- `expand_test.go` — every `ExpandCalls` refusal (including errors raised inside branches, sub-workflows, boundary paths and called modules), scoping, bindings, assignees, the budget, determinism.
- `external_test.go`, `stage_test.go`, `iomapping_test.go`, `pkg/enums/enums_test.go`, `pkg/dsl/dsltest/dsltest_test.go` (golden facts after expansion).
- `fuzz_test.go` — `FuzzExpandCalls`: no panic, no `CallPlanStep` left, input untouched.
- `example_test.go` — `ExampleExpandCalls`, `ExampleExternalWaits`, output checked.

CI gates coverage at **97%** (`.github/scripts/coverage-gate.sh`; last run 98.4% — only `clone`'s unreachable JSON error branches are uncovered). Never lower it: a new code path brings its tests.

## CI and Releases

Workflows: `ci.yml` (orchestrator; push and PR to `main`/`master`), `validate-test.yml` and `validate-quality.yml` (reusable gates), `changelog-check.yml` (PRs touching `pkg/**`/`go.mod`/`go.sum` need a CHANGELOG entry), `docs.yml` (diagram sync on documentation-only changes), `release.yml` (tag-triggered). Every third-party action is pinned to a commit SHA — the quality gate fails an unpinned one. `ci.yml`'s `changes` job skips build/test for documentation-only changes and draft PRs; there is deliberately no `skip-ci` label (a skipped required check counts as passing).

The **org-wide ruleset** on `main` (`BCBP-SOLUTIONS-FZC-LLC`, id 17391267 — `gh api repos/BCBP-SOLUTIONS-FZC-LLC/workflow-models/rules/branches/main`) requires 6 checks: `Build image (cache)`, `Trivy CVE scan`, `Smoke tests`, `Validate / Quality / quality`, `Validate / Test / test`, `PR summary`. There is no Dockerfile, image or runtime, so `Build image (cache)` and `Smoke tests` are no-op jobs depending only on `changes` — **do not delete them** while the ruleset requires them: a required check that never reports blocks every PR. `Lint Dockerfile` is not required and was removed; `release.yml` has no placeholders (tags are not branch-protected). Ask org admins for a Dockerfile-less-repo exemption, then drop the two.

The same ruleset requires a PR with **one approving review from a code owner** (`@BCBP-SOLUTIONS-FZC-LLC/workflow`: Haroon-BCBP, vijay-bcbp), dismisses stale approvals on push, and requires linear history. It covers only `main` — tags and releases are unprotected (LLD §13).

Releasing: see `VERSIONING.md`. Fold `[Unreleased]` into `## [X.Y.Z] - YYYY-MM-DD` in the PR, merge to `main`, run `make ci` and `make api-compat API_NEW_VERSION=vX.Y.Z`, then `git tag -a vX.Y.Z` on the merged `main` commit and push it; never move or delete a tag — nothing enforces this yet, so it is on you. `release.yml` verifies the tag (on `main`, major matches `/vN`) and the CHANGELOG section, re-runs the gates, blocks an incompatible non-major release, scans with Trivy, and publishes a Cosign-signed GitHub Release. A `-` suffix (`v2.1.0-rc.1`) is a pre-release.
