# MA1803: actual online bounded selection versus the original sort

MA1799 read-only planner ablation on 192 native packs, 188 eligible after holds. Seven alternating pairs with 250 calls per arm, same marked live set. Times include native usage inventory, eligibility, sorting, hard-defer metrics, and local space-floor checks, but exclude the reachability mark and any application. Every selected row and report field matches.

| Source cap | Baseline median | Bounded median | Allocated bytes per call |
|---|---:|---:|---:|
| 8 | 154.5 µs | 114.0 µs | 131,968 → 133,592 |
| 32 (standard-sort fallback) | 168.5 µs | 157.8 µs | 134,144 → 134,144 |

The fallback executes the same sorting algorithm; its timing gap measures host/sample variance. A cap of 8 is the normal default for online candidate count, but the path only applies to a materially longer candidate list and does not affect source-byte mode. ~26% in this whole **selection** lane, not in overall online maintenance.

Reproduce with MA1797 then MA1799 generators on pinned disposable source; gofmt; add root test and run `go test -short -v -count=1 -run '^TestMA1803BoundedMaintenanceProfile$'` on Linux.
