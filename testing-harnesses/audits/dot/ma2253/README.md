# MA2253: Measure the native catalog/run build, not only its sketch
Real store lifecycle on four original uncompressed release TARs per family,
one current object plus three historic versions. Compare the original with
MA2248's unchanged-pool sketch path. Stage writes, content proofs, native
catalog and run serialization all execute normally.
Only the generated timestamp is pinned for immutable byte comparisons.
All 30 builds produced identical catalogs and runs; the last stage in each
family was activated and the current object restored exactly.

| Lane | Median paired CPU | Median paired wall | Faster CPU pairs |
|--|--:|--:|--:|
| nginx | 0.794× | 0.784× | 4/5 |
| zstd | 0.927× | 0.922× | 3/5 |
| curl | 1.280× | 1.284× | 2/5 |

The result is mixed. Curl both improves and regresses in different pairs
despite matching source bytes/metadata; several runs in both arms show an
approximately 5.25 MB allocation step. That is not evidence of a consistent
new allocation in the sketch itself, whose buffer geometry is unchanged.
No whole-index speedup claim. MA2258 adds A/A controls, source read/hash
timing and GC counts before choosing whether to recommend this path for builds.
See the paired raw receipts and [pinned inputs](../df81-release-fixtures.sha256).
