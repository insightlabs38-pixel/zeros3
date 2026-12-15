# MA3926: exact metadata-page prefix scan

DF108/109 owner `a3312015460ea99e451a681aafd875b38edab760`, read-only.
Stock bytewise, existing safe wordwise helper, and an 8-byte adaptive
gate were interleaved over nine rotations in one process. Quantities
below are median elapsed ms, stock → wordwise; not whole-store latency.

| Keys | Row emission (24 passes) | Full keyed tree (one pass) |
|---|---:|---:|
| Repository root, 377 files | 0.60 → 0.53 | 0.229 → 0.230 |
| 4,096, short hierarchical | 5.93 → 5.34 | 2.52 → 2.39 |
| 4,096, 64-byte shared field | 8.45 → 6.81 | 2.88 → 2.78 |
| 4,096, 512-byte shared field | 31.47 → 14.94 | 5.95 → 4.63 |
| 4,096, 3,500-byte shared field | 200.15 → 92.95 | 27.67 → 23.33 |

Allocations effectively unchanged. The extra adaptive gate was
slower than the direct helper on the two wide controls. Every arm
produced equal row bytes, encoded pages, leaf ordering and keyed
root, before and after a sparse edit; normal and race also passed
metadata checkpoint and portable snapshot tests. These are bounded
fixtures, not evidence of production key-length prevalence. The
candidate for standalone qualification is the direct helper only.
