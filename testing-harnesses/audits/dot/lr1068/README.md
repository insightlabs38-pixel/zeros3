# LR1068: one late tail preserves most clustered read savings
Genuine DuckDB file-interface reads on the exact LR1066 synthetic
late-span shape, with exact answers for late hit, unchanged hit and
absent IDs in both distributions. Twenty-four results. The writer's
late tail was either one file or split into eight smaller Parquet
files; logical rows were identical.

| Localized lookup | One tail | Rank recluster | Eight tails |
|---|---:|---:|---:|
| Late hit bytes | 216,541 | 203,712 | 243,265 |
| Late hit file-interface calls | 11 | 7 | 23 |
| Unchanged hit bytes | 268,549 | 259,824 | 291,788 |
| Absent lookup calls | 5 | 4 | 12 |

One small append tail preserves most locality; many tiny tails raise
metadata work even without changing rows. Compare actual physical
retention and repack write cost in MA4450/MA4454, not billing. Native
file-interface calls do not imply the same number of HTTP requests.
