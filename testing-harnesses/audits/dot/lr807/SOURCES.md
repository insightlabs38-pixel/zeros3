# LR807 source-to-test map

- [AutoComp, SIGMOD 2025](https://www.cs.umd.edu/~abadi/papers/autocomp-sigmod.pdf),
  pp. 4, 6–7: estimates candidate benefit and work separately and ranks
  sub-table work under available resources. Its published compute price does
  not model disk or network I/O. Here count extra staging bytes separately
  from reclaim benefit, rather than equating cheap estimated rewrite bytes
  to peak disk space.
- [ArceKV, PVLDB vol. 19](https://www.vldb.org/pvldb/vol19/p958-liu.pdf),
  §§3.2–3.3, §5: calibrates modeled maintenance completion against actual
  foreground demand. Its LSM delay model is not transferred to ZeroS3;
  instead a forecast of raw pack construction is falsified against physical
  staging, without conflating allocated blocks, file bytes, or time.
- [ACOS, FAST 2026, corrected paper](https://www.usenix.org/system/files/fast26-baron-updated.pdf),
  §4: the coordinator prioritizes deleted bytes and compaction rewrites
  container files. This motivates comparing reclaim and rewrite pressure
  independently. Erasure-coding behavior and its overhead are not modeled.

Data: extracted byte slices from the existing fixed official curl 8.24.0
and libarchive 3.8.9 tar.gz artifacts; exact hashes in the native receipt.
Member packing, liveness, tiers and loose-copy density are controlled
fixture design, not authentic production request histories.
