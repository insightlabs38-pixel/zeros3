# LR950: allocation on full authenticated metadata walk

[Research and test design](PLAN.md). ZeroS3 consumes the decoded
records in a complete verified walk, so adding compressed-key
restarts would not skip the required rows. Compared current
clone-plus-append with a single owned key allocation. All pages,
fields, row ordering, ownership and checkpoint/snapshot tests
passed ordinary/race. Whole native walk over in-memory canonical
page images; seven paired normal rotations, no disk latency claim.

| Keys | Allocation calls, stock → one | Bytes, stock → one | Elapsed wins |
|---|---:|---:|---:|
| 377 real repository paths | 1,538 → 1,164 | 102,472 → 95,424 | 6/7 |
| 4,096 high-entropy short keys | 16,687 → 12,623 | 1,095,352 → 1,062,840 | 5/7 |
| 4,096, 64-byte common field | 12,669 → 12,551 | 1,259,984 → 1,259,040 | 4/7 |
| 4,096, 512-byte common field | 12,714 → 12,595 | 3,328,808 → 3,327,848 | 3/7 |
| 4,096, 1,024-byte common field | 12,775 → 12,653 | 5,757,272 → 5,756,296 | 5/7 |

This benefits short, weakly clustered keys, unlike the encoder
prefix-scan gain. Long-key allocation stays effectively unchanged.
Stage the small standalone decoder patch for exact parity and both
Linux builds; don't infer full on-disk verifier speed from this.
