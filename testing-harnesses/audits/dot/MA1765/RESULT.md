# MA1765: profile full storage reports before changing a second reader

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Two 1,024-record native fixtures, grouped and mixed legacy/grouped, with 205 actual orphan authorities after history expiry. Profile 400 successive full `stats` reports per fixture in a quiescent scratch store; periodic exact-report oracles passed. This is not the `authority status` CLI accelerated by MA1762.

| Fixture | Elapsed with profiler, per report | `authorityStorage` cumulative CPU samples | `reachabilityScanOpts` cumulative CPU samples | Total process CPU samples |
|---|---:|---:|---:|---:|
| Grouped | 8.78 ms | 1.48 s | 1.50 s | 4.10 s |
| Mixed | 14.51 ms | 2.90 s | 2.23 s | 6.44 s |

`authLoad` crosses both paths (0.77 s cumulative in grouped; 1.98 s mixed), and low-level syscall work was substantial. Cumulative profile rows are nested and must not be added. The profile points to testing exact reuse of observed body records and avoiding digest conversion during physical accounting. It does not establish a concurrent-report memo, a disk-I/O saving, or a timing without profiling overhead.

No engine change. Add the Go test to the pinned root package, run it serially with `../raw/` writable, then use `go tool pprof -top -cum` on the matching test binary and generated grouped/mixed profiles. Text profile summaries are preserved alongside the native receipt.
