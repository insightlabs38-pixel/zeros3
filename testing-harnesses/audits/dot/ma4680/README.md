# MA4680 complete: defer chunk text for fork decisions that do not write

DF121/122 exact owner `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`.
A test-only twin used the same authenticated served manifest but expanded
chunk refs only when a destination still required a write. All statuses,
settled capabilities and pending entries matched, including metadata-only
conflicts, missing objects and empty bodies. The existing 10 DF121/122
groups plus this screen passed ordinary and race with no skips.

Ordinary allocations in MB per 250 warm descriptor checks:

| Source / route | Stock A | Lazy | Stock A2 |
| --- | ---: | ---: | ---: |
| 12 MiB / equivalent IfUnchanged | 7.342 | 0.206 | 7.342 |
| 12 MiB / different target bytes | 7.526 | 0.388 | 7.526 |
| 12 MiB / metadata-only conflict | 7.516 | 0.378 | 7.516 |
| 12 MiB / new destination | 7.328 | 7.328 | 7.328 |
| 4 KiB / equivalent IfUnchanged | 0.210 | 0.172 | 0.210 |
| 4 KiB / new destination | 0.212 | 0.212 | 0.212 |

The 12 MiB no-write checks ran faster; fresh-large medians were slower
here despite identical allocation (both timings and A/A were noisy).
Do not claim a speedup for fresh forks or make a default recommendation
until a separate full signed lifecycle holdout prices that common case.
[MA4694](../ma4694/PLAN.md) validates the clean patch independently.
