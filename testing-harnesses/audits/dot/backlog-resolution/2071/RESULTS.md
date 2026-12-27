# Earlier accepted adaptive LRU vs current simple-list alternative: prefer simpler current source

Exact prior Unit264 adaptive algorithm (known retained patch blob 1fd0ff84e0af5d7c5fa237134e748806b19c2a95) renamed as test-only on current independently qualified simple-list source. Same actual verified native index bytes, complete exact recency/charge/eviction and native duplicate/cold concurrent tests, normal0. Eight alternating panels; cold fill and 32,768 hot calls across controlled valid stub paths.

| Paths | Prior adaptive→simple cold CPU ms | Cold alloc B | Post-GC heap delta proxy B | Hot tail CPU ms | Hot rotation CPU ms |
|---:|---:|---:|---:|---:|---:|
|16|0.183→0.360|13,208→13,672|5,040→5,984|1.788→1.150|2.357→1.642|
|512|4.368→3.791|545,808→448,904|239,816→212,448|2.336→1.382|2.937→1.864|
|4096|32.251→30.622|4,909,168→3,632,056|1,966,264→1,703,672|2.586→1.398|6.256→4.796|

At 4096 paths the simpler one-map stdlib list has 26.0% less cumulative cold allocation and ~13.4% less post-GC heap delta against the earlier adaptive two-map slot alternative, although more allocation calls (32,876→41,007); hot CPU improved at all tested shapes/sizes with zero hot allocations. Small cold fill is slower by ~0.177ms across all16 admissions and about 944B more heap delta, a modest absolute tradeoff. Current simple list was independently fully native qualified2058 then exact cold-fill holdout2064; prior adaptive already accepted earlier. Prefer current simpler alternative for eventual integration, retain all prior evidence, **do not count another unique backlog direction or stack the alternatives**. No raw charge change, no broader network performance claim.
