# DF100 state

- Owner token: df100-c05bea738094 (DF100 pair-3 contributor; DF99 is integrator and sole publisher).
- Baseline (common with DF99): research/next 0fdbf475832f35958a30492e6ac991f73e5df0e1 (DF97_DF98_INTEGRATED, pair 2 closed, leases released).
- Lease: active, expires 2026-12-14T21:10:11Z.
- Checkpoint: checkpoint after large prune (reopen 1.30 -> 0.13 s); canonical descriptor codec (legacy publish 0.09-0.18x CPU, first show 0.42-0.77x; fuzz clean); overlapped page writes (paged publish wall 0.31-0.42x).
- Restore witness contract: confirmed by DF99 (its STATE, 20:05Z, with amendments) and implemented accordingly: witness_snapshot / commit_snapshot_witness, checked in commitSyncRequest before chunk reads; used only when snapshot and destination endpoints are the same server; refusal falls back to restoreWitness.
- Remaining: restore A/B; replay-debt trigger A/B; final focused regression (native + retire-all) on frozen candidate; README/IDEAS; DF100_READY.
