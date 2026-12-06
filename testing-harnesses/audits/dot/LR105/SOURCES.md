# Primary sources

- [Shawger et al., XLL (NSDI 2026), full paper](https://www.usenix.org/system/files/nsdi26-shawger.pdf).
  Sharing bytes between durable layers needs an explicit lifetime model.
  The projected LR104 dictionary window should not be assumed to fit
  within a native J2 durable group before measuring widths.
- [RocksDB WAL implementation notes, maintainers](https://github.com/facebook/rocksdb/wiki/Write-Ahead-Log-%28WAL%29).
  Record framing and compressed log handling keep recovery separate
  from a throughput batching heuristic. Our test observes existing,
  checksum-verified native groups without altering their format.
- [PostgreSQL Write Ahead Log, official documentation](https://www.postgresql.org/docs/17/runtime-config-wal.html).
  WAL images can be compressed using a case-specific balance of writes
  and redo CPU. These multipart recipes aren't page images; the useful
  transferable principle is to compare payload bytes and decoder cost.
