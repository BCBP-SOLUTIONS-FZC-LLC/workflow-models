# Versioning and releases

This repository is a **Go module** consumed by `workflow-definition-service`
and the Execution Service. Versions are published with **Git tags**
and described in [CHANGELOG.md](./CHANGELOG.md).

## Semantic versioning (SemVer)

We use [SemVer 2.0.0](https://semver.org/): `MAJOR.MINOR.PATCH` (e.g. `v1.0.0`).

| Bump | When you change | Examples |
|------|-----------------|----------|
| **MAJOR** | Breaking change in the public API (`pkg/dsl`, `pkg/enums`) | Removed/renamed exported field, incompatible struct-shape change, removed a `StageType` constant |
| **MINOR** | New backward-compatible capability | New optional field (`omitempty`), new `StageType` constant, new struct |
| **PATCH** | Backward-compatible fix | Doc-only correction, internal test fixture update |

### What counts as public API

| In scope (SemVer applies) | Out of scope |
|---------------------------|---------------|
| `pkg/dsl/*` — every exported type and field | Test-only helpers/fixtures (`roundtrip_test.go`, the `dsl_test` package) |
| `pkg/enums/*` — every exported constant | |

Unlike the sibling libraries (`platform-events`, `platform-pgcommon`,
`platform-gincommon`), this module has **no `internal/` package** — every
exported symbol under `pkg/` is public API (see [ARCHITECTURE.md](./ARCHITECTURE.md)).

A MAJOR bump from `v1` moves the module path: `v2` is
`github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2`, and every consumer changes its imports.
The release workflow fails a non-major release whose exported API changed
incompatibly since the previous stable tag (`make api-compat`).

### Guarantees

- **Within a major version:** no breaking changes in `pkg/*`.
- **MINOR:** safe to `go get` without code changes.
- **PATCH:** drop-in replacement.

### Wire format guarantee

Every `pkg/dsl` struct is JSON-tagged and covered by a
golden round-trip test (`roundtrip_test.go` in each package). A field whose
`json:"..."` tag changes name, or that stops round-tripping through
`json.Marshal`/`json.Unmarshal`, is a **MAJOR** bump even if the Go field
name is unchanged — Definition and Execution communicate through the JSON
wire shape, not the Go struct name.

## Supported releases

| Version | Status | Go module | Supported until |
|---------|--------|-----------|-----------------|
| `v2.0.0` | Current | `1.26.9+` | Latest major |
| `v1.2.0` | Superseded; path `.../workflow-models` | `1.26.4+` | Superseded by `v2.0.0` |
| `v1.4.0-rc.x` | Release candidates at the `v1` path | `1.26.4+` | Superseded by `v2.0.0` |
| `v1.1.0`, `v1.0.0` | Stable, superseded | `1.26.4+` | Superseded |

Update this table with each stable tag.

## Consume a release

This is a **private module**.

```bash
go env -w GOPRIVATE=github.com/BCBP-SOLUTIONS-FZC-LLC/*
```

```bash
go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@vX.Y.Z
go mod tidy
go mod vendor   # if the consuming service vendors dependencies
```

Never add a local `replace` directive pointing at a filesystem path — always
consume a tagged version.

## Maintainer release process

1. **Merge** all changes for the release to `main` through a pull request.
2. **Update `CHANGELOG.md`:** move `[Unreleased]` entries into a new
   `## [X.Y.Z] - YYYY-MM-DD` section, in the pull request. A breaking change
   needs a major version and the `/vN` module path.
3. **Run `make ci` locally**, and `make api-compat API_NEW_VERSION=vX.Y.Z`.
4. **Tag the merged commit on `main`**, never inside a pull request, and never
   move a published tag:
   ```bash
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```
5. **The release workflow** verifies the tag (on `main`, major version matches
   the module path, CHANGELOG section present), re-runs the gates and the
   blocking API-compatibility check, builds a source archive, and publishes a
   Cosign-signed GitHub Release with the CHANGELOG section as release notes.
6. **Notify consumers** (workflow-definition-service / execution-service
   teams) with upgrade notes if MINOR or MAJOR.

### Verifying a release

The release signs `checksums.txt` (covering the source archive and the SBOM)
with Cosign keyless signing. The bundle is written by Cosign v3, which Cosign
2.x cannot read; verify with Cosign v3 against the signer identity
`release.yml@refs/tags/vX.Y.Z`.

### Pre-release tags (optional)

| Tag pattern | Meaning |
|-------------|---------|
| `v2.1.0-rc.N` | Release candidate; consumers pin these until the stable tag is cut |
| `v2.1.0-beta.N` | Early integration testing |

A pre-release may use its base version's CHANGELOG section (`[2.1.0]` for
`v2.1.0-rc.1`); the release workflow checks that the section exists.

## Compatibility matrix (library ↔ Go)

| workflow-models | Go (`go.mod`) |
|-----------------|---------------|
| `v2.x` | `1.26.9+` |

## Related files

| File | Purpose |
|------|---------|
| [CHANGELOG.md](./CHANGELOG.md) | User-facing history per version |
| [README.md](./README.md) | Scope summary and quick links |
| [CONTRIBUTING.md](./CONTRIBUTING.md) | Development guide and PR checklist |
| [.github/workflows/release.yml](./.github/workflows/release.yml) | Automated release pipeline |
| [go.mod](./go.mod) | Module path and minimum Go version |
