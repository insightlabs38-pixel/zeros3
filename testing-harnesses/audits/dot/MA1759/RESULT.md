# MA1759: replay whole authority status with grouped metadata reads

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Test-only stable-store adapter based on LR586/587. Keep native grouped frame/identity/record checks, old file reads for legacy entries, and a per-call bounded buffer and 96 grouped-entry cutoff. In the tested window planner, compare no gap and a small gap subject to at most 12.5% byte expansion. All 126 complete status records matched; surviving data were also checked.

| Store | Density | Whole-status ms stock → no-gap | Allocated bytes, stock → no-gap |
|---|---|---:|---:|
| Grouped | 768 refs | 1.305 → 0.593 | 761,272 → 428,664 |
| Grouped | 384 refs | 0.593 → 0.390 | 402,904 → 207,896 |
| Mixed | 768 refs | 3.159 → 2.773 | 1,528,144 → 1,327,856 |
| Mixed | 384 refs | 2.649 → 2.346 | 982,976 → 888,256 |

Sparse 77-record lanes preserved the old read shape and exact allocations. The bounded-gap variant did not reduce grouped read calls or bytes further in these fixtures; do not promote it on timing variation alone. This is whole authority **status**, not full storage stats or copy/restore. These tests assume no writer during the report. A production path needs an explicit snapshot/file lifetime guarantee and bounded fallback; no production change yet.

No engine patch. Add the test to pinned DF79 and run `go test -short -v -count=1 -run '^TestMA1759WholeAuthorityStatusWithGroupedReads$'` serially.
