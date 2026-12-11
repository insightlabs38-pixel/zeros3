# MA1481: guarded probation on verified native pack contexts

Keep 64 total resident slots and use at most eight for probation. The guard compares ghost creation/promotion to the oldest protected insertion stamp, not a last-hit timestamp. Replayed 64,512 dictionary requests to 160 paths mapped to two native pack images; exact bytes and bounded accounting were checked after every request. Four randomized-access tapes, three capacity/rotation controls, three brackets per policy.

| Shape | Stock FIFO total read bytes | Full-only 2-touch FIFO | 8-slot guarded probation |
|---|---:|---:|---:|
| Fits | 1.86 MB | 1.86 MB | 1.86 MB |
| Immediate bursts | 4.13 MB | 4.48 MB | 4.13 MB |
| Recurrent scan | 77.22 MB | 58.54 MB | 60.94 MB |
| Scan | 78.76 MB | 57.09 MB | 58.60 MB |
| 65-context loop | 44.67 MB | 4.94 MB | 9.48 MB |
| Shift | 35.81 MB | 34.24 MB | 32.88 MB |
| Beyond ghost | 88.15 MB | 67.53 MB | 68.93 MB |

The burst tape only has about 70 distinct keys; it confirms direction, not the 1.82× simulated penalty on a prolonged burst stream. After the shift, guarded probation cuts early misses 43→36 against two-touch, still behind stock's 26. Unguarded probation, also in the receipt, had worse recurrent scan bytes but lower beyond-ghost bytes. No policy dominates, and ordered metadata scans on hits in this prototype are not free. Leave all policy changes test-only. Follow up with long bursts from full resident state and quantify the stock lock cost in a separate isolated benchmark.

Apply the engine diff and add the Go test at DF71/72. This measures file-layer bytes, not physical device traffic.
