# MA3247: Reuse ordered part-number scratch across small sessions

Above the qualified single-decode marking path, reuse one
per-scan sorted integer slice for sessions with at most 1,024
part IDs. Larger sessions take the existing path and do not
grow the reusable scratch. Numerical traversal and observed
callback order remain unchanged.

| Sessions × slots | Allocations per scan, baseline → candidate | Bytes, baseline → candidate |
| --- | ---: | ---: |
| 128 × 0 | 820 → 433 | 164 → 156 KB |
| 2,048 × 1 | 14,535 → 6,340 | 2.38 → 2.23 MB |
| 1,024 × 8 | 10,431 → 3,259 | 1.28 → 1.09 MB |
| 256 × 34 | 4,022 → 1,459 | 831 → 554 KB |
| 1 × 10,000 | 224 → 221 | 723 → 723 KB |

Three runs per arm with duplicate stock. A mixed workload with
512 small sessions and a 2,100-slot outlier used about 13% fewer
allocated bytes but did not improve elapsed time. This is an
allocation result, not a broad native latency recommendation.

Four normal and four race rows matched full tables and malformed
diagnostics with and without observers. For non-observed scans
only, the verifier normalizes the existing nondeterministic order
between different upload sessions while preserving per-session
diagnostic order. The observed trace is compared unmodified.
Fixtures create real upload IDs and seed typed slots from real
payload refs. No durable policy change. Run `bash ma3247/run.sh`.
