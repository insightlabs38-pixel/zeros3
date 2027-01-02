# DF267: RDF datasets as graphs, and graphs with rows and vectors (section 16zz29, `zeros3 rdf`, `zeros3 graph sheet`, `NEAREST` in SQL); integration of DF264-DF267

Integrator and publisher of DF264 (analytics, 16zz26), DF265 (joins of many inputs, 16zz27), DF266 (valid time, maintained results, 16zz28); details in their reports. Pin research/next df968783 (DF260-DF263). Host 4 vCPU, 15 GiB, Go 1.27.5.
Read: RDF 1.2 Concepts, N-Triples and N-Quads 1.2, RDFC-1.0, SPARQL 1.1 (what is not claimed), 16zz4-16zz25. Nothing ported.

## Gap and choice
Graphs had no exchange with typed terms and named graphs, and patterns and vectors could not constrain each other. For RDF, compared: a store of its own with orders of quads (rejected: patterns, adjacency, analytics, archives would all be made twice);
literals as properties (rejected: loses several values, tags, graphs); **terms as vertices and quads as edges of DF260's graphs, under a schema that marks a dataset and is checked**. For vectors: filter after the search (raw/judge.txt: of the nearest 1,000, 0 to 83% of what was
asked for, where a pattern is selective); **the pattern first, as a set of keys, then exact distances or a walk among them (16zz12)**.

## What was built
- **Datasets**: N-Quads and N-Triples 1.2 in and out, terms exactly as they are, named graphs, a set of quads beside the property multigraph. Labels of blank nodes belong to a document (or a `-scope`); a node's ID is its identity in generations and forks. Plain batches, loads and merges of graphs
  are refused, imports checked, and a store feature (`recordsrdf`) keeps older builds out.
- **RDFC-1.0**: canonical form and digest, with a bound on work. **RDF Patch**: diff of generations and forks, apply, and so a merge of forks; nodes of both keep their identity.
- **Sheets**: rows for the instances of a class or the vertices of a label, columns by paths of predicates and XSD types, bound by their note to graph, generation and definition. Refreshed from differences, alone or in the decision that changes the graph. A vector is cleared when a column that it was made of changes.
- **NEAREST (s BY v TO .. LIMIT k [APPROXIMATE] BOUND TO g AMONG (SELECT ..))**: a source of 16zz21; refuses a sheet of another generation than the query reads. Distances, paths, edges and ranks are joined by the vertex.
- Archives of a graph take sheets, and vector indexes of these, that belong to it.
- **Repaired on the way**: 16zz19 panicked when rows followed one of more than 64 KiB in its page (as old as DF257; a real literal found it). A join now asks a large side for up to 65,536 keys instead of 4,096: 756 to 57 ms and 813 to 130 ms for two patterns here, before the merge.

## Results (raw/lab.txt; Open English WordNet, 3.85M triples, 120,630 definitions embedded by all-MiniLM-L6-v2; warm, p50)
| vertices that the pattern selects | 228 | 4,009 | 11,071 | 8,108 (3,622 with a vector) | 208,920 (84,956) | no pattern |
|---|---|---|---|---|---|---|
| pattern and 10 nearest, ms | 2.7 | 22 | 61 | 142 | 1892 | 24 |
| the pattern alone, ms | 1.6 | 19 | 57 | 139 | 1613 | |

| 3.85M triples, 545 MB of text | load | export | canonical digest | store |
|---|---|---|---|---|
| zeros3 (peak 968 MB) | 21.2 s | **5.6 s** | **9.7 s** | **294 MB** |
| Oxigraph's store (peak 2017 MB) | **8.3 s** | 15.5 s | (in memory, one run beside another process: 51 s with the load) | 597 MB |

A patch of 3 quads: 1.4-1.6 ms and 103-115 KB; with the sheet in the same decision 3.6-4.0 ms and 150-185 KB. Refresh after 100 patches: 16-18 ms against 1053 ms for a sheet made anew, with equal rows.

## Integration
- All three peers' heads are ancestors; section by section (code/merge.py), two small conflicts with each of DF264 and DF266, none with DF265. Map 165 entries, producer sums regenerated, 48 test costs added.
- **Graph archives** take what each section derives of the generation: indexes, DF264's results, DF266's collections at every instant, sheets and their vector indexes.
- **Patterns**: cyclic ones go to DF265's operator and choose the candidates of NEAREST; checked against counted triangles, with that operator chosen, off and on. It changed no answer of the lab and cost 2 to 16% there.
- **DF266 and datasets**: events change a graph by plain batches, so a dataset refuses them. Valid time of quads is not offered.
- DF265 was finished by DF269's session after its lease ran out; two of its receipts are lost, and the comments that cited them say so.

## Proof (raw/)
- **W3C**: 368 cases, all as they should be but 18 with triples as terms. **pyoxigraph**: equal canonical digests for WordNet and two crawls of WebDataCommons (up to 517,876 blank nodes, 4,422 named graphs). **RDFLib**: 1,995 graphs of a crawl isomorphic, 20 of them once language tags are in lower case.
- **numpy and the source file alone**: sizes of all patterns; no answer outside of one; recall@10 1.000 in every row, exact or not.
- Tests: a model that knows only lines of quads, sheets made again from lines, NEAREST against all distances, cuts, owners, archives, and one dataset through patterns, vectors, DF264's ranks, history and archive. defects.txt: 44 of 44; 8 missed at first, for 7 of which tests were added or the defect was made one; one changed nothing and was dropped.

## Negatives and limits
- **Loads take 2.5 times as long as Oxigraph's**, and keep the keys of all terms in memory. 4,096 predicates of at most 255 bytes.
- **The vector index is hardly used here**: measuring 120,630 rows exactly takes 24 ms. Only the largest pattern was walked, and nearly all of its time is the pattern.
- No inference, no SPARQL, no triples as terms, no Turtle. A triple in two graphs fits a pattern twice unless the pattern says which. Ranks over a dataset want `labels` (iri, blank): without, every literal is a vertex.
- Canonical form: quads with blank nodes are held (512 MB); data made to be hard ends with an error. Sheets: definitions of about 600 bytes, compressed.
- Gates, raw/gate.txt: authority failed twice, each time one test that a busy host makes fail on the pin too (TestDF258Remote, TestDF205Restart); both fixtures are repaired, no assertion was loosened. Then fast (217 s) and authority (1149 s) pass in full on one binary.
