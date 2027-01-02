# DF263: graphs in an application (section 16zz25, `zeros3 sql`, `zeros3 graph fork|merge|archive|build|graphml`); integration of DF260-DF263

Integrator and publisher of DF260 (property graphs, 16zz22), DF261 (adjacency, 16zz23), DF262 (traversals, 16zz24); details in their reports. Pin research/next 9f0f38ac (DF256-DF259). Host 4 vCPU, 15 GiB, Go 1.27.5.
**Two sessions**: the first built the feature, integrated the peers and ran lab and judges; it stopped at a usage limit at b7f22d93 with its receipts in part unwritten. A recovery session (DF267's, on the owner's word) ran all
targeted lanes, race, defects and a judge again on that code, which it did not change, wrote this report from source and receipts, and ran the gates.

## Gap and choice
Joins over edges had to be written out, for a fixed number of steps, and could not give a path. Chosen: **GRAPH_TABLE, a part of SQL/PGQ, as a source within 16zz21's cut**, beside a language of its own (rejected: no joins with the rest) and recursion in SQL
(rejected: no witness, and no order that makes an answer a function of the cut). Fixed edges are joins of 16zz19; an edge with a quantifier is one operator.

## What was built
- **Patterns** over graphs of the store and over graphs that a request declares on collections and tables: labels, conditions, quantifiers, ANY and ALL SHORTEST, TRAIL, ACYCLIC, SIMPLE, paths as values and as rows by step. What is not offered is refused by place and name.
- **Lookups**: a join whose one side is small asks the other one for its keys, by order, index or adjacency. Any SQL query has it.
- **Forks with ranges of IDs, merges** by element and property with named conflicts; **archives** with just those indexes that answer; **GraphML**; **graphs made of collections** at a cut.
- **Seams**: DF261's index serves patterns and DF262's traversals over DF260's graphs, if it is of that generation; `indexes` of a transaction takes it along.

## Results (raw/lab.txt: Debian sid as a graph, a new process for each question, medians)
| ms | pin, joins written out | the same text now | declared graph | graph | with adjacency |
|---|---|---|---|---|---|
| who depends on libssl3, with installs (76 rows) | 365 | 48 | 47 | 50 | 51 |
| within 3 steps, by distance (3 rows) | 1278 | 103 | 60 | 36 | 35 |
| any number of steps (8 rows) | not expressible | not expressible | 77 | 40 | 37 |
| all triangles by section (58 rows) | 980 | 989 | 1316 | 807 | 812 |

So lookups give 8 to 12 times on questions from few vertices; adjacency adds nothing measurable at these sizes, and a pattern over the whole graph gains 18% at best, and loses a third over a declared graph.

## Proof (raw/)
- **DuckDB 2.0.1**: 98 questions from 12 random vertices (walks, shortest paths, both directions, triangles), 471,913 rows, no difference; GraphML read by NetworkX 3.7 is the 154,029 edges. The first session's comparison on Debian's graph (code/judge.py) has no receipt and is not claimed.
- tests.txt: the group's 58 tests and 117 of the changed paths in both modes; race of 20. The model enumerates every walk and shares no code with the engine. defects.txt: 42 of 42.
- Fuzzing of the parser found a panic older than this group (EXTRACT at the end of a text); it is refused now.

## Negatives and limits
- Vertices, edges and paths of a hop do not spill. SHORTEST and the other modes take one edge pattern. Estimates of degrees are guesses: a join whose small side has more than 4,096 rows reads the other side whole. DF267 saw that as 0.76 s on 1.6M vertices where 4,009 rows took 21 ms, and changed it (an earlier text here named another cause, without a profile, and was wrong).
- Found by DF267 while it waited, and **not repaired here**: 16zz19 loses its place, and panics, when a sort holds a row of more than 64 KiB and another one after it in the same page. It is as old as DF257 (in the pin); DF267 has repair and test.
- Gates, raw/gate.txt: the first fast run failed four tests that build old versions, for want of their commits in a shallow clone; with these fetched, fast is clean (3,202 results reused, 341 fresh) and authority passes in full (1094 s), on one binary.
