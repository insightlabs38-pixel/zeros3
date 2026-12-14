# MA3245: Physical packed reclaim after multipart expiry

Same aged-upload/shared-live fixture as MA3238, compacted first.
Every measured digest must resolve to a sealed pack before the run.
Bounded J2 expiry is followed by the existing online repack with
up to eight sources and the lab's 101% live threshold.
Physical means `512 * stat.Blocks` summed only over live local
sealed pack files. The report's written/deleted byte fields are
different, logical file-length units.

| Initial pack target | Pack blocks before → after | Packs before → after | File bytes written | Retired |
| --- | ---: | ---: | ---: | ---: |
| 8 MiB | 1,155,072 → 151,552 B | 2 → 2 | 143,644 B | 1 |
| 256 KiB | 1,167,360 → 151,552 B | 5 → 2 | 143,644 B | 4 |

The combined pass freed 980 and 992 KiB of allocated pack blocks,
respectively. Reported deleted files total 1,149,000 and 1,149,240
bytes before subtracting replacement writes. All 16 old upload IDs
were gone after reopen; 27 exclusive chunks were absent, all three
shared chunks byte-identical, and the ordinary object and surviving
part remained exact. Both pack shapes passed normal and race tests
at the same physical counts. Not proof of reclaim from expiry alone,
whole-store or device-space accounting, or a grouping-vs-serial win.
[MA3250](../ma3250/PLAN.md) separates expiry and dead-only reclamation
from the rewrite. Reproduce with `bash ma3245/run.sh`.
