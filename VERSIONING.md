# Versioning and releases

This repository is a **private Go library** — `github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2` — that `workflow-definition-service` and the Execution Service `go get` by tag. It is never deployed: there is no image, binary or Helm chart. A version is a **git tag** served through the Go module proxy, plus a signed GitHub Release; each one is described in [CHANGELOG.md](./CHANGELOG.md).

This document follows the same SemVer / tag-scheme / maintainer-process layout as the platform services' `VERSIONING.md` (`iam-org-membership`) and the sibling libraries' (`platform-pgcommon`), scoped to a library: the "runtime contract" here is a Go API plus the JSON wire shape the two services exchange.

## Semantic versioning (SemVer)

We use [SemVer 2.0.0](https://semver.org/): `MAJOR.MINOR.PATCH` (e.g. `v2.0.0`).

| Bump | When you change | Examples |
|------|-----------------|----------|
| **MAJOR** | Breaking change in the public contract (§ below) | Removing or renaming an exported type, field, function or constant; changing any `json:"..."` tag (name or `omitempty`); changing a function's signature; changing the node-key format, the call-scope separator or what `ExpandCalls` refuses or produces for a valid input; removing a `StageType` value or a BPMN allowlist element; a breaking `SchemaVersion` bump. The module path gains `/vN` |
| **MINOR** | New backward-compatible capability | A new optional field (`omitempty`), a new exported function or type, a new `StageType` value, a new BPMN allowlist element, a new golden in `dsltest` |
| **PATCH** | Backward-compatible fix | A bug fix that leaves every valid input's output unchanged (e.g. `ExternalWaits(nil)` returning nil instead of panicking), a doc-comment or documentation correction, a test or CI change |

### What counts as the public contract

The library has no `internal/` package: every exported identifier under `pkg/` is public API. Beyond Go names, consumers depend on the wire shape and on behaviour both services must agree on.

| In scope (SemVer applies) | Out of scope (may change without MAJOR) |
|---------------------------|------------------------------------------|
| Every exported type, field, function, method and constant in `pkg/dsl` and `pkg/enums` (the 17 wire types, `ExternalWait`, `ExpandCalls`, `ExternalWaits`, `BoundaryWaitKey`, `NodeKey`, `CreatesHumanTask`, `BoundarySteps`, `InputValue`, `OutputKey`, `AllowedBPMNElements`) | Unexported identifiers and the internal structure of `expand.go`/`external.go` |
| Every `json:"..."` tag — name and `omitempty` — the wire contract between Definition and Execution | Field order in the JSON output |
| `CurrentSchemaVersion` and the meaning of `CompiledCollaboration.SchemaVersion` | — |
| The error sentinels `ErrPlanTooLarge`, `ErrNoStageBudget` (matched with `errors.Is`) and which inputs `ExpandCalls` refuses (LLD §5.7) | The exact wording of an error message |
| The node-key format `<department>/<task>`, `CallScopeSeparator` (`::`), the scoped ID `<call NodeID>::<department>` and `BoundaryWaitKey`'s `<host>#<boundaryID>` | — |
| `ExpandCalls`'s output for a valid input (scoping, bindings, assignee precedence, budget counting) and `ExternalWaits`'s result and order | Performance, as long as the budget bounds still hold |
| The six `StageType` wire values and the BPMN allowlist's members | The allowlist's order |
| `pkg/dsl/dsltest`'s exported accessors and file constants | The goldens' content — written by Definition's publish; a change is visible as a changed file and is a MINOR or PATCH change unless consumers' pinned facts change (then MAJOR) |
| — | Tests, examples, `tools/`, the Makefile, `.github/`, documentation |

A MAJOR bump moves the module path (`…/workflow-models/v3`), and every consumer changes its imports. The release workflow fails a non-major release whose exported API changed incompatibly since the previous stable tag (`make api-compat`, apidiff); behaviour and JSON-tag changes are not visible to apidiff and are gated by review and the round-trip and golden tests.

### Guarantees

- **Within a major version:** no breaking change to the public contract above.
- **MINOR:** safe to `go get` without code changes; a consumer that predates a new optional field tolerates it at runtime (decode policy, LLD §6).
- **PATCH:** drop-in replacement.
- **Tags are immutable by policy:** a published tag is never moved or deleted; a bad release is superseded by the next one. No ruleset enforces this yet — protecting `refs/tags/v*` and enabling immutable releases are open in LLD §13.

### Wire format guarantee

Every `pkg/dsl` wire type is JSON-tagged and covered by a golden round-trip test (`pkg/dsl/roundtrip_test.go`). A field whose `json:"..."` tag changes name or `omitempty`, or that stops round-tripping through `json.Marshal`/`json.Unmarshal`, is a **MAJOR** bump even if the Go field name is unchanged — Definition and Execution communicate through the JSON wire shape, not the Go struct name. A new `ExecutionStep` variant is additive in shape but **not** safe for a consumer that predates it (an unknown variant is a hard error, LLD §6), so it ships in a MINOR only once every consumer handles it — `CallPlanStep` is safe because consumers run `ExpandCalls` first.

## Supported releases

| Version | Status | Module path | Go | Supported until |
|---------|--------|-------------|----|-----------------|
| `v2.1.0` | Released (CHANGELOG `[2.1.0]`) — the shared branch-condition parser and role levels in the goldens | `…/workflow-models/v2` | `1.26.9+` | Latest |
| `v2.1.0-rc.1` to `rc.3` | Release candidates of `v2.1.0` — pinned by both consumer PRs (`rc.3`) | `…/workflow-models/v2` | `1.26.9+` | Superseded by `v2.1.0` |
| `v2.0.2` | Released (CHANGELOG `[2.0.2]`) — documentation only | `…/workflow-models/v2` | `1.26.9+` | Superseded by `v2.1.0` |
| `v2.0.1` | Released (CHANGELOG `[2.0.1]`) — pinned by both consumer PRs | `…/workflow-models/v2` | `1.26.9+` | Superseded by `v2.0.2` (same code) |
| `v2.0.0` | Released (CHANGELOG `[2.0.0]`) | `…/workflow-models/v2` | `1.26.9+` | Latest major |
| `v2.0.0-rc.1` | Release candidate | `…/workflow-models/v2` | `1.26.9+` | Superseded by `v2.0.0` |
| `v1.2.0` | Superseded — no service pins it | `…/workflow-models` | `1.26.4+` | Superseded by `v2.0.0` |
| `v1.4.0-rc.x` | Release candidates at the `v1` path | `…/workflow-models` | `1.26.4+` | Superseded by `v2.0.0` |
| `v1.1.0`, `v1.0.0` | Stable, superseded | `…/workflow-models` | `1.26.4+` | Superseded |

Before a consumer takes `v2.0.0` or later, resolve these cross-repo items (LLD §8.3, §13):

- **Every `ExpandCalls` call passes a positive stage budget**; from `v2.0.0` a zero budget returns `ErrNoStageBudget`. Definition and the Execution Service both do (`domain.MaxPlanStages`, 1000).
- **Adoption is in review**: Definition (PR #5) and the Execution Service (PR #10) pin `v2.1.1-rc.1` (`v2.1.0` plus the shorter allowed-elements list, PR #11) at the `/v2` path on unmerged `feat/service` branches; neither service's `main` imports the module yet.

Update this table with each stable tag. When a new major line ships, the previous major receives security fixes only for six months (`SECURITY.md`).

## Consume a release

This is a **private module**:

```bash
go env -w GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*
go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@vX.Y.Z
go mod tidy
go mod vendor   # if the consuming service vendors dependencies
```

Never add a local `replace` directive pointing at a filesystem path — always consume a tagged version; use a Go workspace (`go work`) for local cross-repo development.

### Verify a release

Each GitHub Release carries the source archive, a CycloneDX SBOM, `checksums.txt` over both, and `checksums.txt.sigstore.json` — a Cosign keyless signature written by Cosign v3 (Cosign 2.x cannot read it):

```bash
gh release download vX.Y.Z --repo BCBP-SOLUTIONS-FZC-LLC/workflow-models
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/\.github/workflows/release\.yml@refs/(tags/v.+|heads/main)$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
sha256sum -c checksums.txt
```

The module itself is additionally protected by `go.sum`: the module proxy's checksum is recorded the first time a consumer fetches a version.

### Tag scheme

| Tag | Produced by | Meaning |
|-----|-------------|---------|
| `vX.Y.Z` | `release.yml` on a pushed tag | A stable release; `X` ≥ 2 lives at the `/vX` module path |
| `vX.Y.Z-rc.N` / `vX.Y.Z-beta.N` | `release.yml` on a pushed tag | A pre-release (below); a GitHub pre-release |
| a branch commit (`main`) | — | Not a version; consumers never pin a pseudo-version of this module |

`release.yml` refuses a tag that is not on `origin/main`, does not point at the checked-out commit, or whose major does not match the module path's `/vN` (`verify-release-tag.sh`).

## Maintainer release process

1. **Merge** every change for the release to `main` through a reviewed pull request; CI's six required checks must be green.

2. **Update `CHANGELOG.md`** in that pull request: move `[Unreleased]` entries into a new `## [X.Y.Z] - YYYY-MM-DD` section. `release.yml`'s `verify` job runs `.github/scripts/verify-changelog-entry.sh`, which fails the release if the section is missing — cut it *before* tagging. A breaking change needs a major version and the `/vN` module path in `go.mod`.

3. **Run the gates locally** on the merged commit:
   ```bash
   make ci                                  # every CI gate
   make api-compat API_NEW_VERSION=vX.Y.Z   # the release's blocking API check
   ```

4. **Create and push an annotated tag** on the merged commit on `main` — never inside a pull request, and never move a published tag. This is what triggers `release.yml`:
   ```bash
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```

5. **The release workflow** (`.github/workflows/release.yml`, LLD §11.2) runs:
   - `verify` — the tag is at HEAD, on `origin/main`, its major matches the module path; a `workflow_dispatch` came from `main` or the tag; `CHANGELOG.md` has the section.
   - `validate-test` / `validate-quality` — the same reusable gates `ci.yml` uses, re-run at the tagged commit, including the **97%** coverage gate.
   - `api-compat` — **blocking**: an incompatible exported-API change since the highest stable tag below this one fails unless the tag bumps the major version.
   - `trivy` — filesystem CVE scan (CRITICAL/HIGH/UNKNOWN fixed vulnerabilities fail the release; `tools/` skipped) and the CycloneDX SBOM.
   - `validate-dependencies` — OWASP Dependency-Check on `go.mod`, failing at CVSS 7.
   - `build-source-archive` — the tag's tree without `tools/`, the tree the module proxy serves, and its `.sha256`.
   - `publish` — the GitHub Release: notes from the CHANGELOG section, `checksums.txt` over the archive and SBOM, Cosign keyless `sign-blob` verified before anything is published.

6. **Notify consumers** — `workflow-definition-service` and the Execution Service teams — with upgrade notes for a MINOR or MAJOR release; for a MAJOR, link the CHANGELOG's upgrade steps.

7. **Update** the *Supported releases* table above and `SECURITY.md`'s supported-versions table for a stable tag.

### Pre-release tags (optional)

| Tag pattern | Meaning |
|-------------|---------|
| `v2.1.0-rc.N` | Release candidate; consumers pin these until the stable tag is cut |
| `v2.1.0-beta.N` | Early integration testing |

Both match `release.yml`'s `v[0-9]*.[0-9]*.[0-9]*-*` trigger and produce a signed GitHub pre-release. A pre-release may use its base version's CHANGELOG section (`[2.1.0]` for `v2.1.0-rc.1`); the release workflow checks that the section exists.

## Compatibility matrix

| workflow-models | Go (`go.mod`) | `SchemaVersion` | Dependencies | Consumers today |
|---|---|---|---|---|
| `v2.0.0` and later | `1.26.9+` | `1` | none (golangci-lint in the separate `tools/` module) | Definition and Execution |
| `v2.0.0-rc.1` | `1.26.9` | `1` | golangci-lint as a `tool` requirement in the root `go.mod` (its ~200 modules enter a consumer's module graph) | — |
| `v1.2.0` / `v1.4.0-rc.x` | `1.26.4+` | `1` | golangci-lint as a `tool` requirement in the root `go.mod` | none |

No library is re-exported: `platform-events`' `Envelope[T]` is imported by each service directly.

## Related files

| File | Purpose |
|------|---------|
| [CHANGELOG.md](./CHANGELOG.md) | User-facing history per version, with upgrade steps |
| [README.md](./README.md) | Mental model, API overview, integration steps, local development |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | Package model, produce/consume flow, invariants, threat model |
| [SECURITY.md](./SECURITY.md) | Supported versions for security fixes, vulnerability reporting, trust model |
| [CONTRIBUTING.md](./CONTRIBUTING.md) | Development guide and PR checklist |
| [docs/lld/workflow_models_lib.md](./docs/lld/workflow_models_lib.md) | The contract in full — §4 types, §5 API and errors, §6 decode policy, §7 versioning, §11 release, §13 open items |
| [.github/workflows/release.yml](./.github/workflows/release.yml) | Tag-triggered release pipeline (verify → validate → api-compat → trivy → source archive → publish) |
| [go.mod](./go.mod) | Module path (`/v2`) and minimum Go version |
