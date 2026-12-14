# MA2992 · Calibrate the order guard on partial manifest fragmentation

The strict guard avoided clustered overhead and chose the
large interleaved win, but missed the 25% fragmented case
where forced offset ordering cut actual pack opens. Compare
the strict one-third miss threshold to a relaxed one-fifth
threshold, plus stock and A/A, on clustered, 10%, 25% and
100% interleave. Keep the first-pass minimum sample size,
locality-only hint semantics, and the no-disk-locator/remote
guard. Require signed equality and measured open/timing
trade-offs, not merely more decisions to reorder.
