# MA1936: Packed adjacent 24-bit posting offsets

One in-bounds little-endian word loads both offsets. Applies only
when the largest validated offset fits 24 bits; the final load
includes two explicit harmless padding bytes. No file-format change.

| Match/miss trace (8,192 probes) | Typed CPU ms | 24-bit CPU ms | Two-level CPU ms |
|---|---:|---:|---:|
| Uniform | 10.51 | 10.98 | 9.41 |
| Native Go SSA sketches | 16.93 | 17.21 | 17.04 |
| Clustered stress | 38.40 | 38.35 | 43.20 |

Eight rotated repeats. Typed/24-bit/two-level modes have identical
calls, returned bytes and answers on each lane. All 65,536 adjacent
pairs match, including the final sentinel and the 24-bit size fence.
Payload is 196,613 vs 262,148 bytes for typed, a 25% reduction.
Variation and a uniform penalty make it a retained experiment,
not a default. Defer until meaningful whole-query evidence.
