# MA1706 | Keep maintenance planning on the binary live set

Current DF77/78, 4,096 live objects on actual loose or packed paths. The locality compact planner ignores the returned hex maps, and tier status only needs loose totals and per-tier binary liveness. Compare the original text-map materialization against reusing the already-verified binary result; directory reads, packed status accounting and caller-visible results stay the same. All 28 paired complete plan/status and signed object controls match.

| Path | Allocated B, stock → binary |
|---|---:|
| Loose locality compact dry plan | 21,687,232 → 20,988,144 |
| Loose tier status | 22,062,912 → 18,731,744 |
| Packed tier status | 10,528,448 → 7,196,520 |

Tier status saves about 15% on this loose fixture and 32% packed. Compact's scoped savings are about 3%. CPU was variable; allocated bytes are the useful result, not a timing or physical I/O claim. Clean focus including locality ordering, CLI and actual compact/reopen is separate.
