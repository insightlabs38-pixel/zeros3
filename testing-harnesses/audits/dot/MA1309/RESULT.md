# MA1309: whole durable prune shows smaller gains than frame microbenchmarks

Use the exact MA1308 engine and separate byte copies of each real,
checkpointed input. Only the frame builder/ID check changes between
arms. Time actual durable prune application, excluding copy, plan and
reopen. All 30 cells matched complete output and full visibility
journal SHA (the file grew in every cell), then reopened to exactly
one intended survivor for each key.

| Lane | IDs / frames | Median apply ms, reference → combined | Allocated B |
|---|---:|---:|---:|
| Wide | 1,024 / 2 | 5.71 → 5.53 | 2,428,944 → 2,337,648 |
| Dense | 2,016 / 2 | 5.70 → 5.61 | 3,097,568 → 2,928,672 |
| Narrow | 60 / 60 | 30.18 → 26.83 | 208,832 → 200,752 |

The paired wall comparison was noisy (wide faster 3/5, dense 2/5,
narrow 2/5), so do not claim a total apply speedup. Qualification
supports slightly lower allocation in these measured apply cases
and identical durable output. Larger initial gains in individual
builder/parser stages did not translate proportionally to whole
apply. No claimed reduction in journal size or physical space.
