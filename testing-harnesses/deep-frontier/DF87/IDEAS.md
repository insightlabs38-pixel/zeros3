# DF87 ideas (future work only)

- **Batched chunk-pass reads.** At 120k small objects, checkChunksProven makes one pread per record (about
  a third of deep-verify CPU). One read per run of adjacent records would cut syscalls, but it would read a
  record up to a block before its check. TestP3_DeepVerifyFindsCorruptionDuringScan injects damage between
  checks and requires the record to be read at its own check. A batched form needs a new
  fault-injection contract, so it stays out.
- **Physically sorted issue for remote whole passes.** Under a cache smaller than the pack, the planned
  prefetch posts page runs from many regions: 228 GETs vs 190 for the incumbent, with fewer bytes.
  Reordering each window's reads by (pack, offset), ZFS-style sorted issue, while keeping lockstep use order
  could merge runs.
- **Dependency-ordered body proofs.** Bodies are visited by first base only. A DAG order over shared base
  windows (all dependents of a window while it is hot) could let the pool shrink below 32 MiB without
  extra reads.
- **Reachability allocations.** At 120k objects the scan allocates about 6.5 KB per manifest (790 MB) and
  dominates deep verify. A columnar manifest summary (sums, ends, total) without per-manifest maps would
  scale with metadata bytes.
- **Adaptive pool budget.** The body pool and the whole-pass keep budget are fixed fractions of
  verifyWholeReuseBudget. Measured plan peaks are 2-12 MB, so sizing the pool from the plan (or from hit
  rate) would return memory on stores with little sharing.
