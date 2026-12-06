# LR97 primary sources

- [StreamCache, USENIX ATC 2024](https://www.usenix.org/conference/atc24/presentation/li-zhiyue)
  ([paper](https://www.usenix.org/system/files/atc24-li-zhiyue.pdf)).
  Scanning traffic and page reclaim can interfere with a concurrent
  foreground path even with read-ahead. Count bytes and peer latency
  separately; our warm page-cache proof measures CPU/scheduling,
  not their XFS scan mechanism or background writeback claims.
- [F2FSJ, OSDI 2025](https://www.usenix.org/conference/osdi25/presentation/cui).
  Separate control/data work, and examine delays around epochs and
  checkpoint work. Do not transfer its recovery format or bypass
  namespace proof; the experiments only schedule exact checks.
- [GCR, FAST 2026](https://www.usenix.org/conference/fast26/presentation/zeng).
  Its checkpoint/control and data separation motivates considering
  the digest stream and validators as resource consumers that can
  overlap under a bounded queue. Transfer no GPU or incremental
  verification results.
- [HARE, FAST 2026](https://www.usenix.org/conference/fast26/presentation/ye)
  ([paper](https://www.usenix.org/system/files/fast26-ye.pdf)).
  Cache demand, CPU and I/O limits cannot be optimized independently.
  Compare smaller per-proof slots, a global policy, and tail impact
  with the same native input bytes and full proofs.
- [DuckDB WAL replay primary implementation](https://github.com/duckdb/duckdb/blob/main/src/storage/wal_replay.cpp).
  Separate bounds and checksums from materialization, and honor
  complete verification before adopting. Marker/version behavior
  from DuckDB is not transplanted into ZeroS3.
- [DuckDB asynchronous I/O engineering notes, July 2026](https://duckdb.org/2026/07/31/asynchronous-io).
  Reads ahead until the queue/memory budget fills, then lets scan
  workers switch tasks. This motivates testing queue depth separately
  from number of tasks; here the reads are mostly cache hits.
- [SafeLoad (VLDB 2026 author preprint)](https://arxiv.org/abs/2601.01888).
  Admission avoids overloading shared resources when the cost can be
  recognized. Our controlled admission is a simple bounded policy,
  not a prediction model or inference from their warehouse results.
- [Narwhal (PVLDB, September 2026)](https://doi.org/10.14778/3827998.3828046).
  Explicit resource isolation and pressure bounds are preferable
  to assuming cache allocation or CPU count scales freely. Our
  process-local comparison does not use remote memory or RDMA.
