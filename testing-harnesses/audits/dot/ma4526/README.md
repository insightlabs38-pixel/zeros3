# MA4526: large scan-kernel speedup is not a reliable signed-request speedup
Put the same two real 617-field files in fresh native stores, publish matching flat concat roots, warm a 16 MiB recipe cache, then time 384 exactly checked signed headers. Candidate is bracketed by stock A/B in five trials. Source and signed/native counters remain asserted.

| Arm | Median wall per batch | Median process CPU |
|---|---:|---:|
| Stock A | 184.2 ms | 208.4 ms |
| Sparse offsets | 183.1 ms | 207.3 ms |
| Stock B | 195.5 ms | 222.1 ms |

Candidate beat both controls in three rounds and lost to both in two, for both wall and CPU. The stock spread is larger than the candidate-versus-stock-A median change. Do not promote the microbenchmark as a broad serving speed claim. Retain the separately sealed patch for large metadata scan budget discussions; do not alter defaults based on these timings.
