# MA1804: projected reread of a pack's dead index rows

DF79 test-only: reread actual sealed packs of 4,096 and 32,768 records, preserving structural validation, index checksum, exact duplicate digest check, and footer/name identity. The candidate stores all digests for exact duplicate verification but retains full logical length only for rows needed by later pin handling. No pin is considered or changed before the full index succeeds. Five rotated pairs of seven inner reads per lane, exact dead order and lengths in all 420 checks.

| Records / dead share | Original alloc/op | Projected alloc/op | Original → projected time |
|---|---:|---:|---:|
| 4,096 / 5% | 469,296 B | 379,168 B | 382→352 µs |
| 32,768 / 5% | 2,393,256 B | 1,685,912 B | 2.32→2.22 ms |
| 32,768 / 50% | 2,393,256 B | 2,816,408 B | 2.55→2.45 ms |
| 32,768 / 95% | 2,393,256 B | 4,266,392 B | 1.95→2.18 ms |

Sparse cases reduce temporary bytes; dense cases regress due to the extra growing side list. Do not enable indiscriminately. MA1805 tests complete native maintenance before narrowing to a large sparse guard.

Reproduce on disposable pinned source with `generate.py`, gofmt and the root test: `go test -short -v -count=1 -run '^TestMA1804CompactCondemnProjection$'`.
