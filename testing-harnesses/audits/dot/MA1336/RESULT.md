# MA1336: stream exact sampling ranks through the pack index

This trial no longer materializes the complete index. It runs the
shared checked index scanner, records the same selected ranks,
and rechecks exact digest repeats on a second scan if required.
It retains filename and extent checks, the original draw order
and strict payload read checks. A live-total mismatch falls back
to the old estimator. All 84 matched cases agreed exactly on
sampling decisions, payload bytes, estimates and error results.

Medians under the ordinary large pass budget, warm OS file cache:

| Candidate pack | Allocated B, old → streamed | Time, old → streamed |
|---|---:|---:|
| 65,536 × 128 B | 4,987,107 → 669,979 | 7.11 → 6.32 ms |
| 2,048 × 4 KiB | 372,176 → 202,184 | 1.57 → 1.40 ms |
| 128 × 64 KiB | 303,131 → 353,091 | 0.94 → 1.07 ms |

The streamed arm took two index passes on the measured fixtures.
The extra pass might alter physical reads on a real cold pack.
Test that independently before selecting a dense-index path,
and do not select it for small indexes on this evidence.
