# MA780: Grow from observed paged rows — HOLD

Exact MA778. On a real slice-capacity crossing, size the next allocation from the index only after enough actual validated rows have been observed to bound it to twice that count. Keep the original initial cap, count/overflow checks, full page walk and portable digest. Native outputs matched exactly.

| Native paged entries | Old capacity → candidate | Allocated bytes |
|---:|---:|---:|
| 960 | 960 → 960 | 1.000 |
| 2,049 | 2,792 → 2,049 | 0.975 |
| 2,880 | 3,723 → 2,880 | 0.917 |
| 6,144 | 6,423 → 6,144 | 0.938 |

The accepted descriptors no longer over-reserve in the crossing cases, but only one large shape cleared the predeclared 8% bytes gate. The legacy control was neutral in allocated bytes; CPU was variable even in controls. Capacity means entry slots only, not retained heap or RSS. Do not port the branch or lower the initial cap based on this run.
