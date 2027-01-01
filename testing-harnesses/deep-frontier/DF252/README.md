# DF252: vector indexes read in few steps: cells, batched verified pages, bounded caches (section 16zz14, `vectors index-build -layout cells`)

Contributor slot 1 of DF252-DF255; DF255 integrates and runs the gates. Pin research/next 7498f738 (DF248-DF251), engine blob c6317f4a. Host 4 vCPU (2.1 GHz),
15 GiB, ext4, Go 1.27.5. Read: DiskANN (NeurIPS 2019), SPANN (2021), 16zz10-16zz13, 13g (remote packs), DF164, DF165, Astra's README. Nothing ported.

## Gap and choice
DF249's graph is paged already, but every page says which one is next: 490 (SIFT, 250,000 rows) to 950 pages (NYTimes) one after the other for a cold question, 20 ms each from
a remote pack. Compared on four corpora over its own graph, before anything was written (code/proto.go, raw/proto.txt; recall at 10):
| SIFT 250,000 (graphs: recall .995-.997) | pages | KiB | rounds | resident |
|---|---|---|---|---|
| its graph, as it reads | 509 | 4313 | 509 | 0.1 MB |
| the same, beams of 16 | 578 | 4852 | 14 | 0.1 MB |
| codes and links in one page | 395-439 | 6300-7000 | 7-67 | 0.1 MB |
| DiskANN: compact codes resident, vector with links on disk | 63-83 | 1000-1340 | 7-53 | 8-36 MB, grows with rows |
| **cells with copies at borders (SPANN)**, .970 / .991 | **64 / 128** | **760 / 1502** | **1** | **0.7 MB** |
GloVe (1,183,514 rows) .81 for 857 KiB in one round, its graph .80 for 15.6 MB in 19. Beams alone do not help the bytes; co-locating codes with links hurts them. Taken: cells.

## What was built
- **Layout `cells`** of a vector index (definition version 2, which older builds refuse; definitions and hashes of graphs are as they were). Repeated k-means, deterministic on any
  number of cores; a row is in up to 4 cells. In memory: a centre and a reference per cell. A page is a chunk of the store named by digest: placement is the locator's alone.
- **Questions**: nearest cells asked for at once (`recLoad`, native planner), codes compared, rows that may be among the nearest asked for at once and measured exactly from
  the source's blocks. `Effort` is cells; `AnnQuery.Budget` bounds bytes and says `Short`; filters read on until as many selected rows were seen. Damage is an error, never passed over.
- **One bounded cache** (64 MiB for the store, by digest); a page that two questions want is read once.
- **For graphs too**, no answer changed: a walk plans 16 vertices ahead on remote packs; a full cache lets pages go in turn (it kept the first ones and read others again within one walk);
  exact distances come from blocks alone, as DF248's do.
- **Life**: refresh from the difference, recent and gone rows in memory, folded into cells when many; transactions, forks, stages, archives, history, `index-check`; `vectors` command and HTTP.

## Results (raw/lab.txt; k 10, held-out questions, one thread; recall / p50 / p95 ms)
| | cells, 64 | cells, 256 | graph, effort 80 | graph, 320 |
|---|---|---|---|---|
| cold, SIFT 250,000 x 128 | .965 / **6.6** / 7.8 | 1.00 / 14.6 / 17 | .998 / 41 / 68 | 1.00 / 73 / 99 |
| cold, NYTimes 199,828 x 256 | .915 / **14** / 17 | .978 / 35 / 41 | .900 / 79 / 157 | .943 / 216 / 315 |
| cold, lastfm 292,385 x 65 ip (no part in choices) | .993 / **9.3** / 12 | 1.00 / 17 / 21 | .970 / 20 / 28 | 1.00 / 36 / 52 |
| cold, GloVe 1,183,514 x 100 | .858 / **11** / 17 | .953 / 19 / 26 | .820 / 79 / 176 | .925 / 163 / 379 |
| caches of 16 MiB, GloVe | .815 / **5.8** / 8.2 | - | .765 / 40 / 89 (before: 88 / 137) | .866 / 143 / 273 (264 / 364) |
| remote, 20 ms, GloVe | .811 / **154** / 262 | .934 / 247 / 462 | .820 / 895 / 3072 (before: 7600) | .925 / 1225 / 5018 |
| remote, 20 ms, SIFT | .969 / **46** / 89 | 1.00 / 46 / 92 | .996 / 70 / 632 (before: 1159) | - |
| **warm**, GloVe | .815 / 2.6 / 3.5 | .935 / 5.5 / 6.9 | .765 / **1.5** / 2.3 | .866 / **3.9** / 6.3 |
| build, GloVe; index on disk | 64 s; 249 MB | | 566 s; 224 MB | |
- Requests and waves (what is under way together) a question, GloVe remote: 44 and 3.2; graph 208 and 41; before this batch 349 and 342. First question: 0.4 s, graph 3.7 s, before 20 s.
- Process heap warm, GloVe: 375 MB, graph 605-680. Restart on a filled disk cache: 2.7-5.9 ms, hardly a request. A/A: recall equal, medians within 15% (NYTimes 24%).
- Shared reads, four readers: same questions +27% (no cache) and +47% per second, half +5-8%; own or alone within noise, p99 no worse. So it is on. (Astra's loss in executables does not repeat.)

## Proof (raw/)
- tests.txt: 8 new tests and a fuzz target, model against DF249's independent truth over 120 batches, 3 metrics, both kinds of field; loopback S3 with damage and a question given up; 27 altered indexes. 47 tests,
  both modes, race. defects.txt: 30 of 30 planted; 7 were missed at first (5 tests made stricter, 2 defects were none). NumPy agrees with the released command.

## Negatives and limits
- **In memory the graph stays faster**, 1.2-3 times at these efforts, and stays the default. Where memory holds the index, build a graph.
- **Centres as plain means lose cosine data**: NYTimes .76 at 128 cells; of unit length .92. NYTimes and GloVe take 1.7-2.9 copies a row: the index is 2.4 times the graph's on NYTimes.
- **Folding 1% of changed rows writes 35 MB (SIFT) and 148 MB (NYTimes), 2.5 and 11 times the graph's**, in less time (0.55, 1.0 s). 20 rows: 9 ms, 38 KB. Cells that grow are not split before a rebuild.
- **8 request slots a store** are the bound of wide remote questions: NYTimes, 256 cells, 419 ms; with 32 slots 140 ms. Not changed here: it is every reader's.
- Exact distances take blocks of 64 KiB for rows of 0.4 KB: some 2.8 of GloVe's 3.4 MB a question, map leaves and bridged gaps included. Reading a part of a block needs its head first, a round trip more: not built.
- Remote times are of a loopback with a delay and no bandwidth limit; "before" on GloVe is 5 questions. 1.18 million rows is the largest tried: nothing is claimed beyond. Every centre is compared: 20,777 for GloVe, a share of each question that grows with the rows and was not measured apart.
- A question given up ends after the reads under way. `records nearest` has no links to walk in cells and measures all selected rows. Copies, cell size and the border rule were chosen on questions 0-199 of four sets.
- proto.txt has variants of the border rule that code/proto.go was changed through; it runs the last ones.
