# MA1949: Preserve the plan-cache digest without retaining its full preimage

Every candidate for one B7 target normally shares its immutable
discount vector. Encode it once and reuse those same bytes in
each serialized candidate. The experimental streaming arm retains
the original cache domain, kind, total length prefix and byte
order. Nonaliased vectors fall back to stock.

| Controlled key fixture | Stock CPU ms | Exact presize CPU ms | Stream CPU ms | Stock / presize / stream allocated MB |
|---|---:|---:|---:|---:|
| 4,096 small keys, 4 candidates | 13.33 | 6.68 | 11.67 | 13.63 / 6.10 / 18.55 |
| 1,024 mid keys, 12 candidates | 144.67 | 42.66 | 31.92 | 158.07 / 47.48 / 9.70 |
| 256 wide keys, 28 candidates | 725.89 | 173.56 | 126.75 | 830.15 / 169.68 / 11.34 |

Six rotated repeats, exact SHA on every key. Input uses controlled
region-sized bitmaps, integer extrema and an unequal-vector
fallback; these are isolated key-building results, not whole
planner timings. Stream large preimages, not small ones. A
qualified version needs actual cache reuse across executables,
not just identical key computation in a fixture.
