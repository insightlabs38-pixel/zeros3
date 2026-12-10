# MA923: compact decoded CAR rows reduce retention, but initial accessor timing is confounded
Five valid generated CARv1 shapes, 491 to 16,401 sections, unique/repeated SHA-256, mixed SHA-512 exact CIDs. Parse using pristine DF64, compare every exact SHA, length and CID at every row for both alternate views. No format or engine patch. The measured capacities below are the isolated roster/layout, not measured RSS, allocation bandwidth, or total cache cost.

| Shape | Parsed baseline bytes | Inline compact bytes | Shared table bytes |
|----|----:|----:|----:|
| Wide mostly unique | 1,827,072 | 655,792 | 721,356 |
| Wide mixed | 2,264,192 | 1,248,632 | 1,314,204 |
| Repeated, 1,603 bodies | 1,972,832 | 859,288 | 392,164 |
| Repeated, 255 bodies | 1,703,992 | 998,904 | 484,148 |

The shared view matters when physical body repeats; inline is smaller for almost-unique identities. Initial digest work looked slower, but it returned a whole digest by value in the alternate and indexed directly in stock. Don't use those timings to reject a direct layout. [MA927](../MA927/PLAN.md) synchronizes field access and accounts separately for the narrower stock capacity after MA919. No new cache or storage policy until native direct-parse/replay and peer validation.
