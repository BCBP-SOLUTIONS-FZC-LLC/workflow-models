
Shipped first as `v2.1.0-rc.1` (2026-10-14); `v2.1.0-rc.2` is the same code plus the design-sync check below, and `v2.1.0-rc.3` (2026-10-21) the same plus the role levels in the goldens. The release folds the three: the Definition and Execution pull requests pin `v2.1.0-rc.3`, whose code is this release's. Additive: no type or wire change; consumers on `v2.0.x` upgrade to read the shared condition parser.

### Added

- A check that the documents this repository keeps in the design repository still match their copies there: `make design-sync-check` (`DESIGN_DIR` reads a local checkout, otherwise `GH_TOKEN` reads `Haroon-BCBP/design`) compares the pairs listed in `scripts/design-sync.manifest`, and `make design-sync-check-test` tests the script. CI does not run it: the design repository is a personal repository that CI does not read, so the check runs locally only.
- `dsl.ParseCondition`, `dsl.Condition` (with `Matches`) and `dsl.ErrInvalidCondition`: the one branch-condition form, `[= ] field (=|==|!=) literal` with a string, number or boolean literal. Definition's validator refuses any other `ConditionExpression`, and the Execution Service's gateway evaluates with the same code, so a published condition always evaluates. A field absent from the result is unequal to every literal. Additive.

### Changed

- `dsltest`'s flow-order golden carries the condition `= decision = "review"`, the form the designer guide documents.
- The three golden plans give every human task a department role level, `preparator`, `reviewer` or `approver`, where they carried `engineering`, `ops` and `checker`; the services accept no other role (LLD rev 2.33). Only `role` values change.


---
**Go module:** `go get github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2@v2.1.0`
**Verify:** `checksums.txt` covers the source archive and the SBOM and is Cosign keyless-signed (bundle: `checksums.txt.sigstore.json`); see VERSIONING.md *Verifying a release*.
