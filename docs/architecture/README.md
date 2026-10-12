# Architecture diagrams

Standalone Mermaid source files. `ARCHITECTURE.md` embeds every one of these `.mmd` files verbatim as a fenced code block, each under a `> Source:` link back to the file here — so a diagram only needs editing in one place, then copying into its block. `make docs-check` (`.github/scripts/docs-mermaid-sync.sh`, run by `Validate / Quality` and by `docs.yml`) fails when a file and its block differ, a file is not embedded, or a block has no source.

| File | Diagram | Related section |
|------|---------|------------|
| [`package-model.mmd`](mermaid/package-model.mmd) | The two consuming services, `pkg/dsl`'s wire types and pure functions, `pkg/enums`, the `dsltest` goldens and the separate `tools/` module | ARCHITECTURE.md § Package model, LLD §2–§3 |
| [`package-dependencies.mmd`](mermaid/package-dependencies.mmd) | Go import graph (mirrors `.go-arch-lint.yml`: `dsl → enums`, `dsltest → dsl`; tests excluded) | ARCHITECTURE.md § Package dependency graph, LLD §3.2 |
| [`produce-consume-flow.mmd`](mermaid/produce-consume-flow.mmd) | Definition compiles, expands and stores the unexpanded collaboration; Execution fetches, decodes, checks `SchemaVersion`, expands and runs it | ARCHITECTURE.md § Produce/consume flow, LLD §4, §8 |
| [`expand-calls-flow.mmd`](mermaid/expand-calls-flow.mmd) | `ExpandCalls`: input checks, boundary checks, clone, the step walk, call resolution, scoping, binding, assignees, the stage budget | ARCHITECTURE.md § Call expansion flow, LLD §5.2 |
| [`external-waits-flow.mmd`](mermaid/external-waits-flow.mmd) | `ExternalWaits`: receive tasks and message boundaries no send task feeds, in return order | ARCHITECTURE.md § Outside waits flow, LLD §5.3 |
| [`data-model.mmd`](mermaid/data-model.mmd) | The wire types root to leaf, every edge a JSON field, the recursive step lists | ARCHITECTURE.md § Data model, LLD §4 |
| [`ci-pipeline.mmd`](mermaid/ci-pipeline.mmd) | `ci.yml` job graph and the six required checks (two of them no-ops for the org ruleset) | ARCHITECTURE.md § Distribution, LLD §10 |
| [`release-pipeline.mmd`](mermaid/release-pipeline.mmd) | `release.yml` job graph, verify to signed GitHub Release | ARCHITECTURE.md § Distribution, LLD §11 |
| [`documentation-assets.mmd`](mermaid/documentation-assets.mmd) | Documentation sources and what renders them | ARCHITECTURE.md § Documentation assets |

To render locally, open any `.mmd` file in a Mermaid-aware IDE (VS Code + Mermaid Preview, IntelliJ + Mermaid plugin) or paste into [mermaid.live](https://mermaid.live).
