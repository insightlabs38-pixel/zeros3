# LR962: bounded merge without trading descriptors for rewrites

[CrocSort (PVLDB 2026), §3–4](https://www.vldb.org/pvldb/vol19/p2978-otaki.pdf)
connects merge fan-in, cursor buffers and extra I/O. ZeroS3's
merge is serial and uses an explicit stable sequence tie-breaker,
so parallel range splitters and sort stability results do not
transfer directly. [DuckDB's 2025 sort redesign](https://duckdb.org/2025/09/24/sorting-again)
supports spillable pages and streams its k-way output; ZeroS3
already streams its merge, so repeating that design is unnecessary.
[Virtual-Memory Powersort (ESA 2026)](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.ESA.2026.14)
separates logical runs from physical placement; independently,
one temporary container can expose existing runs as bounded
sections without adding another merge step.
[WiscSort (PVLDB 2023), §3](https://research.cs.wisc.edu/adsl/Publications/wiscsort-vldb23.pdf)
separates keys from payload on byte-addressable storage. For
ZeroS3's small records, even an added 8-byte offset reverses
its logical I/O benefit. On wide records it can win in bytes,
but reads become random across the input footprint on block
storage. Do not substitute its PMEM timing for ext4 validation.

Exact modeled cases at the owner spool limits: 32 MiB pre-spill
accounted capacity, at most 2,097,152 records and 256 MiB payload.
The first run can be larger than 4,096 rows; later ones cannot.
All byte counts below are traffic geometry, not I/O telemetry.

| Payload size | Runs | Direct first run avoids read+write | Merge input buffers | Extra traffic with 64-way budget |
|---:|---:|---:|---:|---:|
| 6 B | 362 | 7.46 MB | 1.48 MB | 89.15 MB |
| 96 B | 457 | 44.74 MB | 1.87 MB | 411.96 MB |
| 512 B | 115 | 61.36 MB | 0.47 MB | 228.09 MB |
| 4 KiB | 16 | 66.33 MB | 0.066 MB | 0 |

The added-merge column uses shortest-first merging until the
last 64-way merge, counts intermediate read+write bytes only,
and is optimistic about buffering/metadata. A single file with
one exact section per run removes the modeled per-run descriptor
requirement without the rewrite, but leaves the full merge buffer
sum and may change filesystem read-ahead. MA4006 tests direct
first-run emission; MA4008 should independently test packed runs,
same bytes, same stable comparator, section boundaries, normal
and race, and compare elapsed and file counts. No new format or
default recommendation from this geometry.
