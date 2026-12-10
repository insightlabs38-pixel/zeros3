# MA876: spare-only SST cache admission avoids crowd-out, but can hold the wrong plan
20,736 timed native 4 KiB reads were exact across three existing total cache budgets, four request orders, nine rounds and three admission arms. The new arm preserves ordinary parsed metadata, admits only into spare budget, and limits typed SST plans to a quarter of the shared cache. No total budget increase.

| 8 MiB | Naive shared CPU / allocated bytes | Spare-only CPU / allocated bytes | Median hits, naive / spare-only |
|---|---:|---:|---:|
| eight-root cycle | 1.679 / 1.551 | .873 / .878 | 2 / 8 |
| two hot-root phases | .319 / .260 | .712 / .612 | 62 / 32 |
| skewed interleave | .595 / .544 | 1.028 / .975 | 46 / 2 |
| one hot root | .232 / .221 | .215 / .221 | 64 / 64 |

In all 8 MiB multi-root controls, sparse admission preserved all eight ordinary parsed objects, versus 4–5 with naive insertion. But it could keep the plan warmed first rather than the dominant one, explaining the skewed loss and half the rotating hits. At 96 MiB both variants fit and both materially reduced CPU; at 2 MiB neither admitted a typed plan. No default selected. A bounded hot-streak replacement is a different hypothesis; test it against cycling and burst churn, rather than assuming every newly hot object should supersede a useful entry. No code from these cache screens has been included in MA877.
