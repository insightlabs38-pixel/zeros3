# MA4002: real signed ZN7 ranges, cache model selection pending

Four ordinary and race cases returned identical signed range bytes
from a genuine ZN7-delta record without fallback. The experiment
shares only verified windows between pieces of one request; no
request leaked state into the next one. Normal medians, five pairs:

| Shape | Time stock → shared | Windows | Encoded payload touched | Held after a piece |
|---|---:|---:|---:|---:|
| 4 KiB | 1.29 → 1.42 ms | 1 → 1 | 17.8 → 17.8 KB | 131 KB |
| Edge range | 2.17 → 1.95 ms | 2 → 2 | 35.7 → 35.7 KB | 262 KB |
| 1 MiB | 10.28 → 7.97 ms | 12 → 9 | 214 → 160 KB | 1.18 MB |
| Wide | 18.34 → 13.16 ms | 23 → 16 | 409 → 285 KB | 2.10 MB |

1 MiB and wide timings improved in all five pairs; 4 KiB in two
and edge in three. Wide allocation medians were 23.15 → 18.25 MB;
logical raw-base bytes were 3.01 → 2.10 MB. Those are measured
fixture bytes and time, not physical reads or general request p95.
Keep no default yet: check tighter carry budgets and concurrency
(MA4016) and separate copy-related allocations (MA4014).
