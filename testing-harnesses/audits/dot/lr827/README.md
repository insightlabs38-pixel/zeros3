# LR827 · Budget the extra read pass before bounding legacy heap

[BucketLSM, CCGrid 2026](https://discos.sogang.ac.kr/file/2026/intl_conf/CCGRID_2026_J_Park.pdf)
reduces how much state a compaction needs to handle at once.
[RocksDB's 2026 FIFO KV-ratio compaction](https://rocksdb.org/blog/2026/06/20/fifo-kv-ratio-compaction.html)
gates extra work on a specific measured workload shape.
Here the useful transfer is selecting a bounded path only when the
existing frame vector is material. Neither system's compaction
policy or disk format is a candidate for ZeroS3.

Compare the actual pin encoding and one owning frame/slice header
per record to a hypothetical per-file descriptor (32-byte object
key, 32-byte serialized hash, 8-byte length) plus two 1 MiB
batches. The descriptor route would reread and hash verified bytes
before appending each batch. Two-pass appends are not implemented.

| 4,096 records | Owned frame-vector estimate | Descriptor + batches | Additional bytes returned / file opens |
|---|---:|---:|---:|
| One piece each | 0.47 MiB | 2.28 MiB | 0.32 MiB / 4,096 |
| 97 pieces each | 13.22 MiB | 2.28 MiB | 13.07 MiB / 4,096 |

This omits allocator rounding, group index state, GC timing,
directory work and the OS page cache. It is not peak heap or
physical traffic. Do not add a second pass for the small-record
geometry. Wait for MA2954's live-heap samples before targeting
large-frame migration. A candidate must preserve upfront validation,
the same checked bytes on reread, durable-before-unlink ordering,
and ordinary/abrupt restart behavior.
Replay: `node lr827/heap-budget.js`.
