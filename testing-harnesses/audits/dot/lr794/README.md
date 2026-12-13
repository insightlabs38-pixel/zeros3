# LR794: align real verification streams without changing eviction

Two ordered verification streams may be interleaved, but no chunk can
move within either stream. The experiment aligns matching digest
positions by stored-record weight, then runs the *exact incumbent*
byte-budget policy on the resulting order. Actual ZeroS3 ingests full
uncompressed CMake/curl archives assembled into controlled variants,
then verifies every member's original digest at 64 MiB.

| Shape at 64 MiB | Stock → aligned reads | Stored-byte estimate (MB) | Peak kept (MB) |
|---|---:|---:|---:|
| Two rotated blocks | 1,921 → 1,385 | 261.26 → 181.60 | 67.11 → 67.11 |
| Three rotated blocks in two streams | 1,464 → 1,464 | 190.61 → 190.61 | 55.25 → 30.45 |
| Identical order control | 1,248 → 1,248 | 164.14 → 164.14 | 4.43 → 4.43 |
| Prefix shift | 1,462 → 1,462 | 190.37 → 190.37 | 29.23 → 4.43 |

This is about the read schedule, not disk traffic, network requests,
throughput, or persisted storage. Nonpacked records use logical bytes
as a proxy. The positive two-rotation case used a dense 1.73 million
cell solver (~13.9 MB for the table). Keep this experimental: check the
lower-memory [sparse solver](../lr795/README.md) and actual scheduling
costs before selecting any production path.

The focused test passed all four real-data shapes. The two-rotation
and aligned-control cases also passed the race detector.
