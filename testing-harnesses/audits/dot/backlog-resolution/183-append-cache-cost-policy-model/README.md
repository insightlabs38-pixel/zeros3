# 183: Cost-weighted append-state cache policy discrimination

Follow-through to 178 at exact original 4096-state budget. This transparent reference simulator models successful root replacement as continuation of a logical stream; count only noninitial cache misses as verified full-root rereads, and account the logical bytes that would need to be rehashed. Compare original LRU, tested SLRU and ghost queue, canonical ARC, equal-state-size GreedyDual logical-cost aging, and larger LRU. Native scan and phase-shift cardinalities reproduced; additional held large shift and two deterministic four-phase mixed-size randomized traces. No native timing or data integrity claim from the simulator.

The simulator reproduces native scan and shift miss counts. Static SLRU loses 6,144 misses in two shift rounds; ghost 3,072; ARC 2,560; cost aging 1,025; original LRU zero. For held large shift all misses are expensive: fixed SLRU6.446GB, ghost3.221GB, ARC2.684GB, logical-cost aging1.075GB, original zero. A 8192-state LRU handles all these fixed 4096-centered cardinalities at extra capacity.

Two held mixed-size random traces (72,000 accesses each):

| Seed | Policy | Full misses | Logical reread bytes |
|---|---|---:|---:|
|17|LRU|9559|576.35MB|
|17|ARC|9613|564.80MB|
|17|GreedyDualCost|10847|28.07MB|
|17|8192 LRU|2307|137.13MB|
|47|LRU|9652|585.70MB|
|47|ARC|9811|600.99MB|
|47|GreedyDualCost|11109|28.76MB|
|47|8192 LRU|2426|156.13MB|

Cost aging has more misses but much fewer logical reread bytes under skewed sizes, indicating the importance of matching eviction objective to reconstruct cost rather than raw hit ratio. It still suffers phase-shift regret; a stable-segment or adaptive recency fallback may be necessary. Logical object bytes are only a proxy for actual decode/proof cost and the policy's heap/latency overhead must be priced in a native candidate. Compare actual source workloads, concurrent cache updates and shifted large streams before adoption. Code retained and a separate native trial is justified, not preapproved. See 178's ARC and recent adaptive-policy literature. No cumulative work.
