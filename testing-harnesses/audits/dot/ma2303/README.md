# MA2303: guarded index batching exact, large V2 timing needs a holdout
Use the bounded index writer only for at least 256 records; retain original code below cutoff. Six A/B/A rounds each, 144 exact pack hashes and verified index lists in eight V1/V2/size lanes. The cutoff preserved allocation in empty, tiny and 255-record cases.

| Count | Allocated bytes: stock → candidate | Process CPU vs stocks |
|---|---:|---:|
| 255 | 14,104 → 14,104 | .995 / .989 |
| 256 | 14,104 → 7,320 | 1.036 / 1.033 |
| 257 | 14,104 → 7,320 | 1.100 / 1.092 |
| 1,024 V2 | 57,880 → 7,320 | 1.007 / .982 |
| 16,384 V1 | 852,504 → 7,320 | .891 / 1.016 |
| 16,384 V2 | 852,504 → 7,320 | 1.544 / 1.572 |

Allocation gains are exact and bounded, but V2 CPU regressed here after improving in MA2298. The current interval can include work left in the asynchronous pack writer from the body before Finish. Retest with that work explicitly drained before timing, several batch widths, and a separate real staging check before selecting a change. Reproduce with bash ma2303/run.sh.
