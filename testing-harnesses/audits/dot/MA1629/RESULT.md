# MA1629: current-engine holdout for ordered history pruning

[MA1627](../MA1627/RESULT.md) source on DF73/74. Seven
interleaved planner comparisons per retention setting, with 256
real keys, a checkpoint reopen and one post-checkpoint overlay.
The legacy and ordered reports agree exactly, including selected
version IDs, sequences and byte counts.

| Plan | Selected | Legacy / ordered allocation | Legacy / ordered median CPU |
|---|---:|---:|---:|
| Keep one | 257 | 311,352 / 99,320 B | 380 / 84 µs |
| Keep ten | 0 | 228,800 / 440 B | 199 / 41 µs |

These are planner costs, not whole prune or physical-reclaim
costs. Apply the keep-one plan and reopen. Verify six signed
4 KiB ranges, before and after restoring an older retained
version, across three keys. Original and restored content match.
