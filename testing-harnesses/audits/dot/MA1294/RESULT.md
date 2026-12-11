# MA1294: direct output fixes dense projected pruning regression

Compare stock, per-key projection (MA1291) and direct-append projection
on the pinned engine. Preserve fallback to full parse on nonascending
sequence and return no partial plan on error. In the added holdout,
object keys use real curl archive entry names; history bodies and
uneven overwrite counts are controlled fixtures. All 360 cells had
identical complete plans and byte-identical serialized prune frames.

| Persisted cohort | Allocated B/plan, stock / per-key / direct | Median ms, stock / per-key / direct |
|---|---:|---:|
| Wide selects 1,024 of 1,536 | 1,195,932 / 777,122 / 556,078 | 0.961 / 0.424 / 0.358 |
| Deep selects 1,064 of 1,120 | 922,332 / 1,099,714 / 543,408 | 0.759 / 0.757 / 0.441 |
| Curl names select 1,014 of 1,270 | 1,029,116 / 795,778 / 552,110 | 1.220 / 0.707 / 0.587 |
| Wide selects none | 697,642 / 16,826 / 442 | 0.900 / 0.124 / 0.076 |
| Deep selects none | 407,146 / 2,234 / 442 | 0.356 / 0.040 / 0.039 |
| Curl names select none | 529,562 / 14,954 / 666 | 0.808 / 0.084 / 0.057 |

Direct append removed the dense-memory regression and avoided
unnecessary key materialization when nothing matched. Prefix/age
coverage and point lookup were exact; point stays on the legacy
lookup. Live overlays are not decoded by the persisted projection.
The optimization passed this portfolio, not an apply/replay or default
gate. Price a shared validated cursor to avoid keeping another
independent implementation of the existing wire schema.
