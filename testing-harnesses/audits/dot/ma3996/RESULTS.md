# MA3996 result: counters improve; timing does not justify promotion

The 256-element fixture walked 49,152 directory positions per
batch before the range guard and 431 afterward. Sparse offsets
saved 179,712 additions (186,320 → 6,608) using 1,024 additional
retained bytes. The 65,536-element fixture already needed just
59 additions and did not allocate offsets. Actual decoded
window count, payload bytes, allocation and authenticated outputs
matched in all arms. Both ordinary and race passed, including
native DF110 optimizer/serve controls.

Elapsed results mixed: the 256-element combined arm beat stock
in three of five rotated rounds; arithmetic-only also won three
and anchors-only won four. At ordinary windows, the combined and
arithmetic-only arms each won one of five. No serving gain follows.
Do not enable offsets by default or claim a serving speedup.
The real signed repeated-window cache experiment is independent.
