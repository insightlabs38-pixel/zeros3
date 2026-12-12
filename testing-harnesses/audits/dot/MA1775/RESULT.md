# MA1775: test the three storage-stats changes together

Pinned DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. One native mixed store with 16 wide binary compiler-tar revisions and 768 grouped authority pins. Five rotated arms: stock routes, only the wide-manifest view, only binary authority-component accounting, only guarded flat directory aggregation, and all three. Nine interleaved rounds. All 45 whole reports matched exactly.

| Arm | Elapsed ms | Allocated bytes | Allocation count |
|---|---:|---:|---:|
| Stock routes | 23.47 | 7,950,880 | 53,376 |
| Wide manifest view | 20.94 | 7,844,120 | 53,337 |
| Binary authority arithmetic | 22.51 | 7,829,560 | 51,045 |
| Guarded flat accounting | 20.30 | 7,630,480 | 51,040 |
| All three | 22.04 | 7,402,672 | 48,687 |

The bundle reduced allocation about 7% by bytes and 9% by count. Whole-report timed improvement was modest, and the combined arm was not faster than flat accounting alone by these noisy medians. Do not add isolated speedups, or infer changes to data-plane latency or physical disk traffic. Individual production-quality patches are MA1767, MA1770, and MA1774; the switches in this measurement are not for production.

Apply the complete test-only engine diff at pinned DF79, add this test and native LR581/1769 compiler tar in `../tmp/ssa.tar` (hash in raw/input.log); run `go test -short -run '^TestMA1775CombinedStorageStatsPaths$' -count=1 -v`.
