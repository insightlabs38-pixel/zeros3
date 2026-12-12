# MA1758: remove redundant authority record-size observations within a report

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Four experimental arms measure stock, using the size in the already refreshed group locator, per-report memo of observed sizes, and both. Healthy native stores held 512 real pin records, including 103 real orphans after namespace history expiry (not retired from the authority inventory). The two fixtures are grouped-only and mixed legacy/grouped. Seven interleaved four-arm pairs, no writes during each measured report; all 56 whole native storage reports were exactly equal.

| Whole stats fixture | Stock wall ms | Locator only | Memo only | Both | Allocated B, stock → both |
|---|---:|---:|---:|---:|---:|
| Grouped | 3.57 | 3.40 | 3.50 | 3.57 | 2,633,840 → 2,576,424 |
| Mixed | 7.33 | 7.21 | 6.40 | 6.02 | 3,529,648 → 3,293,304 |

The mixed path warrants investigation, but the standalone locator win was small and the memo does not have a defined live shared-reader snapshot across the whole report. Do not ship a global cache or claim the quiescent replay validated concurrent observations. Capture a coherent observation first or keep this as a test-only finding.

Apply the test-only diff to pinned DF79 and copy the test into the full root package. `go test -short -v -count=1 -run '^TestMA1758AuthorityReportRecordSizes$'` builds deterministic fixtures and must run its toggles serially.
