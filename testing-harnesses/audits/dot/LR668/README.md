# LR668: derive local dictionary windows from literal neighbors

LR665 used the longest copy on the two most-used bases as its dictionary
window anchors. This separate panel adds a more specific mechanism: infer
likely source offsets immediately around literals from adjacent copies,
aggregate their evidence, and try the two strongest nonoverlapping windows.
Mode 2 tests individual full windows; mode 3 tests half windows and their
ordered combined dictionary. Stock and all local arms share the exact
MA2060 writer reuse so the chooser, not compressor reuse, drives differences.

Pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Twelve real release
members (eight different from LR665, four overlap) across curl, nginx and zstd.
Two incumbent policies, four arms, 96 exact reconstructed targets.

| Incumbent | Stock bytes | Neighbor full windows | Pooled size delta | Median local wall | Worst file |
|---|---:|---:|---:|---:|---:|
| Window-only | 13,544 | 13,561 | +0.13% | 0.520 | +1.71% |
| Three dictionaries | 13,405 | 13,561 | +1.16% | 0.321 | +2.22% |

The longest-copy rule was faster than neighbor-full windows in the three-
dictionary comparison but lost more space. Half-window unions lost more space
than neighbor-full windows on this panel; their faster wall does not justify
that change. Test window-only replacement against a new corpus, native
planner CPU, and retained physical bytes/pruned replay before policy adoption.
