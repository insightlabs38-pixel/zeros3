# MA2843: excessive digest-map reuse hurts after a wide pack

Go 1.27.0's map clear returns early for a completely empty map, but
visits the retained table after the next nonempty use. The stock
repeat checker can therefore pay again for storage grown by an
earlier wide pack. This is an exact proof path, not a new index or
probabilistic shortcut.

| Reused detector workload | Trim CPU | Inline CPU |
|---|---:|---:|
| Fresh 96-row | 1.008× | 0.898× |
| 210,434 rows only | 1.051× | 0.979× |
| Wide then 4,096 rows | 0.712× | 1.020× |
| Wide then 96 rows | 0.564× | 0.560× |

All three arms agreed on ordinary duplicate entry reports, unique
records, input body identity and total repeat-slot hits. Trim
reallocated on the width transition; inline avoided that allocation
but did not cover mid-sized checks. The trim arm's consistent 5.1%
wide-only regression blocks promotion. [MA2844](../ma2844/PLAN.md)
compares a demand-hint variant using the actual pack reader.
[Paired summary](raw/summary.json).
