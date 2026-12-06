# LR100 research inputs

- [Native Async/Coroutine Reads in RocksDB (maintainers, 2026)](https://rocksdb.org/blog/2026/08/24/native-coroutine-reads.html).
  The benchmarks and implementation separate caller concurrency, per-request
  batch width and storage queue depth. This experiment separates P2/P4
  from 4/12 simultaneous caller bursts; it does not emulate io_uring.
- [RocksDB MultiGet primary implementation notes](https://github.com/meta/rocksdb/blob/main/docs/components/read_flow/02_multiget.md).
  Grouping a batch by the physical SSTs is independent of the externally
  returned value order. Our grouping uses the native pack locator only
  as an advisory sorting hint; every read re-resolves and validates.
- [Cai et al., SoKV (FGCS, 2026)](https://www.sciencedirect.com/science/article/abs/pii/S0167739X25003772).
  Publisher search exposed the abstract and grouped-layout description;
  direct full-text open did not work. The transferable hypothesis is
  logical scan / physical value separation incurs scattered reads; we test
  a read-side reorder, not their persistent value grouping or GC.
- [Zhang et al., Cheetah (EuroSys 2025), full paper](https://www.cse.ust.hk/~kaichen/papers/cheetah-eurosys25.pdf).
  Its aggregation concerns placement/offset metadata and consistency for
  object PUT. We use it as a counterpoint for placement changes: no writes
  or authority boundary changes are needed to test read locality.
- [Lu et al., WiscKey (FAST 2016), full paper](https://files.usenix.org/s3fs-public/cdn/fast16-papers-lu.pdf).
  The separated-value scan prefetches independent reads to recover queue
  depth. Here we explicitly measure whether that tradeoff holds once many
  independent LIST clients already saturate the same machine.
