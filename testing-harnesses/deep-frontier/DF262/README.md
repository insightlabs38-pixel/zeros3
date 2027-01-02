# DF262: traversals over one generation of a graph: reach, shortest paths with exact witnesses, walks of patterns (section 16zz24, `zeros3 traverse`)

Contributor slot 3 of DF260-DF263; DF263 integrates and runs the gates. Pin research/next 9f0f38ac (DF256-DF259), engine d73fae90. Host 4 vCPU, 15 GiB, ext4, Go 1.27.5.
Read: 16zz4, 16zz6, 16zz7, 16zz9, 16zz18-16zz21; Cypher's page on match modes (edges unique in a match by default), GraphBLAS 2.1's BFS examples (a frontier masked by what was seen; the least parent by number). LDBC's specification was not read. Nothing ported.

## Gap and choice
On the pin a path was a chain of joins, one for each step, or a client that reads rows. Compared, built and measured: a frontier as a sorted list whose edges are sought forward in key order / as a bitmap
asked for every edge / all edges in memory; search from one end and from both; walks with and without the distance to their end; reading ahead for walks. **Taken: the list, both ends, the distance.** Memory is
the way where no key or index gives the edges of a side.

## What was built
- **Graph**: any relation of 16zz18 as edges (typed or JSON collections, Iceberg tables, Parquet files): fields for source, target, label. Multigraph; loops. Optionally a typed collection of vertices. Pinned, and named in the answer.
- **reach**: by depth or by cost, with the vertex and edge before. **path**: fewest edges, or least cost and then fewest edges; `all` of the fewest edges, counted exactly. **walks**: lists of steps, each with direction, labels,
  conditions on edge and entered vertex, min and max; edges or vertices unique, or neither. Expressions are those of 16zz18: unknown is not true.
- **Order**: of equal paths that whose first vertex, then edges, have the least IDs. It is the same from one end, from both, by key, index or memory. A walk that fits in two ways is one answer; two parallel edges make two.
- **Costs are exact**: integers, decimals, and floats as sums of binary fractions in 127 bits (or an error), so the side of the search changes nothing. Zero weights and their cycles are fine.
- **Ends**: `exhausted`, `found`, `limit`, `max_depth`, `max_cost`. Budgets (edges, memory) and cancelling are errors without an end; also an edge without an end, a vertex without its row, an expression without a value.
- HTTP `records/traverse` (lines; owners), the command, and `TraverseReach`, `TraverseExpand` (rows joined with edges) as operators of 16zz18.

## Evidence (raw/)
- judged.txt: NetworkX 3.7 on the lab's graphs: every length, cost and "no path" equal, every witness is one.
- lab.txt, pairs of ends at random, ms, warm, in process, interleaved. Weights are made up except for flights (km):

| graph (vertices, edges), pairs | by | one end p50 / p95 | again | both ends p50 / p95 | edges read, one / both |
|---|---|---|---|---|---|
| OpenFlights (3,214, 66,771), 200 | edges | 4.2 / 8.8 | 4.4 / 8.2 | **0.34 / 1.5** | 39,309 / 1,137 |
| | km | 11.0 / 22.9 | 11.1 / 23.4 | **7.1 / 17.4** | 37,500 / 24,021 |
| wiki-Vote (7,115, 103,689), 200 | edges | 5.0 / 7.8 | 4.9 / 7.9 | **0.19 / 0.65** | 34,857 / 227 |
| | cost | 16.2 / 25.2 | 16.3 / 26.0 | **0.25 / 3.1** | 37,885 / 1,161 |
| Epinions (75,879, 508,837), 100 | edges | 70 / 180 | 86 / 197 | **0.49 / 4.3** | 235,921 / 932 |
| | cost | 272 / 493 | 263 / 514 | **0.53 / 16** | 273,442 / 4,804 |
| roads of Pennsylvania (1,088,092, 3,083,796), 24 | edges | 1568 / 2318 | 1429 / 2320 | **683** / 2560 | 1,653,807 / 1,048,947 |
| | cost | 3804 / 6150 | 3496 / 6155 | **1691 / 4770** | 1,629,180 / 1,035,273 |

  Tables take 0.1 to 0.5 MB in the small graphs, 2.5 to 5.4 (one end) and 0.3 to 1.5 (both) in Epinions, 51 to 81 in roads. Map nodes read there: 53 and 47 MB, since the cache of nodes has 32.
- Frontiers, all of wiki-Vote from one vertex, once nodes are decoded: list 5.5-7.9 ms, bitmap 26; at the densest front (1,464 of 2,317 vertices) 2.8-4.0 and 5.7. In memory 1, after 60 to load.
- Walks of up to 3 edges between 30 pairs, 21,027 found: with the distance to the end 1.6 ms p50, 114 at most; without it 24 and 20,936.
- tests.txt: 10 tests in both modes and under race: random graphs in seven forms against a model that tries all paths, graphs of ties, goldens by NetworkX on a fifth of OpenFlights (testdata/df262), costs, budgets, pins. 250 seeds
  of each form once. defects.txt: 46 planted, 46 caught; 10 were missed at first and the tests extended.

## Negatives and limits
- **The bitmap never won**, at no front; reading ahead for walks gained nothing. Both are gone from the engine. On roads both ends help by 2 at the median and not in the tail.
- One goroutine. 0.1 to 0.4 µs an edge by depth, 1 on roads; 0.3 to 2.3 by cost, where each vertex is a seek of its own. Derived adjacency (DF261) should help most there and in `reach`.
- A side without key or index costs a scan of all edges for each request (0.5 to 1 µs an edge); it is kept while a graph is open, not between requests.
- A negative weight is found only if the search meets it, unless `check_weights` has all edges looked at first, which is a scan each time.
- An expression that fails is an error where an edge is looked at, and which edges are depends on the way.
- No `max_depth` together with weights, no k shortest, no `all` by cost; vertex IDs are no floats. Memory budgets do not spill: the request fails.
- A pattern has at most 63 repetitions that are told apart; an unbounded step needs unique edges or vertices, and may still run as long as its budget lets it.
- The tests found while written: texts of keys decoded into bytes that were used again; review found rows of vertices longer than 8 MiB together read backwards. Both repaired.
