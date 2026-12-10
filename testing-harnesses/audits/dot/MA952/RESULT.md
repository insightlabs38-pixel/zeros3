# MA952: Git pack constructor read-window holdout

Four interleaved base/candidate pairs on two previously unused real release trees, two source routes each. The base includes the same inflater reuse as the window arm; only the optional manifest-backed large-window candidate differs. Both generated fixtures are pinned by the fixture transcript and all 32 constructions agree exactly on input SHA-256 and native representation ID per family. No default or whole-constructor combined-stack claim.

Ratios below are candidate/base (lower is better). CPU is native process user + system; route measurements share the machine and individual outliers are retained.

| Family | Route | Median CPU | Median wall | Median allocated bytes | Median allocations | All CPU ratios |
|---|---|---:|---:|---:|---:|---|
| git | explicit-file | 1.471 | 1.402 | 1.000 | 1.000 | 1.008, 1.499, 1.668, 1.443 |
| git | manifest | 0.499 | 0.511 | 0.958 | 0.976 | 0.453, 0.505, 0.566, 0.493 |
| libarchive | explicit-file | 0.851 | 0.856 | 0.999 | 1.000 | 0.286, 0.967, 1.006, 0.736 |
| libarchive | manifest | 0.606 | 0.611 | 0.942 | 0.989 | 1.144, 0.820, 0.391, 0.393 |

The Git explicit-file control had unchanged backing calls, bytes and allocations but slower measured CPU in every pair. Since it ran after the manifest case in the same process, the timing cannot separate a carryover effect from a route-local regression. A fresh-process follow-up is required before any deployment recommendation. Keep the manifest-only window optional: different release trees have different locality; this test validates exactness rather than extending the claim to all packs. See MA948 for the independently qualified patch.
