# MA138: shared resident pack buffers and writer-private progress

**PROMISING, not selected.** Preferred source remains MA137 `9bca9fdc6a23cc945863bee0b6d84d4251ff7c7c4483487ff489ac3cad505927`, based on closed DF44 `f59a37a6a703ecfe893fb522540d822336de658b`. Audit span: pack-writer allocation, handoff, worker releases, flush and close (roughly 33300–33547 in the MA137 source).

The baseline retains each writer's largest observed elastic ring until close. The prototype gives each writer one private progress buffer and bounds borrowed extras at a process-wide cap. **Credit** recycles an extra immediately after both consumers finish. **Lease** acquires only when a writer's ring grows, keeps local fast reuse, and returns extras on flush/close. The latter is not an implementation of LR84's round robin and cannot promise that a late writer gets extra capacity.

| Native local run | Legacy heap p50 | Credit16 heap p50 | Lease16 heap p50 |
|---|---:|---:|---:|
| Six 9 MiB plus six delayed 640 KiB, end fsync | 18.93 MB | 7.39 MB | 7.52 MB |
| Held-out 24 × 480 KiB, end fsync | 18.98 MB | 10.59 MB | 10.59 MB |
| Held-out alternating 24 MiB + 40 KiB, end fsync | 10.52 MB | 7.51 MB | 7.37 MB |
| One 24 MiB writer, end fsync | 2.10 MB | 2.36 MB | 2.10 MB |

The burst experiment includes 96 fresh processes, with control depths 32 and nonbinding 112, end fsync both on and off. Credit16's delayed-short median paired ratio was .73× with fsync, but the worst paired short median was 2.09× (4.97× without end fsync). Lease16 did not repair that uncertainty: median paired short job time was 1.20× with end fsync. In 72 held-out processes, median paired wall ratios for credit/lease were 1.03×/1.11× for one, .88×/.91× for many, .94×/.97× for alternating arrivals. Some timing pairs were clear host outliers, so no speedup or reliable regression bound is claimed. Heap is an end-of-burst live-owner snapshot with GC disabled, not peak RSS, and excludes the preallocated fixture; shared cap bounds owned extras, not garbage or OS page cache.

**Verified in the native engine:** all five exact pack classes and 640 independently verified authentic-asset records had identical pack IDs in all three modes. Pipelined repack/direct-ingest crash matrices, ordinary input failure, partial flushing through early fsync, and concurrent duplicate direct ingests passed. Each of the two implementations passed 12 repeats of both a real pipe drain and a broken pipe with three borrowed slots occupied, while a late writer independently completed. Case-specific race checks are listed in QUALIFICATION.md.

**Decision:** preserve both testable patches. Shared credit16 has the best pressure numbers in this worker-count setting, but adds synchronization and 263 KB median heap for one writer. Lease16 minimizes transfer overhead but can keep capacity tied up until flush; a single process-wide domain also couples unrelated stores. A future implementation should attach a budget to a real, explicitly sized workload domain and verify fair and isolated progress on a less noisy filesystem. No production change; the preferred build remains MA137.
