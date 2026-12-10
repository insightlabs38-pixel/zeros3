# MA860: reuse the validated Parquet parse for leaf expansion, not whole replay
Independent adapter tests after stamped MA859. 224 exact whole reconstructions and 672 component enumerations, on four production-proven native representations. Fresh verified sources per operation. Exact original output SHA-256, ordered referenced-component SHA and counts matched. The wide cases emit 808 descendant refs per enumerator.

| Wide workload | Expansion CPU | Allocated bytes | CPU wins |
|---|---:|---:|---:|
| Snappy | .586 | .611 | 7/7 |
| Uncompressed | .570 | .614 | 7/7 |

The narrow controls also allocated .740/.766× in expansion. This is **direct reachability walk cost**, not end-to-end GC or compaction timing. Whole replay saved at most 1.3% of allocated bytes with mixed CPU (up to 1.109×); leave that path alone. The next clean candidate qualifies only leaf expansion, independently of the already tested input/output range data. No format, cache or physical storage changes. [Paired summary](raw/summary.txt) · [Receipts](raw/matrix.log).
