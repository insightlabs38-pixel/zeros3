# MA484: fixed-work physical CPU does not justify selecting the thin parser

Both process orders passed all 2,016 measured byte-checked physical-store 4 KiB reads in 24-operation groups, with no collection inside measured groups.

| Columns | Baseline → thin allocations/op | Baseline → thin allocated B/op | Median process CPU |
|---|---:|---:|---:|
| 16 | 306 → 306 | 311,965 → 311,965 | 56.9 → 64.3 µs |
| 128 | 675 → 547 | 394,029 → 391,981 | 99.9 → 93.3 µs |
| 1,024 | 3,335 → 2,311 | 1,049,557 → 1,033,173 | 372.2 → 386.7 µs |

Over a thousand fewer allocation calls at 1,024 without a cache is real. The small byte-volume win (1.6% physical) does not clear the process-CPU result (+3.9% at 1,024) or the noisy narrow control. **Do not select.** Preserve the patch for later combination if a different layout puts these nodes on the critical path. Prioritize [segment byte size](../MA485/RESULT.md), which is a larger measured cost. Reproduce with the [MA483 fixed physical harness](../MA483/PLAN.md) on both MA484 sources.
