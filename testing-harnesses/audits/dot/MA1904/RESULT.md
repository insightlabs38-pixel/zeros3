# MA1904: Exact sketch speedup survives complete index generation

Pinned DF79. Actually writes and verifies staged indexes on two object
cohorts derived from Go 1.27 archive/compress/encoding. A fixed generation
lets catalog and posting-run digests compare exactly. Normalize only
temporary filenames before comparing reports. All 24 staged results
matched, including run digest, ordinal catalog bytes, and counts.

| Cohort | Stock / MA47 / sieve / four-chain CPU |
|---|---:|
| 320 × 10 KiB | 23.39 / 24.28 / 16.25 / 15.14 ms |
| 10 × 1,250 KiB | 72.33 / 65.04 / 44.77 / 39.58 ms |

Medians of three rotated repeats. Wall 26.38→19.14 ms and
78.73→43.17 ms respectively from stock to four chains. Warm buffers
and object read paths are part of the full stage, but the allocator's
pool variance is not attributed to the sketch. The actual visibility
pointer is not changed in this experiment. A clean patch and separate
compressed-pack holdout follow.
