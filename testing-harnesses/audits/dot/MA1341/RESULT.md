# MA1341: dense fully live ZMF4 packs retain the sampler memory gain

Real DF71/72 store writes, actual sealed raw packs, and native
reachability/usage. This compares only dense packs whose records
are all primary and live, so the duplicate/dead-record fallback
is not part of the measured fast path. The source and mixed
fixtures hold 8,192 and 6,144 raw records respectively.

| Lane | Old → streaming allocated B | Old → streaming median time | Payload sampled |
|---|---:|---:|---:|
| 4,096 tiny source objects | 914,640 → 193,888 | 1.09 → 0.98 ms | 13,567 B |
| 3,072 mixed 4 KiB objects | 901,144 → 311,464 | 1.98 → 1.94 ms | 61,525 B |

Budget and estimate vectors agreed in all 14 pairs. Allocations
improved in every pair; wall favored streaming in 7/7 tiny-source
and 4/7 mixed pairs. These are selector-only warm-filesystem
measurements. The repeat-check path can read the index a second
time, so this does not establish physical I/O parity or a
general maintenance speedup.
