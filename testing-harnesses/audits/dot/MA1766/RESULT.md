# MA1766: test repeated record loads and binary component accounting separately

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Full stable native storage reports on 1,024 authority records each, including real orphan records in grouped and mixed fixtures. All 70 complete reports exactly matched. Seven interleaved passes across five arms; cache figures are charged estimates, not retained heap measurements. The candidate does not enlarge `reachabilityResult`.

| Whole report | Stock | Binary components only | 128 KiB record memo | Binary + 128 KiB memo | Binary + 512 KiB memo |
|---|---:|---:|---:|---:|---:|
| Grouped, wall ms | 7.83 | 7.15 | 7.39 | 7.11 | 6.79 |
| Mixed, wall ms | 12.97 | 13.03 | 11.10 | 10.55 | 11.15 |
| Grouped, allocated B | 5,225,536 | 5,101,040 | 5,017,984 | 4,893,712 | 4,758,064 |
| Mixed, allocated B | 6,896,056 | 6,771,568 | 6,250,360 | 6,125,112 | 5,989,728 |

Binary accounting skips an encode/decode round-trip for pin/delta pieces and preserves structured-representation validation. The 128 KiB memo retained 564 checked records, charged 130,848 B; the larger limit retained 819, charged 190,008 B. Larger retention did not improve mixed wall time, and the memo was only validated without a writer. Do not ship memo reuse across a live reader until it has a coherent observation contract. The small independent binary accounting change is being qualified separately.

Apply the test-only diff and adjacent test to pinned DF79, then run `go test -short -v -count=1 -run '^TestMA1766AuthorityReportReuse$'` serially. The diff includes a one-call compatibility adjustment in the existing DF0 test for the test-only signature.
