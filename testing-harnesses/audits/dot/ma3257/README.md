# MA3257: The two background cache signals are independently controllable

Apply one laboratory change at a time to the exact DF95/96 engine.
No production defaults or mergeable producer stamp in this trial.
The normal and race witnesses returned identical signed bodies and
the same reported 4,096 background hits in all four arms.

| Background probe behavior | Serving victim | Throttle after warm background run |
| --- | --- | ---: |
| Existing CLOCK + feedback | B | 3 |
| Separate feedback only | B | 4 |
| Neutral CLOCK only | A | 3 |
| Both | A | 4 |

The test starts throttle at 4. No arm admits background chunks.
A deliberately expired entry still misses, is removed, and is
re-read and verified without a refill. The original DF96
CDC/authority aggregate-hit, optimizer and admission-door
contracts also passed under **both** isolation modes enabled
together, normally and under race.

This is a mechanism result. [LR888](../lr888/README.md) shows
why full neutral CLOCK can hurt optimizer reuse. The next
[real holdout](../ma3258/PLAN.md) separates those costs with signed
foreground requests and the real optimizer materializer.
