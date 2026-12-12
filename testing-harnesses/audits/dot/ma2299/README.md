# MA2299: COVER growth saves memory but loses robustness
Compare the fixed MA2294 table, a smaller initial table that grows at 5/8 occupied, and two dense stock labels. Eight rotated four-arm rounds, 128 exact planner sequences. Before pricing, both sparse variants also matched the actual dictionary bytes of dense COVER for samples from all five cohorts, including tiny, real-file rejection and high-uniqueness controls. Matching nil admission decisions alone would not have proved equal dictionaries.

| Lane | Fixed allocated / stock | Adaptive allocated / stock | Adaptive CPU vs stocks |
|---|---:|---:|---:|
| One JSON context | .557 | .280 | .888 / .737 |
| Twelve alternating JSON contexts | .551 | .270 | 1.047 / 1.081 |
| Actual small nginx files | .194 | .179 | .521 / .307 |
| Seeded near-unique input | .318 | .517 | 1.327 / .797 |

The normal JSON sample had ~25,200 distinct 20-bit keys. Adaptive used one growth there but three in the near-unique control (~62,800 keys), increasing allocated bytes from 1.47 MB for fixed to 2.38 MB and giving up the consistent CPU benefit of fixed. It also ran slower in the twelve-context warm workload. Keep the bounded non-growing scheme for qualification; smaller but safely sized fixed capacity is a separate test, not a change to scoring. Run bash ma2299/run.sh.
