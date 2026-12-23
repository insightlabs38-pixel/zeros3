# DF63 D63-B: one-load derived negative lookup headers (held)

Independent native locator-run study at exact DF135 owner. Current persisted native run has separate checked bucket start table and sorted 16-bit fingerprints; random negative queries load the table and then the fingerprints. We evaluate four read-only derived header representations built strictly from the already validated native table/fingerprint bytes. A mask can only prove no matching fingerprint; positive spans still invoke the exact native fingerprint range and native row integrity/digest validation. Callers only consume matching spans, not lower-bound insertion points. Every nonempty matching span and every empty result in scalar and native-style interleaved batch paths is checked exactly against the existing implementation.

Variants:
1. 64-bit start, saturated count and 16-bit occupancy mask.
2. 64-bit start and 32-bit single-position occupancy mask; on possible match, adjacent start is end.
3. Same with two deterministic occupied bits per fingerprint for a tighter mask.
4. Alternative embeds the largest power-of-two occupancy mask that fits the spare high bits of a 32-bit row-start word; retains identical projected resident table geometry, falls back when there is insufficient space.

Actual persisted native run: 220,000 real 64-byte Go executable fragments, actual native published pack (29,040,080 bytes), real run writer, reopened validated sections, exact actual sample row and CAS payload checks. Also 2M and 12M controlled uniformly distributed native fingerprint-table geometries, with actual scalar and locBatch interleaved paths and random query streams. Query mix measures existing **fingerprint** matches, not all true full-row hits; no full service latency claim. First and final separate panels, including 0/10/20/50/100% fingerprint-positive query mixtures.

Selected final one-core CPU medians per 600,000 probes:

| Workload | Stock scalar | 32-bit single mask | 32-bit two-position mask | Zero-extra packed32 |
|---|---:|---:|---:|---:|
| 12M, all negative | 111.5 ms | 45.0 ms | 53.0 ms | 99.3 ms |
| 12M, 20% matched | 147.9 ms | 74.3 ms | 73.6 ms | 98.6 ms |
| 12M, all matched | 120.3 ms | 167.2 ms | 173.0 ms | 166.4 ms |
| Real native run, all negative | 19.9 ms | 9.1 ms | 10.9 ms | 18.7 ms |
| Real native run, all matched | 18.9 ms | 22.6 ms | 21.0 ms | 21.1 ms |

The larger native-style interleaved batch 12M all-negative medians 69.0→45.7/38.2 ms; mixed/positive results retained in raw receipts. Final real 10% matched batch 25.3→11.8/9.5 ms, however several 2M mixed lanes reverse. Projected replacing the 4-byte table with the 8-byte header adds 4 bytes per bucket (0.52 B/row for 2M, 0.70 for 12M; actual prototype retains both headers for exact comparison). First real-derived 220k mode2 build ~1.4 ms. Packed32 uses no extra projected table bytes but frequently loses time to the smaller mask and extra extraction. The original native run wire remains unchanged in this test.

**Held, not a universal native improvement.** Genuine negative-heavy acceleration, but positive-heavy path regressions and memory charge need actual protocol-level observed miss mix and per-operation/adaptive routing before enabling. No changes to native run proof, disk format or adoption. Preserve all four variants for next native workload study; don't mistake synthetic negatives for a universal service gain. Explicitly retain existing interleaved bestMany. Reproduce using unchanged DF135 owner, Go1.27.0 and test source; ZEROS3_RUN86_ROOT points to actual executable from 071. Both panels exact, native proof and full per-key batch checks passed.
