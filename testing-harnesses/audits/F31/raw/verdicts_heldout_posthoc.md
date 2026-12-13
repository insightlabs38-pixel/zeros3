# F31 held-out and post-hoc verdicts (measured; held-out mix H, seeds 101-103; post-hoc arms labelled)

Medians over 3 seeds; ratio = arm / INC on the same mix and cell. Tables: `cells_heldout.jsonl`, `cells_training.jsonl`.

## Held-out workload shift (mix H: 45% small hot reads, 1% 32 MiB ingest, bursts 2.5x for 30% of each 10 s)
- H overloads R3-600: INC and GOV both drop ~60% of offered requests (14.7k-15.9k drops per 3 runs at the
  256-outstanding cap). Read p99 there is censored and those two cells carry no verdict. This was not
  piloted before the freeze (deviation; see README).
- GOV, Q15-150 (no drops): opt read p99 0.73 (170 vs 233 ms) with slice time unchanged (progress 1.03);
  deep verify read p99 0.82 (168 vs 203 ms) with verify 1.64x longer (13.8 vs 8.4 s). GOV failed its training
  rule, so this is descriptive: under a CPU quota and a bursty mix the governor trades background speed for
  foreground tail, as in training (verifydeep Q15-150 0.81 / progress 0.75).
- MEM2, MT-300 opt (the frozen confirmation): read p99 0.64 (213 vs 332 ms), live heap 0.73, slice time 1.16,
  drops 2 vs 132 -> passes all three held-out bounds. MEM2 stays a TRADE-OFF overall (training losses in other
  cells, `verdicts_training.md`).

## Post-hoc arms (frozen in `FROZEN_POSTHOC.md` before they ran)
- MEM3 (ledger, never lends, no share shifting): training MT-300 opt live 0.57, read p99 1.02, slice 0.93;
  R3-300 opt read p99 1.05 with live 0.94 / RSS 492 vs 524 MiB (MEM2: 1.38 / 709) -> passes the MEM bounds
  in training and removes MEM2's no-limit footprint growth. Still a trade-off under the limit: MT-300 maint
  read p99 1.27 (37.5 vs 29.6 ms). Held-out MT-300 opt: read p99 0.90, live 0.69, slice 1.17 -> passes the
  bounds, but drops 334 vs 132 (one seed 258), so its held-out tail is not better than INC in a trustworthy way.
- PLIM (DF94 candidate, only the planning-source budget follows GOMEMLIMIT/8): training MT-300 opt live 0.62,
  read p99 0.93, slice 0.91 -> passes. Held-out MT-300 opt: live 0.87 (bound 0.80: FAIL), read p99 1.01,
  slice 1.14, drops 98 vs 132. So the one-function cap delivers most of the live-heap cut on the training mix
  but not under H; likely because ingest buffers rather than planning sources set the peak there (inferred, not profiled).
- Mechanism evidence (controller_stats.jsonl): the pressure signal fires 13-32 ticks per MT-300 run even
  without Go-heap pressure, because PSI memory there is page-cache reclaim against the 400 MiB cgroup;
  shrinking Go caches in response adds misses and does not relieve it. Chunk-cache ghost hits: 454-776 per
  MT-300 run, 61-115 without a limit; manifest-cache ghost hits 0 everywhere (its 32 MiB budget held at most
  2.4 MiB on this fixture). With no limit MEM2 lent the chunk cache 127 MiB (4x) for a hit-rate rise 0.04 -> 0.14
  and no read-p99 change: low marginal benefit per byte.
