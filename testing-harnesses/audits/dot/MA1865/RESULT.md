# MA1865: Packed radix order helps interleaving, not every deep scan

Actual DF79 native deep Verify after raw worker scratch. Compare the
incumbent pack/offset/index tuple sort, compact-key comparison, and
stable radix. A larger-than-32-bit offset falls back to the full tuple
without truncation. Three rotations in each shape; all 27 serialized
Verify reports and all 81 signed ranges matched.

| Full Verify, stock / compact compare / radix | Median CPU | Ordering elapsed |
|---|---:|---:|
| 16 data packs, 16,384 records | 60.85 / 59.40 / 61.86 ms | 1.74 / 1.52 / 1.50 ms |
| 64 packs, 65,536 grouped records | 255.39 / 256.06 / 270.12 ms | 10.55 / 9.53 / 6.87 ms |
| 64 packs, 65,536 striped records | 308.62 / 302.98 / 284.69 ms | 16.59 / 15.19 / 5.86 ms |

The striped case retains the useful part of the large helper speedup;
the grouped case does not warrant a blanket switch. Whole-verification
allocation shifts under 2% in the 65k lanes. No general throughput or
default recommendation. Test cheap order-disorder gating before further
qualification and retain exact fallback/ordering.

Reproduce with the adjacent Go test, generator and launcher, DF79,
MA1826/MA1857 source support, and the LR596 corpus.
