# MA978: SQLite constructor batch size is workload-selective

72 native sqliteEncode arms over two actual SQLite DBs and a bounded small test control. All three arms emitted the same ordered page/node/recipe proof and read exactly the same input bytes in the two source routes. Calls below are at the ReaderAt boundary, not filesystem calls. This excludes publication/packing code.

| Fixture | Small | Route | Window | Reader calls | CPU ratio | Wall ratio | Median allocated bytes |
|---|---|---|---:|---:|---:|---:|---:|
| dense-512 | false | file | 64 KiB | 29909 → 235 | 0.778 | 0.763 | 40,464 → 106,000 |
| dense-512 | false | file | 256 KiB | 29909 → 60 | 0.792 | 0.799 | 40,464 → 302,608 |
| dense-512 | false | manifest | 64 KiB | 29909 → 235 | 0.885 | 0.864 | 4,271,352 → 2,239,480 |
| dense-512 | false | manifest | 256 KiB | 29909 → 60 | 0.952 | 0.941 | 4,271,352 → 2,436,344 |
| overflow-4096 | false | file | 64 KiB | 1964 → 124 | 1.028 | 1.017 | 13,328 → 78,864 |
| overflow-4096 | false | file | 256 KiB | 1964 → 32 | 1.073 | 1.090 | 13,328 → 275,472 |
| overflow-4096 | false | manifest | 64 KiB | 1964 → 124 | 0.872 | 0.872 | 2,135,816 → 4,298,232 |
| overflow-4096 | false | manifest | 256 KiB | 1964 → 32 | 0.971 | 0.975 | 2,135,816 → 2,397,688 |
| overflow-4096 | true | file | 64 KiB | 18 → 18 | 0.818 | 0.943 | 5,800 → 5,800 |
| overflow-4096 | true | file | 256 KiB | 18 → 18 | 0.808 | 0.810 | 5,800 → 5,800 |
| overflow-4096 | true | manifest | 64 KiB | 18 → 18 | 1.217 | 1.045 | 8,088 → 8,088 |
| overflow-4096 | true | manifest | 256 KiB | 18 → 18 | 0.916 | 0.933 | 8,088 → 8,088 |

64 KiB batches are useful on the dense 512-byte case: 29,909 → 235 calls and lower CPU on file and manifest routes. The 4 KiB-page case does not give stable file CPU value; its manifest route may trade allocations for latency. Broad batching is not recommended. Retest a guarded small-page variant on independent inputs and the newer integrated baseline before selecting anything.
