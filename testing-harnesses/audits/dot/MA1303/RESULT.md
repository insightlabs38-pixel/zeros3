# MA1303: physical usage reuse helps only the larger dry-run control here

Same-epoch GC + repack diagnostics, three arms: independent marks and
usage scans, one mark, one mark and one pack-usage scan. Both operations
remain dry runs; pack-usage calculation reads locator metadata, not
pack data. Seven interleaved triples across four cohorts. All 84 cells
matched complete reports and the test verified unchanged journal bytes.

| Cohort | Packs | Median wall, independent / shared mark / shared both | Allocated B, shared mark → shared both |
|---|---:|---:|---:|
| Loose | 0 | 9.34 / 6.03 / 6.30 ms | 2,292,943 → 2,290,946 |
| Packed/pruned | 1 | 4.01 / 2.50 / 2.64 ms | 1,321,027 → 1,319,866 |
| Mixed | 1 | 5.90 / 3.58 / 3.65 ms | 1,495,317 → 1,495,272 |
| Many small packs | 15 | 15.64 / 12.64 / 10.15 ms | 5,353,002 → 5,348,205 |

The 15-pack holdout adds 320 current roots and 1,040 retained rows,
and the extra reuse was faster in five of seven pairs; one large
outlier moved in its favor. It did not consistently help at 0–1
packs. The main repeatable benefit comes from sharing the mark, not
from a large allocation reduction in usage accounting. No new default,
and neither proof can be carried across a mutation or epoch change.
