# MA1306: flat ID backing avoids per-key frame allocations

Test-only frame builder: first find the normal frame boundary and
group count, then assemble identical JSON entries over one flat ID
slice. Preserve the original size heuristic, field ordering and
frame bytes. All 56 interleaved cells and the empty-input control
matched the incumbent bytes; the incumbent frames decoded to
each fixture's exact ID count.

| Cohort | IDs / frames | Allocated B, old → flat | Allocations, old → flat | Median ms |
|---|---:|---:|---:|---:|
| Wide | 4,096 / 12 | 1,404,840 → 840,662 | 4,267 → 70 | 1.61 → 1.34 |
| Mixed | 3,584 / 4 | 427,272 → 293,306 | 2,105 → 23 | 0.57 → 0.46 |
| Deep | 6,208 / 6 | 591,016 → 409,011 | 590 → 39 | 0.72 → 0.62 |
| Narrow frames | 1,536 / 1,536 | 518,371 → 518,224 | 7,694 → 7,692 | 1.01 → 1.03 |

No extra win once there is essentially one ID per frame. Pure builder
measurements are not a claim about fsync, application time, or disk
footprint. Preserve the candidate for exact live/replay qualification.
