# F31 sync study: frozen before any scored run (written 11:57Z; one 15 s unscored pilot only checked the counters)

Question (prompt agenda 4): does more commit grouping inside one store improve fsync occupancy without worse
acknowledgement latency or read fairness, and what share of the write path is sync? A shared cross-subsystem
commit admission is only worth building if today's per-store knobs leave grouping on the table.

Binary: bin/zeros3lab.sync = research prototypes (all switches off) + a counter/timer around each of the engine's
41 file/dir fsync sites and the existing dirSync request/execute counters (code/sync-instrumentation.diff).
Every arm, INC included, runs this binary. Regime R3-300 (3 CPUs, no quota or memory limit), 40 s open loop
after 5 s warm-up, mix I = get_range 20, get_small 35, head 5, list 5, put_small 25, put_med 9, ingest 1
(16 MiB mean), BG none and maint, seeds 1-3 (plan code/plan_sync.txt, queue code/queue_sync.sh).
Arms: INC (casSyncWorkers 4, batch 8 MiB), SW1 (ZEROS3_CAS_SYNC_WORKERS=1), SW16 (=16), B32
(ZEROS3_CAS_BATCH_MIB=32). These env knobs exist on the pin "for benchmarking".

Unit: median over the 3 seeds of each (arm, BG) cell, as a ratio to INC in the same cell.
- grouping: fsyncs per accepted write request (fsync_n / ok writes) <= 0.85x INC
- ack latency: put_small p99, put_med p99 and ingest p99 each <= 1.10x INC (1.10 = the 12% A/A spread rounded down)
- fairness: read p99 <= 1.10x INC; no drops or errors beyond INC's
An arm that meets all three in both BG cells is "better grouping at no cost"; one that improves grouping but
fails latency or fairness is a trade-off; one that does not improve grouping is "no gain".
If no arm is "better grouping at no cost", the conclusion is that per-store commit coalescing already captures
the available grouping on this guest and a shared commit admission is not recommended from this evidence.
Descriptive only (no verdict): fsync seconds per wall second, dirSync executed/requested, write MiB, CPU.
Runs start only after the regression lanes finish, so nothing else runs on the host.
