# MA513 complete: count the direct component copy opportunity

600 exact reads (5 authentic DuckDB HAR files × 3 lengths × 40 seeded physical offsets), checking reconstructed and requested bytes and independently SHA-256 checking every returned component. Actual native Parquet representations, on MA493. All observed component reads used direct verified CAS in this normal local workload. No virtual, memory-hook or repair case occurred; eligibility does not generalize to them.

| Range | Per-file median potential copy bytes | Per-file p95 potential copy bytes |
|---|---:|---:|
| 1 KiB | 10,328–11,097 | 20,715–21,254 |
| 4 KiB | 11,895–17,896 | 23,104–26,275 |
| 64 KiB | 94,885–128,445 | 100,136–163,473 |

These are lengths handed out by the ordinary getter, not experimentally saved allocations or time. A short-only ownership proposal uses this just to size its upper bound; the 64 KiB lane is deliberately kept unchanged by that proposal. Fixtures and hashes are in [MA492](../MA492/PLAN.md). Install the .go.txt harness as a root _test.go file in a disposable native copy, point MA492_DATA at those fixtures, and run go test -run '^TestMA513DirectComponentCensus$' -v -count=1. Raw receipts include counts per file, range, and source class.
