# Review dimension sets

This table is the single source for the dimension-set-to-dimensions mapping. The `DIMENSION_SETS` block in the plugin's `workflows/review.js` mirrors this table; edit both together in the same change. An installed plugin ships the workflow and the reference files.

A dimension set is the only review scope a plan or the user names for an agent review. It bundles dimensions and never sets the execution path. Each agent review uses one dimension set; do not compose dimensions separately.

| Dimension set | Dimensions | Use when |
| --- | --- | --- |
| `core` | `correctness`, `boundaries`, `proof` | production code, bug fixes, API, schema or config changes |
| `docs` | `docs`, `conciseness` | docs, comments or README only |
| `structure` | `structure`, `correctness` | refactor, rename or move |
| `tests` | `correctness`, `proof` | test-only work steps |
| `full` | `correctness`, `boundaries`, `proof`, `structure`, `docs`, `conciseness` | cross-cutting, large, security-sensitive, or wanting every dimension |

For a hand-edited review step without a dimension set, pick the set whose "Use when" row matches the diff shape. The execution path is chosen separately; see the Execution paths section of `SKILL.md`.
