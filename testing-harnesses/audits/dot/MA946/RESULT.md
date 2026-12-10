# MA946: ZIP typed cache omits shared table capacity and unit headers
Three exact native ZIP replays at each of three cache budgets, validated canonical plaintext. The deferred cache holds a shared metadata table through segment/unit slices; charge that backing once, plus the zipSeg array and allocated unit-slice headers. No RSS or arbitrary deployment size claim.

| Native ZIP | Original typed charge | Actual retained lower bound | Omitted deflate unit bytes in table |
|----|----:|----:|----:|
| Small mixed | 1,267 | 2,064 | 995 |
| 128-entry fanout | 72,975 | 148,608 | 67,765 |
| Wide single DEFLATE | 6,678 | 127,520 | 91,252 |

The last control is about 19× the reported typed charge, but a single fixture does not itself exhaust the model cache. [MA951](../MA951/PLAN.md) tests many distinct views of a shared canonical body, actual signed routes and precise accounting before any default proposal.
