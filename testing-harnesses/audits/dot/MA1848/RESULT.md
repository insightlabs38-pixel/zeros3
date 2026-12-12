# MA1848: Exact grouping without a second full map, cold LZRC holdout

Compare incumbent, position bitmap, exact-key grouping table, and the
MA1846 hybrid with one known-equal group per possible hash bucket.
Three rotated runs per arm on both native cold shapes. Every arm retained
one equivalent dictionary and copied 380 byte-identical encoded payloads.
Output lengths and digests matched within each fixture; all 72 signed
whole reads after reopen matched.

| Go source, exact cold carry | Allocation | Repack median | liveCovered median |
|---|---:|---:|---:|
| Incumbent | 1931.77 MB | 636.1 ms | 604.3 ms |
| Position bitmap | 29.67 MB | 180.0 ms | 146.1 ms |
| Second exact table | 30.47 MB | 70.2 ms | 37.0 ms |
| Hybrid, exact comparison first | 29.39 MB | 53.7 ms | 21.5 ms |

On stock small records, the hybrid used 28.63 MB versus 33.65 MB for
incumbent and 28.63 MB for bitmap. Stock whole-operation medians were
68.7, 72.0 and 73.1 ms respectively. These smaller differences are
fixture-specific; compare the larger repeated-source separation rather
than a universal latency claim. Allocation is not peak memory.

This panel favors qualifying the hybrid as a separate successor to
[MA1847](../MA1847/), with mandatory exact fallback for mixed buckets.
Reproduce with the adjacent test and launcher, the prior bitmap, exact
table and hybrid generators, pinned DF79 and LR596 corpus.
