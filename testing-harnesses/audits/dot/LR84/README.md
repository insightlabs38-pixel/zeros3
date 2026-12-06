# LR84: shared credits for the pack-writer pipeline

**PROMISING in replay; not qualified for the engine.** MA137's elastic eight-buffer ring is unchanged.
Source: closed DF44 `f59a37a6a703ecfe893fb522540d822336de658b` with the MA137 preferred series; exact engine SHA-256 `9bca9fdc6a23cc945863bee0b6d84d4251ff7c7c4483487ff489ac3cad505927`.

The current writer must keep a submitted buffer until both ordered consumers finish. The experiment asks how much queued memory is useful, and whether a late short job loses its place when large jobs arrive first. It measures both so a lower memory cap cannot win by hiding starvation.

Four authentic-asset pack-writer runs at each of two widths gave 121 full-buffer samples per stage. Hash p50/p90: 148/175 µs. File-write p50/p90: 70/106 µs. All eight sampled file/digest checks passed. These are instrumented local OS-buffered writes, not SSD or durable commit latencies.

315 trace-calibrated cells span three arrival/tail shapes, three stage-worker counts, five seeds and seven policies. The table reports peak queue slots for the shape and paired medians and worst cases across 15 cells, relative to elastic per-writer eight:

| Shape | Fair shared16 / per8 peak | Wall median / max | Short-job median ratio p50 / max | Greedy16 short ratio p50 / max |
|---|---:|---:|---:|---:|
| Mixed | 16 / 78 | 1.000 / 1.010 | .641 / .747 | 5.548 / 6.676 |
| Delayed short arrivals | 16 / 79 | .998 / 1.001 | .507 / .577 | 2.454 / 3.054 |
| Delayed short arrivals, disk tails | 16 / 79 | 1.000 / 1.075 | .514 / .883 | 2.369 / 2.921 |

Shared32 avoided the worst global16 wall regression in the shaped-tail cells (max 1.000× versus 1.075×) but gave up 16 queue slots and some short-job benefit. Per-writer four was a meaningful alternative: mixed short-job median .597× with ≤44 queued slots; staggered-tail short median .724×, wall max 1.026×. There is no universal best shared depth. The separate 150-cell shaped replay is retained, not pooled with the calibrated result.

The design lesson is stronger than the exact numbers: greedy admission can harm short jobs while total wall time looks nearly unchanged. Queue cap is neither heap nor an on-disk allocation bound. The model centralizes stage workers, draws service samples independently, and simulates fsync as a non-contending completion tail; the actual engine has per-writer workers, an untimed producer, and real fsync contention. The replay is not native throughput evidence.

**Next:** native MA138 alternatives: strict shared resident extras with one slot reserved per writer versus a per-writer depth control. Add both pipe-stall failure-path and late-short native tests; preserve exact output and the existing early-sync sequence. Do not infer native FIFO fairness from the round-robin replay.
