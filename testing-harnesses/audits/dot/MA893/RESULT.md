# MA893: exact incremental Snappy rejection is conditional, not a global default
Pristine DF64 (no scratch changes). Direct equality/rejection cases compared valid reference outputs across the Go and C++ predictors, and 144 exact native constructions kept original recipe and group digests, exact ranges and full bytes. A failed 512-byte checkpoint rejected an already different candidate; every successful one still matched full bytes and original priority.

| Native SST | Go-only CPU | C++-only CPU | Both CPU | Both CPU wins |
|---|---:|---:|---:|---:|
| generated wide | 1.032 | .996 | 1.119 | 2/9 |
| source curl | .919 | .993 | .894 | 7/9 |
| source jq | 1.007 | 1.016 | .899 | 6/9 |
| source nginx | .975 | .891 | .868 | 8/9 |

Allocator bytes and call counts were essentially unchanged; this only avoids failed comparison work. Many generated-wide blocks match the first Go reference, so unnecessary checks can add work in exactly the lane we want to protect. No global patch. [MA895](../MA895/PLAN.md) separately tests a per-table window gate driven by actual reference hits and additional native shape controls. No priority reordering, stored format change, or combined scratch gain claimed.
