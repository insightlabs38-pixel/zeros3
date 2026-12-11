# LR450 primary sources and design transfer

- [RocksDB unified memory tracking, September 2025](https://rocksdb.org/blog/2025/09/24/unified-memory-tracking.html)
  charges additional table/index/memtable structures to a shared budget
  and trades that charge for actual block residency. Applied narrowly,
  wire+array accounting can change which existing entry survives even
  when the parser itself is faster. Use a factorial, not one combined patch.
- [Functional Decomposition of Storage Formats, CIDR 2025](https://vldb.org/cidrdb/papers/2025/p19-prammer.pdf),
  §4 decouples search-acceleration metadata from compressed data shape
  to avoid paying a permanent layout cost for one hot workload. Here
  the SHA/table metadata is needed for existing verification; only
  its process-local view changes. This supports no new side index format.
- [Sort-Enhanced Compression, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf)
  treats physical data/metadata layout and offline cost in static file
  systems. Reordering immutable ZeroS3 pack payloads would affect
  content identities and wider read patterns. Do not import it to
  fix a duplicate row representation in RAM.
- [CacheLink, 2026](https://www.mdpi.com/2079-9292/15/13/2751)
  evaluates storage-tier capacity and I/O on multi-device RocksDB
  block-cache placements. ZeroS3's tested lookup is verified stub
  metadata, not a second device tier or distributed RocksDB workload.
  Use the paper's separate capacity/I/O measurements as a control
  principle, not its throughput values as a prior.
