# MA2296: preset payload arenas reduced objects, not useful work
A single prepared-window buffer reserves disjoint slots from each descriptor's logical size. Workers still copy encoded bytes out of their compressor; only the destination changes. The whole buffer is bounded by 128 KiB and only used with an accepted preset and eligible small records. Larger, carried, raw and serial paths retain the old output. Exact: 135 staged hashes, codec counts, and 135 matching warm-ups across five cases, including small preset and random raw records together.

| Lane | Candidate allocation count / both stocks | Bytes allocated / stocks | Process CPU / stocks |
|---|---:|---:|---:|
| Small preset | .248 / .248 | 1.026 / 1.026 | 1.261 / 1.294 |
| Small preset + random raw | .286 / .286 | 1.042 / 1.042 | 1.026 / 1.014 |
| Small preset + larger records | .387 / .386 | 1.021 / 1.021 | 1.025 / 1.018 |
| All larger, parallel | 1.000 / .996 | 1.000 / 1.000 | 1.015 / .961 |
| All larger, serial | 1.000 / 1.000 | 1.000 / 1.000 | 1.066 / 1.010 |

Do not select: fewer objects increased total bytes and slowed the primary preset case. The test did not attribute the CPU difference to sharing vs over-reservation; a worker-local slab that reserves only emitted bytes is a separate hypothesis. Run bash ma2296/run.sh.
