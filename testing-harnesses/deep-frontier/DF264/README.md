# DF264: graph analytics over one generation, kept as results bound to it (section 16zz26, `zeros3 graph analytics`)

Contributor slot 1 of DF264-DF267; DF267 integrates and runs the gates. Pin: see STATE.md. Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. MB = 10^6 bytes.
Used: 16zz4, 16zz6, 16zz22, 16zz23, 16zz25 (source and reports of DF260-DF263). Consulted in parts: GraphBLAS C API 2.1 (semirings, a matrix apart from its storage; 2.1.3 takes sums of floats for associative though they are not, hence integers here), GraphOne (a run reads one snapshot; no private copy of the graph). Push and pull as in SuiteSparse are from knowledge. Nothing ported, no dependency.

## Gap and choice
Graphs could be stored, walked and matched; nothing computed over all of one. Compared by measuring (raw/lab.txt): edges read from the graph's own orders or from an adjacency index / lists in memory (CSR, CSC) / lists read again on each pass /
lists kept as differences; lists read one by one or by partition; push, pull and both. **Taken: partitions of rows that are read from what the store has and stay while a budget lasts**, so one piece of code is an in-memory and a semi-external engine. No second graph is stored.

## What was built
- **weak, strong** (named by their least vertex), **levels**, **distances** (weights), **pagerank** (weights, sources), **multiply** (a vector through the graph, k steps, in the semirings or-and, plus-times, min-plus). Edge types, vertex labels and direction
  narrow the graph; parallel edges count each, a loop once, undirected types lead both ways.
- **Exact and rounded are told apart**: an outcome ends `exact`, `rounded`, `converged` or `iterations`. Counts beyond 64 bits, infinite sums, missing and negative weights are errors.
- **Ranks are integers**, parts of 2^63 that always add up to one. So their bits depend on neither workers, nor order, nor where edges were read, and each answer has a proven bound of its distance (L1) from the true ranks; `tolerance` is that bound. A run that does not reach it is refused, or kept if the request says `partial`.
- **Results** are typed collections (a row for each vertex) whose note has definition, source commitment and contents, and outcome; SQL joins them with their graph, indexes can be made of them, archives of the graph take those that hold. Only a refresh changes one.
- **Binding**: a result holds for a generation that is its own, has the same contents, or differs in nothing that the run read (found by the difference: other properties, types and labels change nothing). A refresh then only binds it anew. Otherwise it is stale, and an error.
- `verify` proves a result from the graph by other algorithms, without indexes: union-find and Kosaraju, certificates of levels and distances, one more step of ranks in floats, products edge by edge. HTTP (`records/analytics/`, owners) and command.
- **Repaired on the way**: an adjacency index (16zz23) of 69M edges could not be finished: letting its runs go took more operations than a client's batch may have.

## Results (raw/lab.txt; ms, warm, median; the same twice within 5%; 4 workers)
| vertices, edges | weak: index / keys | strong: Tarjan / passes / passes that read again | levels | distances | ranks, error 1e-6: steps / in memory / coded / read again |
|---|---|---|---|---|---|
| web-Google 0.88M, 5.1M | **125** / 270 | **248** / 568 / 3493 | 151 | 600 | 72 / **518** / 1125 / 4983 |
| roadNet-PA 1.09M, 3.1M | **98** / 176 | **150** / 538 / 794 | 169 | 415 | 66 / **355** / 627 / 2919 |
| LiveJournal 4.8M, 69.0M (held out) | **1190** / 3037 | **3106** | 1047 | | 61 / **5347** / 10,876 (budget 500 MB) / |
- The sizes at which lists are read whole, and bounds rise, were chosen on Google and roads; LiveJournal was held out from that. Not its row with a budget: the first rule for coding let it read again (15.0 s), and was changed.
- Memory charged for ranks: 59 MB on Google, 463 MB on LiveJournal (326 in the budget of 500, 312 in 350, 13.7 s). The process had 194 and 835 MB at most: garbage is not charged. With caches of store and system empty: weak 174 and 1213 ms, ranks 568 and 5281.
- Lists take 4.7 bytes an edge, coded 2.7 (Google) and 1.7 (roads); an iteration over coded ones takes 2.2 and 1.8 times as long, over ones read again 10.
- Integers instead of floats in the same loop: **17% slower on Google, 29% on roads**. They are 7e-13 apart. One worker: 2280 ms.
- Results: 7.1 to 9.2 bytes a row before compression, ranks 15.2. Of Google and roads, create takes 0.1 to 0.3 s more than the run, verify 1.3 to 4.2 s on one core, 3 to 20 times the run.
- 31 revisions of as-caida (12,000 to 23,000 edges each): a refresh takes 11 to 35 ms for components and 43 to 77 for ranks, 0.2 and 0.45 MB. Ranks change nearly everywhere, so generations share little.

## Proof (raw/)
- **SciPy** on all of Epinions, Google and roads: components, levels and distances equal row by row, ranks within 3.2e-7 of 1e-14 iterations. SNAP's own counts of LiveJournal are the same (4,843,953 and 3,828,682). **NetworkX** on 31 revisions: 93 of 93 answers, each generation's own; and a golden file.
- tests.txt: a model by brute force over random graphs (900 seeds once, on the final source), each request by six forms that have to agree bit for bit, and results with one wrong value, all of which verify refuses; race. defects.txt: 45 of 45 caught, 4 missed at first, for which tests were added.
- The tests found: parallel edges added up in two orders; a grant of memory that an error kept; a division by no partitions.

## Negatives and limits
- **Pull pays only where both directions are the same lists**, in memory: reading the other direction costs more than a whole search. Then it saves half of the visits and a tenth of the time. Lists one by one pay below 1 vertex in 64; above, whole partitions, since they are needed again.
- Rising bounds save half of the visits for distances, and no time on Google (the read is most of it); on roads a fifth of it.
- Weighted runs need all edges in memory (12 bytes, 28 at the peak); others 20 to 44 bytes a vertex. One partition's lists have to fit for each worker, so a hub counts.
- SciPy is faster where a graph is in its memory already: strong 139 ms against 248 with the read, one iteration of ranks 31 ms on one thread against 31 (2280/73) here.
- `verify` of strong and multiply keeps all edges in memory. Results with many types, labels or sources may not fit a note of 1 KiB: 32 sources, more by a label. 2^32 vertices at most.
- Not maintained: a changed graph is computed again (DF266). Only native graphs (16zz22); edges of other collections by `graph build`.
