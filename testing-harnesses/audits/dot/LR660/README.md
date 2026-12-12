# LR660: bounded in-memory tag sectors for aligned cache slabs
Actual LR657 ext4 fixtures and same CRC32C tags. After reopen,
immutable read-replay adds a FIFO of 64 cached 4 KiB tag sectors
(256 KiB maximum). Data still read and checked on every access.

- Curl midpoint case: 2 tag-sector fetches over 12 × 22 reads.
- 512 sparse pages of one object: 13 tag-sector fetches over 6,144
  reads, warm median 1.16 ms→1.06 ms per 512 reads vs uncached slab.
- 128 one-page objects: 1,536 misses over 1,536 reads, and median
  0.32→0.60 ms; no physical gain either. Do not enable broadly.
- Zstd tiny case: one metadata fetch, but median noise dominated.

Same allocated file bytes as the uncached slab and exact reopen.
This is a read-only warmed test, not a concurrent writable cache.
A native cache must handle eviction, close and invalidation of
tag sectors before using this technique. No production change.

Run `go run cache-layout.go EXT4_SCRATCH ../LR649/native.log`.
