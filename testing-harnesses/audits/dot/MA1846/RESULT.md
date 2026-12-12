# MA1845–MA1846: Group only hash buckets proven to hold identical windows

A hybrid avoids a second full exact-window lookup table. At index build,
classify a bucket as mixed the first time two distinct byte windows share
its rolling hash. In an ordinary homogeneous bucket, one exact byte
comparison and one bitmap claim cover all identical positions. In a
mixed bucket, compare and mark each position separately. The test shrinks
only the lookup hash space on two bona fide fixtures to validate that
fallback. All 90 helper decisions and coverage bitmaps agreed, including
missing windows, record joints, and mixed buckets; no digest was trusted
as evidence of equality.

Native hot preset consolidation, 24 runs from identical sealed copies,
compared bitmap/full, a second exact table and the hybrid, alongside
the incumbent. All 600 transported records, retained payload digests,
output sizes and 72 signed whole reads were exact within each fixture.

| Fixture / prototype | Allocated | Median elapsed time |
|---|---:|---:|
| Stock, incumbent / bitmap | 32.53 / 10.02 MB | 27.87 / 21.80 ms |
| Stock, exact table / hybrid | 10.26 / 12.20 MB | 22.41 / 20.01 ms |
| Go source, incumbent / bitmap | 157.30 / 10.53 MB | 87.46 / 34.16 ms |
| Go source, exact table / hybrid | 11.06 / 12.67 MB | 33.07 / 22.48 ms |

The hybrid favors CPU on the Go-source fixture at about 20% extra
allocation over bitmap. Cumulative allocation remains much lower than
incumbent; do not claim it beats bitmap on all dimensions. The
underlying fixtures differ from MA1840, so compare within this panel.
Cold qualification is separate.

Reproduce with MA1837's two prototype generators, the adjacent hybrid
generator, launcher and tests, and the LR596 Go source corpus.
