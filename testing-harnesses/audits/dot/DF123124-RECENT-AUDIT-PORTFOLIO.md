# DF123/124 audit portfolio: native replication, transport and metadata

Read-only owner: f6020da0439d4ae0cfb017bd66b943afba88cefd. All publication is on audit/dot; these are independently stamped patches, not upstream integrations.

| Qualified standalone | Evidence | Scope |
|---|---|---|
| [MA4896](ma4896/README.md) | 15 normal/race, historical peer and both byte caps, 7 additional retire-all, both Linux and inverse | Compact v1/v3 peer descriptions. Use this from pristine instead of stacking earlier description patches. |
| [MA4900](ma4900/README.md) | 8 normal/race, focused retire-all, dual Linux and inverse | About 4.2 MB→9 KB post-GC whole-plan liveness on 15 unchanged objects; not total allocation or throughput. |
| [MA4910](ma4910/README.md) | 9 normal/race, 4 focused retire-all, dual Linux and inverse | Avoid the first JSON materialization at the wide commit cap. 169→143 MB on the wide fixture, smaller win on mixed, small cases unchanged. No speed claim. |
| [MA4934](ma4934/README.md) | 10 normal/race, live concurrent stats, reopened folded history, 2 focused retire-all, both Linux and inverse | Stream whole-store current/history views; filtered stats and typed decoder unchanged. |

Notes: MA4896 matched the preexisting retire-all fixture failure; don't interpret focused retire-all checks as entire-suite qualification. No change to upstream coverage/cadence. This portfolio is not a request to stack producer stamps.

| Tested and held | Reason |
|---|---|
| [LR1198](lr1198/RESULT.md) | Corrected pacing reproduces low-rate gzip gains, but on-demand compression loses in fast and unpaced controls. |
| [MA4916](ma4916/RESULTS.md) | Flat-directory wall wins used more CPU; sharded control failed to improve. |
| [MA4918](ma4918/RESULTS.md) | Grouped reachability reduced allocation but reversed under race timing. |
| [MA4920](ma4920/RESULTS.md) | Avoids a real digest rehash at the capacity cliff, not a broad win. |
| [MA4926](ma4926/RESULTS.md) | Shared per-entry typed history decoder had ordinary overhead. [MA4914](ma4914/RESULTS.md) remains the exact reopened-stat allocation evidence; whole-loop alternatives are [MA4930](ma4930/PLAN.md). |

[MA4924](ma4924/RESULTS.md) cut actual completion objects (769→2 or zero on 768 existing signed DELETE keys), not journal syncs. [MA4928](ma4928/RESULTS.md) held both changes after the concurrent J2 holdout. [LR1210](lr1210/RESULT.md) and [LR1212](lr1212/PLAN.md) distinguish exact queue cut work from real foreground timing. [LR1206](lr1206/RESULT.md) tests remote age bounds, not any change in remote ordering or pricing.
