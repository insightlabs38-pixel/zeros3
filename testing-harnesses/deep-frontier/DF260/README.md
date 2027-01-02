# DF260: property graphs, vertices and edges of their own identity under one root (section 16zz22, `zeros3 graph`)

Contributor slot 1 of DF260-DF263; DF263 integrates and runs the gates. Pin research/next 9f0f38ac (DF256-DF259), engine blob d73fae90. Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. MB = 10^6 bytes.
Used: 16zz4, 16zz6, 16zz7, 16zx, 16zz18, 16zz19 and DF236, DF244-DF247 (source and reports); LDBC SNB and GraphML as formats, from knowledge of them: the GraphML site was out of service, the GraphOne paper was not read. Nothing ported.

## Gap and choice
Records, typed rows, images and indexes were there; nothing knew that an edge has two ends. Compared, all on one machine and the same data (raw/lab.txt): **partitions of keys in one map with edges by their source (taken)**; the same
with edges by ID and two lists of keys; two typed collections and three indexes changed in one transaction (nothing there keeps ends); a record for each vertex that holds its edges. A root kind of its own was not built: it
needs some 20 hooks and would give what the note of the root and a store feature (`recordsgraph`) give, as for indexes.

## What was built
- **Model**: IDs that the graph gives out and never gives again (`again` says that it is the same element), keys beside them that may change, sets of labels, types of edges: directed or not, parallel edges and loops unless a type
  forbids them, labels that ends must have, required properties. Missing, null and a value are three things. Schemas grow without rewriting.
- **Batches**: insert, put, update, delete (refused while there are edges, or `cascade`), check; in order, all or nothing. **Loads** in any order in a budget of memory, one generation; the same graph has the same contents by either way.
- **Reads** at any generation: by ID, key, label; edges of a vertex out, in, both, by type, bare or with properties, from any place on; differences of two generations in the memory of two paths.
- **Text**: JSON lines in one canonical order with counts and SHA-256, equal for equal graphs; SNAP pairs and GraphML are read, GraphML is not written.
- **With the rest**: forks, archives, captures, retention, owners; `graph` in transactions, with indexes of properties in the same decision (formats `graph.vertices`, `graph.edges`); workspaces take one side's graph whole; going back
  gives no ID twice; `graph:ID/vertices` and `/edges` are relations of 16zz18 with its expressions. Plain batches and merges by record are refused. What comes from elsewhere is checked before it has a name.

## Results (raw/lab.txt; medians; A/A within 10% but for reads of some 0.1 ms, up to 65%)
| LDBC SNB SF0.1: 327,588 vertices, 1,477,965 edges | **this** | edges by ID | typed rows, indexes, transaction | record per vertex |
|---|---|---|---|---|
| load s / disk MB (repacked with the last generation) | **7.5** / 102 (38.9) | 11.5 / 100 (38.5) | 18.6 / 189 (42.7) | 6.6 / 228 (49.5) |
| one event of the update stream, a generation: p50, p95 ms; grows by | **2.7, 4.4**; 56 KB | 2.6, 4.4; 46 KB | 8.8, 15.5; 44 KB | 4.4, 43; 110 KB |
| cold, with properties: edges out us (p95); in ms (p95) | **88** (400); 3.4 (86) | 263 (1163); 2.6 (29) | 251 (1367); 2.9 (66) | 51 (176); 0.2 (18) |
| the same bare: out us (p95); in us (p95) | 84 (164); 117 (1194) | 97 (263); 102 (2026) | 185 (333); 156 (2218) | 56 (491); 164 (3916) |
| cold: an edge by ID, a vertex by key, us | 98, 74-121 | **47**, 64 | 57, 101 | 55, 78 |

Reddit links (held out: 54,075 vertices, 571,927 edges, 60% parallel): load 3.2 s, 30 MB (4.1, 30; 8.1, 48; 2.1, 84). Edges out with properties 0.11 ms (3.0; 4.1; 0.67), in 1.8 ms (3.1; 4.0; 0.55), one by ID 0.10 ms (0.04; 0.05; 0.43).
- So 26 bytes for each vertex and edge, both directions, properties and texts in it. Loads: 2.5 times as fast as rows with indexes; a change is 3.2 times as fast. Peak heap 1.0 GB, with the lab's own copy of the data in it.
- The whole check read 41 s for 1.9M edges with a lookup for each way; adding up hashes in one pass takes 6 s. Opening a generation parsed its schema each time, some 60 us of a point read of 160; the last 64 are kept.
- Vertices of a label, cold: 71 TagClass 0.3 ms, 1,700 Person 4.2 ms; all 402,951 vertices 375 ms.

## Proof (raw/)
- **NetworkX 3.7**: all of LDBC SF0.1, then its whole update stream with 7,324 deletions by cascade put between (591,761 operations, 977 generations, the store opened again every 100): 402,951 vertices and 1,946,729 edges equal, IDs, ends, types, properties, order.
- **code/zgr.py** (Python, no engine code, from the section's text) decodes the records of that graph, codes each again, checks all promises and writes the text: the same bytes, SHA-256 3ad917fc.
- tests.txt: 13 tests and a fuzz target in both modes with 53 existing ones of the changed paths, race; a model of maps and rules through random batches, refusals included; 47 kinds of damage found by the check against the parent, and by the whole one but for a rule made tighter, which only the parent shows.
- defects.txt: 48 of 48. Eight were missed at first, and the tests were extended; the tests found one hole in the check against the parent while it was written (a label lost, still listed).

## Negatives and limits
- **Edges by ID would be better for points and for ways in with properties** (2 times, on LDBC up to 3 at p95): properties stay with the source. On Reddit it is the other way for both directions. A record per vertex reads fastest and pays at hubs: 43 ms and 110 KB for an event.
- A batch of scattered edits rewrites a leaf in up to seven partitions: 56 KB for an event of 2 operations. Batches of 605 operations cost 0.14 ms each. No runs as in DF245 (IDEAS).
- A load keeps 16 bytes for each new vertex and a map of vertices' keys beside its budget, and holds the graph's lock while it reads its source. A batch is held in memory; a cascade takes at most 2^20 edges.
- The first two ends of a type are fixed: labels and types are not dropped, and rules only loosen. No merge of two graphs, only one side's or the other's. No vectors, lists or nested properties. LDBC's SF1 and larger were not tried.
- Contents depend on the schema that each row was written by; the text's digest does not. `-0` and NaN are values.
