# LR87: bounded per-worker pack descriptors

**Transfer question:** What locality merits spending two or four on-disk pack descriptors per worker, without reordering maintenance or changing hash checks?

- [Fjall 3.0 release report](https://fjall-rs.github.io/post/fjall-3/) finds repeat blob-file opens material enough to introduce a global descriptor table and reports a speedup on its benchmark. It is the closest mechanism, but the ZeroS3 candidate is private to one worker and does not share descriptors between workers.
- [RocksDB's tuning guide](https://github.com/meta/rocksdb/wiki/RocksDB-Tuning-Guide/b7d669f81090c3fa46a85f5c15a804ef5fb50cce) explicitly documents table-cache eviction when a file-descriptor limit is exceeded. A file descriptor budget is different from page/cache byte residency; transient opens and concurrent windows still count.
- [SR-Gadgets, 2026 preprint](https://arxiv.org/html/2609.30468v1) distinguishes one-off pollution from recurring scans and abrupt miss-ratio cliffs. The small replay therefore separates alternating packs, phased hot sets and interrupted scans, and reports each capacity rather than averaging them.
- [Direct-access cloud OLAP cache comparison, 2026 preprint](https://arxiv.org/html/2611.33977v1) distinguishes request, byte and latency objectives, and shows that zero-reuse filtering and recency can matter in different regimes. LR87 measures opens, not page-cache hit rate or remote bytes; it avoids a size-weighted eviction score.
- [StreamCache, ATC 2024](https://www.usenix.org/system/files/atc24-li-zhiyue.pdf) tracks I/O streams per file and exploits runs rather than treating all references as unrelated. The ZeroS3 analogy is a grouped pack stream; a one-slot baseline can already be optimal for that case.
- [S3-FIFO, SOSP 2023](https://pdl.cmu.edu/PDL-FTP/Storage/FIFOqueues-SOSP23_abs.shtml) uses small probation before stronger protection. The Python history variant is a deliberately smaller analogy, not S3-FIFO. [SIEVE, NSDI 2024](https://www.usenix.org/system/files/nsdi24spring_prepub_zhang-yazhuo.pdf) motivates a small-cost FIFO-family comparator; plain FIFO in this lab is not SIEVE.

No paper's application throughput numbers transfer to this engine. Compare ordinary native proof, ordinary repack and handle closure before considering an engine default.
