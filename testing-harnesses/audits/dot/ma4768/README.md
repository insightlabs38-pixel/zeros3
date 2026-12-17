# MA4768 complete: one locator traversal helps wide persisted LIST

Test-only DF123/124 build. Obtain all indexed manifest locations
once, keep the existence gate and loose/retired rules, and use
the unchanged decode/hash/fallback path. If the snapshot moved,
use the stock reader. A stale open-segment refresh still resolves
against the new locator state. Exact signed pages, headers and
manifest-unavailable results matched normally and under race.

At 768 rows with a real persisted locator, four signed LISTs
allocated 3.01 MB vs 3.40 MB in both controls. Ordinary elapsed
medians were 4.27 vs 4.61/4.74 ms; all six paired rounds beat
both controls. Race agreed (36.98 vs 44.62/44.81 ms, 6/6).
Full resident and legacy pages did not consistently improve.
At 20 persisted rows bytes fell slightly but ordinary latency
did not improve. This evidence supports testing a per-page guard,
not a change to all manifest readers. [MA4774](../ma4774/PLAN.md)
is the narrow follow-up; no source format or auth changes.
