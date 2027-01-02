# DF261: adjacency indexes, out and in, in compressed pages bound to one generation (section 16zz23, `zeros3 records adjacency`)

Contributor slot 2 of DF260-DF263; DF263 integrates and runs the gates. Pin research/next 9f0f38ac (DF256-DF259), engine blob d73fae90. Host 4 vCPU, 15 GiB, ext4, Go 1.27.5.
Read: WebGraph (gaps, intervals, references), GraphOne (edge log beside adjacency, merged by epochs), GraphBLAS (spec, for what an operator asks of a matrix; not used); 16zz4-16zz7, 16zz11, 16zz14, 16zz18. Nothing ported.

## Gap and choice
Who leaves or enters a vertex took two secondary indexes with a row for each edge: 56-65 bytes an edge on disk. Compared before building (raw/model.txt) and after (raw/lab.txt):
**gaps in pages that need no other page** (taken): 1.2-2.8 bytes a neighbour. WebGraph's references save 0.1-0.4 bytes, only where numbers follow a walk over a web graph, and nothing or less than nothing elsewhere; they would tie
pages together for reading, retention and rewriting. Intervals: nothing. The key of an edge costs more (3-4 bytes each way) than its other end.
For changes: GraphOne's pair of log and lists, as **generations**: a base and sorted runs of edits in the same pages, folded page by page; every generation that says ready answers, in the middle of a fold too.

## What was built
- **Index** of any edge collection: JSON, typed, or ends that are elements of the key; ends int, uint, text, binary; label; included fields; parallel edges and loops. Names are stored once, edges by number; small integers are their own numbers.
- **Reads**: `AdjIter` (Seek, Next; label lists are found without the others), `Degree`, `Expand` (pages of many vertices side by side, and together where packs are remote), `Edges` (batches of 16zz18, so its conditions apply),
  `AdjSelect` (pages with tokens, records as witnesses that are compared with the index), HTTP and command, owners.
- **Binding**: by contents, as 16zz7. Another generation is answered by a *bridge* (the difference read and laid over in memory, at most 65,536 edits), by a scan if allowed, or by an error; never in silence.
- **Making**: in steps, resumed after the last record seen; refreshes from differences; in the source's own transaction (`Indexes`). `verify` proves both directions, names and order against the source.

## Results (raw/lab.txt; us, warm unless said; the same work twice differs by up to 20%)
| bytes an edge, both ways | edges | two postings, on disk after the build | this, the same (what of it lives) | build s: postings, this | one list p50/p95: postings | this with keys | this |
|---|---|---|---|---|---|---|---|
| soc-Epinions1 | 0.51M | 56.2 | **9.8** (9.6) | 3.3, **1.1** | 6.1/57 | 1.8/29 | **0.9/2.5** |
| web-Stanford | 2.3M | 64.6 | **23.2** (11.0) | 14.56, **6.77** | 20.5/52.1 | 2.0/7.1 | **1.6/2.3** |
| the same, 40-byte URLs, keyed by ends | 2.3M | | 25.1 (12.1, names 0.8 of it) | 9.9 | | 16/79 | 3.5/4.6 |
| web-Google | 5.1M | | 25.7 (12.1) | 15.9 | | 2.1/3.8 | 1.9/2.5 |
- Raw CSR of this kind (u32 neighbours, u64 keys) is 24 bytes an edge both ways, before offsets. All lists in order: 11-20M edges/s (postings 6-7M). Empty caches: p50 19-46 us. No edges: 1-2 us.
- 20 edges all over the graph: 3-21 KB written in 1 ms (postings 16-43 KB). 1000: 22-61 KB. 20,000: 0.35-0.48 MB.
- **Real revisions** (as-caida, 31 of 2004-2007, 15% of the edges each): 374 KB and 33 ms each; built anew every time 235 KB and 135 ms; postings 2.9 MB and 88 ms.
- **20 ms away**: a list 1 request, 23 KB. The lists of up to 200 neighbours p50 21 ms by Expand, 370 ms one by one; with texts as IDs 22 and 622.
- Pages of 2 KiB take 7% more on disk than 8, pages of 32 KiB 2% less; warm reads are the same, cold ones 11 to 64 us (22 at 8 KiB), one list from afar 16 to 37 KB. Hence 8 KiB.
- With the peers' heads (raw/peers.txt): on DF260's graphs 9.7 bytes an edge beside the graph's 35, one list 1.4 against 9.8 us; DF262's reach over three steps 19 ms against 27-32, same answers.

## Proof (raw/)
NetworkX agrees on every vertex of four revisions. 17 tests and a fuzz target in both modes, most against a model; race. 37 planted defects, 37 caught; 6 were missed at first: one showed code that could not run, which is gone, for another the proof now looks for rows that belong to no run, for 4 there are new tests.
Two errors the tests found: labels that no edge has selected all edges; a changed entry of the names passed the proof.

## Negatives and limits
- A build over 524,288 edges writes its runs and then the base: twice the bytes on disk until gc. What of the postings' bytes gc would free was not measured. Its heap is some 190-430 MiB; all distinct names are in memory once.
- At 15% change a revision, writing everything is fewer bytes than runs and folds; only time is saved. Not tuned.
- Edge keys by name cost a lookup for each: 0.7M edges/s. A hub's degree reads all its pages' heads. Order is the index's, by numbers: not by values, and another after a rebuild.
- Ends and labels at most 1 KiB, 65,536 labels, numbers below 2^62; no decimals included; one field an end. A vertex without edges and one that is not there look the same.
- As in 16zz7, damage that keeps a page's form (another index's page in its place) is found by `verify`, by order only where neighbours meet.
- All 20,000-edge refreshes became runs; folds were timed by revisions only. No lab with more than 5.1M edges or writers beside readers.
