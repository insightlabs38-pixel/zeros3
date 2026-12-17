# DF41 method

- **Stages.** Screening and design on F19's dev and holdout splits (re-fetched, manifests identical to F19's; development
  data here) -> native implementation -> rules frozen and pushed (`FROZEN.md`) -> fresh h41 fetch -> one frozen A/B
  -> qualification. Anything after the A/B is labelled post-holdout.
- **Lanes.** `code/zeros3_df41lane_test.go` replays an F19-format trace through the native DF27 machinery: ordinary
  `PutObject`/`DeleteObject`, `optSched` on a virtual clock (settle 1 epoch, max delay 3, work budget 256 MiB),
  `maintRunner.optimizeDue` while slices are due and one `maintRunner.pass` per epoch (online maintenance:
  collection, repack, journal seal), plus 4 drain epochs. Prunes: `trace` (API keep-last 2 of each windowed family
  at the end of an epoch, before its slice) or `native` (runner keep-last 2, every key).
- **Planner view.** `code/zeros3_df41diag_test.go` builds the optimizer graph of a store and reports the incumbent,
  the global search from the incumbent, the same search from a virtual all-CDC selection over the same options and
  inventory (writes priced against the real store), and exhaustive enumeration where a partition has <= 2^20
  combinations. "Collected plan" = the same after `gc -apply` on a copy.
- **Bytes.** Modeled retained bytes from the planner; physical: st_blocks of the store without `plan-cache` and
  `remote-cache` after a CDC-only drain (`code/cold.py`: gc, repack -recompress -max-live-percent 100, compact,
  gc), hot and after cold rebalance (LZRC + pack dictionaries); plan-cache bytes are reported apart.
- **Cold economics.** `code/zeros3_df41cold_test.go` pairs, per delta-coded content of an optimized store, its
  delta pieces' stored bytes with its CDC chunks' stored bytes in a CDC-only store after the same maintenance chain,
  hot and cold. A sign flip = the cold delta is not smaller than the cold CDC form.
- **Work map.** `code/zeros3_df41wa_test.go` plans each family of a CDC store alone (serve policy, no apply, cold
  plan cache) and records CPU against the modeled saving.
- **CPU and memory.** Lane process user+sys CPU and peak RSS via `code/runr.py` (getrusage of children). 4 vCPU,
  15 GiB host, Go 1.27.0, one lane at a time; arms interleaved with alternating order per repetition.
- **Exactness.** `verify -deep` after every drain; `TestF19Read` (F19's reader, unchanged) reads every current and
  retained version and compares SHA-256 with the trace.
