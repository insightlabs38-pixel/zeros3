# LR103 primary reading

- [Zhan et al., Rearchitecting Buffered I/O in the Era of High-Bandwidth SSDs (FAST 2026), full paper](https://www.usenix.org/system/files/fast26-zhan.pdf).
  Its target is mostly buffered writes. It separates kernel page caching
  from application-level work, so the local warm-read benchmark here
  keeps the page cache and changes only the application buffer.
- [RocksDB MultiGet read-flow notes, maintainers](https://github.com/meta/rocksdb/blob/main/docs/components/read_flow/02_multiget.md).
  Its bounded scratch and result limits motivate explicitly distinguishing
  borrower lifetime, bounded storage, and returned payload ownership.
- [RocksDB native async reads, maintainers (2026)](https://rocksdb.org/blog/2026/08/24/native-coroutine-reads.html).
  Reader lifetime and asynchronous parallelism are separate. We keep this
  exact loose path serial and never lend scratch to another request.
- [Go os package reference](https://pkg.go.dev/os#ReadFile).
  ReadFile consumes the whole file and normalizes terminal EOF. The new
  candidate reads one lookahead byte, preserves the whole file when a hint
  is wrong, and still routes all successful bytes through digest verification.
