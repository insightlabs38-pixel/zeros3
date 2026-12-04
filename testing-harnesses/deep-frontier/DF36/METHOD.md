# DF36 method

**Harness** `zeros3_df36_panel_test.go` (tags `df33bench,df36bench,b5locality,b1rangeexperiment`, reuses DF33/DF22 helpers).
- `TestDF36Panel`: for each family, the reclaimed CDC store (DF33 build) is copied into four lanes: hot, opt
  (`zeros3 authority optimize -apply`, default policy, incumbent CLI for both variants so stores are identical),
  cold (LZRC cold tier for current and history), remote (cold, offloaded to a local S3 endpoint behind the DF22
  shaper, 20 ms RTT, 200 Mbit/s, remote disk cache off). A signed in-process S3 server serves:
  HEAD cold/warm, GET miss, whole cold/warm, 300 random 4 KiB and 64 KiB ranges cold/warm, 8x32 clustered 4 KiB
  ranges, history whole and 4 KiB ranges (internal reader; the API has no versionId), and 1,200 mixed operations
  (Zipf 1.1 popularity, 70% 4 KiB range / 20% whole / 10% HEAD) from 4 and 16 clients. "Cold" = manifest, chunk,
  authority, representation, dictionary and remote page caches purged once before the sequence (OS page cache
  not dropped). Every whole body is SHA-256 checked against the corpus, every range against the verified body;
  each lane ends with `verify -deep`. CPU = process rusage (client included), allocation = runtime MemStats.
  The client uses one pooled buffer and streams whole bodies into SHA-256 so its own allocation stays small.
- `TestDF36RangeProfile`: engine-only reads (`openObjectReader`, no HTTP) of current objects of a kept lane store,
  warm (200 reads first), N random ranges of a size (or whole). Used for A/B and pprof attribution.
- Optional per-workload CPU profiles (`DF36_PROFDIR`, `DF36_PROF`).

**A/B:** incumbent = DF35 close `fc57e7b` with the same harness file; candidate = DF36 engine. Engine-only cells
alternate incumbent/candidate, 3 repetitions, medians. Screening used F15 dev families only; FROZEN.md rules then
applied once to the DF33 holdout panel.

**Limits:** one 4-vCPU / 15 GiB host, in-process client (client CPU is in every signed figure), simulated WAN,
no real provider, no power loss, OS page cache warm.
