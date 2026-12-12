# MA1814: isolate allocation costs in the raw carry workspace

Three rotating repetitions of four modes on the actual 32,768-record repack fixture: incumbent; bounded per-tier reservation of required candidates and seen digests; reuse required storage after checking outside copies and pre-size verification records by the exact remaining count; both. Separate from descriptor reuse and batch-view changes. All 72 signed reads after reopen and replacement totals match across arms.

| Dead share | Incumbent | Reserve | Reuse/filter | Both |
|---|---:|---:|---:|---:|
| 5% | 106.47 MB | 97.58 MB | 90.64 MB | 81.75 MB |
| 50% | 57.48 MB | 53.35 MB | 50.23 MB | 46.09 MB |

Combined allocated byte reductions ~23% and ~20%; total allocation counts change little because the gain is larger slice/map growth, not elimination of per-record I/O. Timing remains variable. Follow up on many packs and outside copies before choosing the clean implementation.

Reproduce with this generator on disposable pinned DF79, gofmt, add this root test and run `go test -short -v -count=1 -run '^TestMA1814CarryWorkspaceAllocation$'` using ext4 **GOTMPDIR**.
