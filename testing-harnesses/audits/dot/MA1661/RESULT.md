# MA1661 | Exact contiguous journal comparisons

Base: `6f3505b4ce112793e6ea6245bd2485b0f8933416` with the MA1658 improvements in all arms. Batch strictly adjacent unit frames into bounded 8/32 KiB owner journal reads, never cross known EOF, and compare each unit in original order. On a failed wide read fall back to the exact existing reads. No shared-open or redo-write change.

| Fixture | Exact compare reads, stock / 8 KiB / 32 KiB | Bytes per arm | Median warm CPU ms, stock / 8 / 32 |
|---|---:|---:|---:|
| Dense, 6,144 units | 6,144 / 95 / 24 | 768,000 | 13.27 / 12.88 / 12.68 |
| Mixed width, 280 units | 280 / 5 / 2 | 35,220 | 5.67 / 5.90 / 5.67 |

All 60 signed reopened bodies matched. Counts measure only the journal compare reads, not all engine I/O or device traffic. Large syscall-count gains translated to less than 5% whole-open CPU on dense and none on mixed width; the wide buffer increased mixed-width allocations slightly. Preserve the experiment, not another production startup patch.
