# MA565: reject shared coverage slabs for the highly selective default planner

Both families' actual native coverage still matches the stock oracle exactly. The same underlying bitsets measured after the usual minimum coverage gate are larger with a shared slab. Logical requested backing sizes over the admitted real target panels (not GC/RSS):

| Genuine family | Weight mode | Independent survivor B | Whole slab retained B | Peak excess per target |
|---|---:|---:|---:|---:|
| curl members | unweighted | 13,008 | 39,120 | 1,664 |
| curl members | weighted sensitivity | 4,616 | 31,256 | 1,664 |
| Lua members | unweighted | 2,192 | 19,144 | 1,536 |
| Lua members | weighted sensitivity | 2,112 | 18,968 | 1,536 |

The [MA558](../MA558/PINNED.md) improvement in allocation count is real but it is the wrong proxy for a default while a live subset can keep unused bitsets resident. Both target families cross the relative retention stop even though the absolute per-target excess here is below 4KiB. Current test does not establish large-store peak, but there is no reason to retain that structural risk without an ablation. Whole compressed archive controls did not admit the candidate (unchanged). Keep sparse traversal as independently promising; try MA566's lazy individual backing, then exact compare. [Raw census](census.log).
