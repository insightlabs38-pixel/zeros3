# MA2051: exact frame bookkeeping screen

Pinned baseline: ZeroS3 `4074ce8cc838b1dfee37962979978d1adcefa1ea`, Go 1.27 linux/amd64.
Nine changed source members from public curl, nginx and zstd release archives; three coding policies each.
Archive checksums are in LR631. Stage the LR651 Go helpers with the probe, apply the generator to a pristine
copy of the baseline, then run TestMA2051FrameEncodingExactBookkeeping with LR631_CORPUS set.

| Isolated bit | Frame-only allocation ratio | Planner layout | Demote off |
|---|---:|---:|---:|
| 1: omit copy collection without a consumer | 0.904 | 1.000 | 0.881 |
| 2: avoid a no-op or disabled demotion | 0.998 | 0.998 | 0.881 |
| 4: reserve final envelope | 0.978 | 0.978 | 0.972 |
| 8: pre-size retained frame copies | 0.944 | 0.944 | 0.931 |
| All | 0.864 | 0.914 | 0.728 |

All 162 configurations matched exact envelope bytes and ordered base refs; when requested, the
returned layout matched as well. Stock round trips restored each release member. Ratios are medians
over nine individual case ratios in each policy; rows record wall and process allocation over
three rotations of three encodes. Combined wall ratios were 0.925, 1.007 and 0.916, not a store-wide speedup.
Bit 4 also changes the initial header slice construction in the probe; confirm via a clean patch.
The production candidate should guard disabled demotion but not add a speculative second scan on enabled demotion.
