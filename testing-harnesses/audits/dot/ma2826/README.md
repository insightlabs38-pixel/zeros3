# MA2826: index only large pack retirement plans, not every retirement

One descriptor pass confirmed the [LR805](../lr805/README.md) opportunity
at high target counts. The exact bitset and retire-entry state matched
the old planner across duplicate descriptors, different tiers, repeat
candidates, revived targets, and older retired ordinals. Five focused
native groups passed, including surviving old readers and concurrent
workload. They are correctness checks, not measured lock duration.

| Pack descriptors / planned targets | Indexed CPU ratio vs direct |
|---|---:|
| 128 / 2 | 8.828× |
| 4,096 / 8 | 2.247× |
| 65,536 / 1 | 8.496× |
| 65,536 mostly-hot / 8 | 1.140× |
| 65,536 / 32 | 0.483× |
| 65,536 / 128 | 0.137× |

Both dense improvements held in all six pairs; scratch added roughly
2.3 KB and 9.5 KB per affected plan. The fast case is **many effective
targets**, not just many packs. Do not adopt the unguarded planner.
Price narrower cross-over and actual swap time separately. The bitmap,
staged bytes, old-reader semantics, and visibility rules are unchanged.
[Paired results](raw/summary.json).
