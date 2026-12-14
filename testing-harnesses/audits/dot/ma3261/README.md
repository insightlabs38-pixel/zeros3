# MA3261: Pass-pool residency is not all retained frame memory

On the exact DF97/98 owner, inspect each successfully proved
context before it closes. The 12 migrated live bodies reach
depth four. Deduplicate backing program slices inside a context
and distinguish their charged bytes from programs still held
by the pass pool. This is a snapshot at proof completion, not
the true temporal peak or retained process heap.

| Proof budget | Largest sampled local frame charge | Largest charge absent from pool | Peak sampled pool use |
| --- | ---: | ---: | ---: |
| 256 KiB | 148,069 B | 86,678 B | 130,685 B |
| 3 MiB | 148,069 B | 0 B | 1,572,281 B |
| 64 MiB | 148,069 B | 0 B | 2,067,666 B |

Normal and race reported the same values with worker settings
1 and 4 (72 successful complete body proofs in each lane).
At the smallest budget the context holding 86,678 B outside
the pool had a 2,883,796 B gate quote. That oversized body is
admitted alone by design. The sampled frames do not establish
a gate overrun or a global memory-budget defect. The useful
finding is that the pool counter alone omits live borrowers.

No production edit or RSS claim. Next [MA3264](../ma3264/PLAN.md)
checks concurrent raw-piece misses separately, without reducing
fresh proof coverage.
