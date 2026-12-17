# MA4752 complete: authenticated grouped reads in the actual raw writer

Test-only pinned derivative, not a stamped or selected patch.
The grouped reader runs in serial offline raw repack only, with a
single sealed source per range and 128 KiB maximum. It verifies
headers and SHA-256 before handing bytes to the existing pack writer.
Signed reopen, exact canonical replacement IDs, proof, grace, and
collection matched stock for nine cells normally and under race.

| Live / shape | Stock source bytes / GETs | Grouped bytes / GETs |
|---|---:|---:|
| 8 contiguous | 114,688 / 4 | 49,280 / 1 |
| 8 spread | 182,480 / 8 | 182,480 / 8 |
| 24 contiguous | 198,864 / 5 | 147,840 / 2 |
| 24 spread | 198,864 / 5 | 147,840 / 8 |

A forced 416 on the first grouped GET invoked the existing CAS
fallback exactly once. Stock wire bytes and pack ID matched,
with one extra failed request. Request count can rise on spread
layouts even if bytes fall, so no unconditional default. Neither
cold compression nor online use qualifies. [MA4754](../ma4754/PLAN.md)
tests a stricter contiguity guard and a distinct source corpus.
