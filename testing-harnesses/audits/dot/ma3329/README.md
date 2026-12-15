# MA3329: Whole durable prune, not just preparation

Each lane cloned the same real 1,024-key, 16-version seed.
Only ApplyHistoryPrune was timed, including the actual journal
sync, row retirement and new checkpoint. The plan retired
14,336 historical versions in three frames in all lanes. The
fixture lowers the checkpoint trigger to exercise publication
at this bounded scale; it does not change the production floor.

| Ordinary arm | Median elapsed | Median allocated |
|---|---:|---:|
| Stock | 21.39 ms | 16.60 MB |
| Streamed typed frames | 17.44 ms | 13.79 MB |
| Streamed plus absent-memo guard | 15.86 ms | 13.21 MB |
| Stock repeat | 19.58 ms | 16.35 MB |

The combined arm beat both stock controls in all three
ordinary rounds. Physical journal bytes and the entire live
and reopened namespace matched; 192 ordinary and 64 race
signed current-object reads matched. Race used its separate
128-key seed. No GC-cycle difference in these ordinary runs.

[MA3343](../ma3343/PLAN.md) qualifies the same two changes
with a new DF103 stamp. This timing is on the DF99/100 owner
only, not the new owner or a large deployment.

[Ordinary](raw/focus.log) · [Race](raw/race.log)
