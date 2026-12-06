# MA181: independently compressed, read-verified capsule pages
**Preserved archive experiment; no engine change selected.** Versioned test-only index records hold exact encoded and logical lengths. Pages use independent dictionary-free DEFLATE only when bytes including framing save at least 5%. The range reader never decodes another page to serve a request. Original SHA-256, ordered metadata tree, and portable identity are checked. Existing MA180 data-handle cap remains eight; reuse experiments cap decompressed memoization at 128 pages and 1 MiB per request. A memo hit requires a fresh encoded range read and matching encoded SHA after a previously verified raw SHA; the current walker still hashes the supplied raw page.

| Cohort, P2 | Raw/encoded capsule blocks, B | Raw proof ms | Codec reuse ms | Verified decode memo ms |
|---|---:|---:|---:|---:|
| curl | 626,688 / 573,440 | 14.80 | 18.38 | 20.20 |
| libarchive | 225,280 / 200,704 | 4.65 | 6.36 | 6.25 |
| Stable synthetic | 466,944 / 270,336 | 26.97 | 50.49 | 31.30 |
| Spread synthetic | 2,596,864 / 1,441,792 | 55.82 | 78.66 | 70.27 |
| Rotate synthetic | 4,378,624 / 2,596,864 | 82.22 | 97.15 | 118.10 |

Synthetic rows have stronger repeated identity patterns than real release metadata; do not generalize the 40–44% gains. Real pairs saved 8.5–10.9% on P2 and 9–10% on P4. Decoder reuse eliminated most transient codec allocation and was the simpler choice for rotating pages. On stable catalogs the memo reduced 876 decodes to 95; waiting for two sightings made it 166 decodes and did not improve latency. Low-reuse catalogs have no basis for paying memo costs eagerly. In every trial the compressed path stayed slower than the uncompressed capsule; no default change.

Targeted race guards cover reused decode after malformed input, exact declared lengths, appended data, corrupted data after filling either memo, invalid raw length declaration, and exact raw/encoded byte round-trips. Logical read counters count requested stored bytes, not device I/O or cache misses. Underlying files are scratch-only artifacts and no live snapshot data was deleted.
