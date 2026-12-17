# MA4754 complete: stricter contiguous guard avoids a real reversal

Take 96 distinct raw source ranges from the pinned DF121/122 engine
text. Execute actual offline carry, signed reopen, re-offload,
grace and collection. Every output pack ID, authenticated response
and cost row matched between ordinary and race, across 18 cells.
The strict arm only selects when the entire staging batch is one
adjacent run from one sealed immutable source.

| Live / shape | Stock bytes / GETs | Strict bytes / GETs |
|---|---:|---:|
| 16 contiguous | 262,144 / 5 | 98,560 / 1 |
| 48 contiguous | 557,056 / 7 | 295,680 / 3 |
| 64 contiguous | 557,056 / 7 | 420,848 / 4 |
| 64 spread | 596,432 / 7 | 596,432 / 7 |

Unguarded 64 spread instead uses 394,240 bytes in 32 GETs, 25 more
requests than stock; strict retains stock behavior. All other
spread cells also retain stock transport. At 64 contiguous, an
isolated tail after three full groups falls back to the page cache
and accounts for extra bytes. [MA4758](../ma4758/PLAN.md) isolates
that tail. Still test-only, uncompressed, offline and bounded per
batch; no warm-cache fairness or end-to-end latency recommendation.
