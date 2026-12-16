# LR1038: compact the derived offset table, not the authenticated mapping

[Zhao et al., RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf),
§§1, 3–5, indexes logical-to-physical **ranges** to avoid redundant
per-block keys, with overlap and fragmentation handling for mutable
writes. [Wang et al., CoFS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/wang-li)
instead exploits an immutable object population to build compact dense
metadata. The transferable distinction is mutability, not their
headline speedups. A ZeroS3 virtual component already has authenticated
digest/length ref records; these identities must not be collapsed.
Its validated, immutable cumulative **offset table** is derived only.

Exact differential model: 3,419,552 modeled address checks including
every chunk boundary and neighbors, mixed and regular lengths, and
descriptors past 4 GiB. Packing two 32-bit absolute offsets into one
64-bit word uses 32,776 vs 65,544 bytes at 8,192 refs with an in-range
component. It needs no extra slice header or lookup scan and falls back
when the final endpoint does not fit. A stride-16 checkpoint is only
4,104 bytes there, but lookup scans up to 16 real lengths (mean about
8.5) and ordinary prefetch also needs repeated starts. Keep that
alternative distinct.

These are derived-index bytes, not cache hit rates or physical pack
bytes. The ref array itself is unchanged; for an 8,192-row 36-byte
ref layout dense table + refs is about 360 KB vs 328 KB packed,
before object/header overhead. A native test should preserve serialized
descriptor bytes, logical identity, piece requests, read-ahead,
exact chunk-boundary and >4GiB seeks; measure actual cache residence
and end-to-end CPU before promoting. Don't apply RASK's reported
overlap/compaction gains to this immutable path.
