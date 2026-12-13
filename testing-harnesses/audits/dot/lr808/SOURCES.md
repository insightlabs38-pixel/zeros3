# LR808: optional compression and foreground load

- [HATS, FAST 2026](https://www.usenix.org/system/files/fast26-ren.pdf),
  §§4.2–4.4 and §5: co-schedules foreground work and background compaction
  and reduces allowed background throughput on busy replicas. The
  multi-replica feature does not translate to a single-process store;
  only the resource-budget idea is tested.
- [S-RocksDB, PVLDB 2026](https://www.vldb.org/pvldb/vol19/p3202-shin.pdf),
  §§3–5: estimates capacity as it changes and prevents unsafe exploration
  near pressure boundaries. ZeroS3 does not throttle request admission,
  add learning, or weaken urgent reclaim. Compare one extra optional
  worker only under light measured demand, with saturation still serial.
- [AutoComp, SIGMOD 2025](https://www.cs.umd.edu/~abadi/papers/autocomp-sigmod.pdf),
  §4: background work under finite resource budgets is useful only when
  it earns a measured benefit. Track actual compressed-output bytes,
  completion time and overlapping foreground tails, not just encode
  worker utilization.
