# MA403: build the sorted region index in its final arrays

Fill the final parallel arrays, reuse directory offsets as scatter cursors, then restore the offsets. Small buckets use stable insertion; a skewed bucket can use a bounded 64-bit suffix/ordinal buffer when both fields fit. Otherwise use in-place comparison sort. Repeated hashes retain exact ascending node order, including skewed, reversed-row and uniform fixtures.

| Postings | Shape | Baseline build | Candidate build | Baseline → candidate B/op |
|---:|---|---:|---:|---:|
| 20,000 | uniform | 0.53 ms | 0.31 ms | 647,369 → 286,913 |
| 20,000 | skew | 2.83 ms | 0.99 ms | 647,360 → 409,792 |
| 1,000,000 | uniform | 41.89 ms | 26.82 ms | 30,122,176 → 13,066,432 |
| 1,000,000 | skew | 141.71 ms | 126.41 ms | 30,122,176 → 13,066,480 |

Scratch-free sorting alone was slower on the 20k skew lane (2.11 → 3.68 ms), hence bounded packed keys. Do not equate constructor throughput with overall planning throughput. Scope: closed-DF48 MA395 newRSIndex and postings. See MA411 for the generated identity and verification. Reproduce from the selected overlay, copy the tests, and run: go test -run '^TestMA403' -bench '^BenchmarkMA403' -count=3 -benchtime=150ms.
