# DF266: graphs in time: events, an index of when edges are valid, and results that are brought on by differences (section 16zz28, `zeros3 graph temporal`)

Contributor slot 3 of DF264-DF267; DF267 integrates and runs the gates. Pin research/next df968783 (DF260-DF263), engine blob 0aea3e26. Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. MB = 10^6 bytes.
Read: DBSP (incremental distinct, bilinear terms), Differential Dataflow (signed differences, what loops have to retain), GraphOne (which has no application time); the relational interval tree (VLDB 2000) from knowledge of it. 16zz4, 16zz7, 16zz22-16zz25. Nothing ported.

## Gap and choice
Generations say what was known, and when it was committed. Nothing said when an edge *was so*. Now two properties of an element do, [from, to), in UTC microseconds or integers; a generation and an instant are asked for apart, and every answer names both.
- **Index**, compared: a scan with a filter (baseline, kept as the way without an index); a timeline with checkpoints (a late correction changes every checkpoint after it); **interval tree as rows of an ordinary record collection (taken)**: two rows a piece, what is asked for and one seek a level.
- **Results**, compared: made anew (baseline and fallback); differences over retained state (**taken**); a dataflow engine's trace of iterations for components (more state than the graph; two searches from the ends of a lost pair instead).
- A derived collection's map is a function of definition, graph and instant alone, so **by differences and anew have the same digest**. Note: source, commitment, contents, instant, digest of its own map. One rename a refresh; no counter outlives a crash.

## What was built
- **Events** (`apply`): "this element is so, by revision r", in any order, any number of times; late and repeated ones are counted, two statements by one revision are refused, retractions stay, other ends make another edge. Rules, checked on the generation before it has a name: edges within their ends' validity, parallel edges disjoint.
- **Ends**: effective validity is clipped by both ends (or not, as asked); a vertex that comes back says so by loops of a type. `check`, `history` (by generation), `-known TIME` (the generation there was then).
- **Index** (`create ID index [-vertices]`): edges at an instant, in a window, at a vertex; what begins or ends between two instants. **Results** (`create ID result -at T`): degrees, neighbours, triangles, components, sums; `refresh` to any generation and instant, either way in both times; `diff` is exact; `series` stores nothing; `verify` makes it again.

## Results (raw/lab.txt; traces with 5% late, 3% repeated, corrected and retracted events; A/A up to 25% apart, single timings of "anew" 34%)
| p50 (p95) ms | AS links 2004-07, 122 maps, 703k events, 357k edges | arXiv citations, 407k, 347k | MathOverflow, 90 days each, 539k, 507k |
|---|---|---|---|
| events a batch; apply it | 5,763; 469 (995) | 3,335; 70 (334) | 2,121; 120 (161) |
| index on / anew | **160** (265) / 1639 | **37** (126) / 1313 | **54** (68) / 2459 |
| result on / anew | 165 (250) / 268 | **85** (478) / 716 | **55** (93) / 215 |
| one event: index, result | 2.1, 1.7 | 1.2, 1.0 | 2.9, 2.4 |
| result to the next day | **4.7** (9.3) | **8.0** (27) | **11** (18) |
| edges at an instant: index / scan | **46** (60) / 218 | **26** (362) / 231 (323) | **18** (27) / 249 |
| few edges: index / scan | 34 / 207 | **0.27** / 230 | 9.2 / 245 |
| all at the hub: graph / by vertex | 72 / **4.0** | 4.9 / 1.8 | 1.6 / 0.5 |
| MB written, index and result: on / a copy each version | 340, 97 / 1476, 97 | 83, 160 / 891, 190 | 256, 35 / 4177, 38 |
Index 66-72 bytes of rows an edge, by vertex 215-234. Stores keep every generation of all three: 1.69, 0.54, 1.43 GB, 1.2, 0.28, 1.1 GB of nodes being the graphs'.

## Proof (raw/)
- **judge.txt**: an own replay of the events and NetworkX agree with 12 of 12 answers, now and back in time: every vertex, all sums, the edges by key.
- **tests.txt**: 11 tests and a fuzz target, both modes; a model that looks at each element at each instant, random batches, older generations, orders of events, a store copied in the middle of a refresh, readers beside refreshes (race). **defects.txt**: 69 of 69.

## Negatives and limits
- **Results save time, not bytes, where much moves**: a batch that touches 1/8 of a sliding window rewrites its leaves all the same (35 of 38 MB). AS maps change so much that 62 of 122 refreshes were made anew, by choice; above some 2-10% of the edges that is cheaper.
- When most edges are valid an index is no better than a scan (citations, p95 362 against 323 ms). One event rewrites some 45-50 KB of index nodes (67 by vertex): no runs as in DF245.
- A component that falls apart, or joins one with a lesser name, costs a walk over a part of it, up to a bound; then all is made anew. Only these measures go on by differences; arbitrary queries do not.
- Results hold at most 2^26 edges valid at once, some 50 bytes each while made anew; validity of vertices is in memory (24 bytes for each that is bounded). Traces had up to 0.5M edges; no larger graph was tried.
- An element has one interval. Validity is a property like others: plain graph batches may break the rules, `check` tells. Derived collections follow when refreshed, not in the graph's transaction; `apply -refresh` does it at once after, and says so if that fails.
- A retraction of an edge that is not known yet has to name its ends. A vertex that only a superseded event named may be there or not, by the order.
