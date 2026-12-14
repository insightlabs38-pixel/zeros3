# MA3241: Signed first-page selection on a large roster, with a writer

Pinned DF95/96 plus the same direct XML renderer in all arms.
Only the candidate uses bounded first-page partition selection.
The 65,536-row roster is synthetic; both LIST and concurrent
Create/Abort in a different bucket are actual signed HTTP calls.
Four interleaved normal repetitions, first/duplicate stock controls.

| LIST gap / page | LIST client p95 A / B / A | Writer pair client p95 A / B / A |
| --- | ---: | ---: |
| 15 ms / 32 | 47.05 / 19.15 / 44.89 ms | 13.80 / 11.37 / 10.55 ms |
| 15 ms / 1,000 | 55.48 / 27.14 / 44.44 ms | 9.63 / 10.22 / 8.29 ms |
| 36 ms / 32 | 49.56 / 26.97 / 46.52 ms | 10.58 / 13.60 / 9.74 ms |
| 36 ms / 1,000 | 47.09 / 26.26 / 48.90 ms | 10.59 / 12.11 / 10.09 ms |

Median of four trace p95s. LIST candidate beat both matched controls
on 14 of 16 client-time comparisons. Scheduled LIST medians also
fell in every cell, but the slower control varied widely. Writer
medians were worse than both controls in three cells; this is not an
isolated regression diagnosis, but it doesn't clear the writer gate.
The capture still holds the same lock and allocates the same roster.
Don't make it default without lowering that cost and rechecking writers.

960 timed LIST bodies matched exact stock XML in normal runs and 240
under race. Separately 1,728 normal and 432 race writer Create/Abort
pairs succeeded, with valid IDs and expected statuses. No race latency
claim, no durable large-roster claim. Run `bash ma3241/run.sh`.
