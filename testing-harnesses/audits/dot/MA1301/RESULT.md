# MA1301: one reachability mark for co-timed dry-run diagnostics

Same pinned engine and pre-sealed, unchanged store. Compare existing
GC and repack dry-run analyses taking two separate reachability scans
versus consuming one shared result. Both still enumerate their own
physical inputs and do the original analysis. Seven interleaved pairs
per cohort; all 42 cells matched every report field and left identical
visibility journal bytes.

| Cohort | Median wall, separate → shared | Median allocated bytes, separate → shared |
|---|---:|---:|
| Loose | 9.66 → 6.45 ms | 3,682,185 → 2,288,401 |
| Packed with pruned history | 4.69 → 2.54 ms | 2,307,954 → 1,320,029 |
| Mixed | 6.05 → 3.56 ms | 2,632,461 → 1,488,938 |

Each fixture had 80 current roots and 260–320 retained rows. Packed
controls had a real cold pack; mixed adds new loose payload and a pinned
checkpoint. Numbers measure both diagnostics together, not apply,
one CLI command's startup or device traffic.

This is a DINGO-inspired bounded reuse experiment (see [LR461](../LR461/RESULT.md)).
Do not carry a live set across actual pruning, sealing, maintenance
writes, reopen, or tier mutations. No product command or policy.
Separately price sharing the duplicated physical pack-usage scan.
