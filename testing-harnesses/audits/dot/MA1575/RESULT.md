# MA1575: 32 KiB compromise on the signed release holdouts

Same actual cold-repack/offload and lane order as MA1572, now 32
versus 64 KiB native frames. 1,200 exact signed responses. Allocated
cold pack size 4,956,160 -> 5,017,600 bytes (+1.24%), with 104 native
records in both variants. Ratios below are 32 KiB / 64 KiB.

| Lane | Remote bytes 64 -> 32 KiB | Paired response CPU ratios |
|---|---:|---|
| No cache, sparse | 980,842 -> 708,260 | .592 / .821 / .750 |
| No cache, wide | 1,444,113 -> 1,321,554 | .779 / .900 / .918 |
| No cache, whole | 4,752,481 -> 4,812,131 | .760 / 3.108 / .881 |
| Cache, sparse | 1,081,344 -> 1,015,808 | .720 / .770 / 1.054 |
| Cache, wide | 1,753,088 -> 1,638,400 | .738 / .983 / .889 |
| Cache, whole | 4,751,360 -> 4,800,512 | 1.047 / .991 / 1.246 |

Without cache, sparse transfer fell 27.8% at unchanged GETs. With cache,
sparse transfer fell 6.1% but GETs rose 45 -> 48. Whole cached transfer
rose 1.0%, and GETs rose from 5–7 to 7–11. The large no-cache whole CPU
outlier occurred in the reverse-order pair, confirming that a large
whole-read outlier is not unique to cached 16 KiB. Do not use it to
attribute a cause. Evidence supports keeping 64 KiB default and
evaluating 32 KiB for explicit sparse, cache-miss-heavy deployments.
