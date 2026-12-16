# LR982: exact head keys, not fewer hash bits

A 4 MiB advertised window makes the current model allocate 4,194,304
head slots (16 MiB); a short frame can visit far fewer source positions.
The hash width affects collision-chain traversal and therefore must not
change for bit-exact replay. On the official Zstd frames in
[MA4144](../ma4144/PLAN.md), count all potential four-byte positions
with the engine's original multiplicative 22-bit hash. Actual match
model visits are a subset when active, not measured here.

| Decoded prefix | cURL distinct keys max | nginx distinct keys max | Safely sized exact-key table |
|---|---:|---:|---:|
| 4 KiB | 1,548 | 1,737 | 64 KiB |
| 96 KiB | 9,498 | 13,922 | 2 MiB |
| 384 KiB | 42,989 | 27,518 | 8 MiB |

These are occupancy and table geometry, not measured allocation or CPU.
Power-of-two capacity reserves at least twice every possible inserted
position; each entry stores the full hash key and latest position.
Collisions in table placement cannot merge semantically distinct keys.
Do not infer that the history/ring gets smaller from this table alone.
[MA4146](../ma4146/PLAN.md) holds hash width and ring geometry fixed while
comparing dense, exact-key open-addressing and Go maps against official
real frame and explicit/no-model controls.

The same six streams drove 991,214 exact head updates against an
independent full-key dictionary. Every retrieved previous position
matched. The 96 KiB controls needed more than the first table probe
on 4.45% (cURL) and 6.47% (nginx) of updates, with maximum six probes.
The tiny streams needed extra probes more often (19.2% and 24.9%),
though no update exceeded 18 probes. Probe counts are not timings;
a dense array still has one direct lookup, and the native comparison
must decide whether real allocation pressure outweighs the lookups.
