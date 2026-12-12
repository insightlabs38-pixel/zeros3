# MA2271: Phase-timed control for the sparse gate's populated holdout
Repeat the interleaved 1 KiB and populated 16 KiB SQLite histories from
MA2269 (same source digests) on the integrated DF82/DF83 pin. Sixteen balanced
rotations with two identical stock labels, forced small tiles and the
adaptive gate. Exact baseline read counts/bytes and all 128 native
catalog/run artifacts and reads remained unchanged. Source reads/hashing,
complete sketch-kernel elapsed and the adaptive probe were instrumented
separately.

| Lane | Identical stock B/A whole CPU | Adaptive whole CPU vs stock A / B | Adaptive sketch kernel elapsed vs A / B | Probe elapsed/apply |
|--|--:|--:|--:|--:|
| Interleaved 1 KiB | 1.033× | 0.867× / 0.858× | 0.791× / 0.766× | 5.7 µs |
| Populated 16 KiB | 1.033× | 0.986× / 0.962× | 0.978× / 0.993× | 4.7 µs |

Adaptive selected 13/18 source buffers on mixed data and zero on the
populated control. The earlier ~8–11% populated loss did not repeat;
the timed gate itself is far too short to explain that prior whole result.
No general dense-data speedup claimed. Forced tiling is faster for some
interleaved input slices, but adaptive retains safety against unnecessary
per-tile work when there is no worthwhile zero region. MA2275 qualifies
the guarded path without runtime flags or output changes.
