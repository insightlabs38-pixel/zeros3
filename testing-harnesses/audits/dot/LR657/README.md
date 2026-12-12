# LR657: align sparse cache data and keep tags in the same file
Native ext4, stock 16,384-byte pages + 8-byte CRC32C/index tag stride
versus separate tag file, an aligned tag prefix, or aligned 512-page
slabs with one tag block after each slab. The slab needs one descriptor
and fixed offsets without the remote object's size. Tags separated
from data still require a second positional read. All 60 arms decoded
every payload and tag exactly after syncing, closing and reopening.

| Workload | Stock allocated | Aligned slab allocated |
| --- | ---: | ---: |
| curl pack-member midpoints | 458,752 B | 376,832 B |
| zstd pack-member midpoints | 270,336 B | 221,184 B |
| 512 sparse pages in one file | 10,493,952 B | 8,450,048 B |
| 512 contiguous pages | 8,392,704 B | 8,392,704 B |
| 128 separate one-page objects | 2,621,440 B | 2,621,440 B |

Sparse saves 18–19% of this cache file storage, not total engine
storage. Curl/zstd access midpoints constructed from LR649 member
intervals (not a real request trace). Separate and same-file storage
matched results. Sparse synthetic CRC-only warm median 1,045→1,246 µs
for 512 reads, with write direction reversed; not an end-to-end S3
or drive IO performance claim. No default or cache format changed.

[CoFS (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/wang-li)
uses sparse host files to cache fine-grained image data.
[FS-PI (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/gupta)
studies the integrity-metadata locality tradeoff at a different layer.
This keeps the same application checksum; it does not port either.

Run `go run cache-layout.go EXT4_SCRATCH ../LR649/native.log`.
