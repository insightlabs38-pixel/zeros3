# MA662: eviction target sensitivity under physical accounting
**Screened, not selected.** At 448 KiB, 512 KiB, 3 MiB and 4 MiB, all three modes used the same MA660 physical receipt algorithm. Two independent runs per mode and 576 signed payload comparisons per cell gave 13,824 exact responses; settled ext4 blocks matched the measured charge in every cell.

At 4 MiB the 90% reference took 306 GETs and 9,529,945 bytes in both runs; the just-enough arm took 290 and 9,087,577 in both (4.64% less traffic). The independent 90% A/A arm took 307 and 291 GETs, with the latter already at 9,087,577 bytes. At 3 MiB its two arms cross; at 448 and 512 KiB transfer is near parity and scatter occupancy varies substantially. Whole-file eviction and scheduling determine which files remain, so these repetitions do not establish a robust policy advantage or latency win. As in MA659/660, never compare implementation overhead at different effective occupancy.

Generate the experimental source by applying `prepare.py` to the MA660-generated source, format it, and install alongside the pinned DF55 tests and the added fixture. See the runner and exact raw logs.
