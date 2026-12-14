# MA2857 — Native pack binding reproduces the static prefix result

Validated the LR807 direction on 4,096 real immutable V2 pack files.
Compared stock, MA2854 map+ordinal, guarded ordered search and guarded
12-bit directory fencing plus ordinal accounts. The experiment charges
tier/position checks and fence construction. All binding ordinals,
paths, dropped counts, and uncovered ordering matched, including
duplicates, missing files, stale paths and noncanonical input.

| Native run coverage | Warm identity CPU / allocation | Fresh identity CPU / allocation |
|---|---:|---:|
| 4,096 | 0.705× / 0.689× | 0.910× / 0.794× |
| 2,048 | 0.694× / 0.713× | 0.760× / 0.798× |
| 128 | 0.659× / 0.824× | 0.871× / 0.835× |

Fence won 39/42 paired CPU comparisons; ordinal+map alone still allocated
4.5–4.8% more on sparse coverage. Ordered search did not win fresh dense.
The stronger design is a scoped fence, not a persistent or perfect hash.
[MA2860](../ma2860/PLAN.md) checks complete file-backed store reopen and
exact signed ranges before independent clean qualification.
