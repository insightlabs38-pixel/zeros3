# DF249: vector indexes of record collections, a navigable graph bound to one generation (section 16zz11)

Contributor slot 2 of DF248-DF251; DF251 integrates and runs the gates. Pin research/next 9df15d57 (DF244-DF247). zeros3.go blob 2e3ca5e9, tests f696b900.
Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Not run here: fast, authority. Used: HNSW (1603.09320), FreshDiskANN (2105.09613: the spread, lazy deletion), ParlayANN
(2305.04359: growing batches, determinism), "Down with the Hierarchy" (2412.01940). Nothing ported. The audit branches (dot, astra) were not read again.

## Choice
Compared on real vectors before the engine was written (code/proto.go, raw/proto.txt), with faiss' HNSW (M 16, efConstruction 100) on the same rows:
- **Layers, one entry, or a set of entries**: on SIFT equal in recall; the set costs 200 comparisons more at 100,000 rows. On islands at effort 40: one entry 0.87, layers 0.90,
  a random set 0.91, half random and half farthest-first **0.92** (with 16-bit codes **0.97**; faiss 0.90). Taken: one layer and that set.
- **Equal rows** (half of 40,000 are copies of 10): links between equals use up all lists; 18,742 vertices could not be reached. faiss finds 0.70 at ef 80. Taken: twins hang on
  one vertex, and a last pass leads to every vertex: **0.97**.
- **Opaque record per vertex or pages**: the same graph is 25.2 against **18.6 MB** (SIFT, 90,000 rows); 1284 new rows linked write 24.5 against **5.6 MB**. Numbering by place
  makes links 21% smaller than numbering by key, and a walk reads fewer pages of codes.
- **Index as a root of its own or a derived collection**: as in 16zz7, a derived collection; archives, owners, gc, forks, files take it as it is.

## What was built
- **Codes only**: 8 or 16 bits, lo and hi per vector, nothing trained; the first build chooses the width (lastfm took 16 by itself). The graph is a function of rows and definition:
  equal pages on 1 or 4 cores, after another history, after an interruption.
- **Refresh from the difference**: only rows whose code changed count (500 rows with other fields changed: the binding alone is written). New rows wait in a tail that every question
  reads, so a small refresh makes no links; dead rows are walked through, never given. Without the old source generation, rows are compared with codes instead.
- **Answers** say `Complete` or are approximate; each distance is computed from the row (names and definition as DF248's). Codes that are too far for their possible error
  are not read: 10 to 25 rows for k = 10. An index that does not hold exactly the source generation's contents refuses, or the rows are scanned and it says why.
- Filter inside the walk, comparison of all codes when a walk would see over half, exact scan, historical generations, stages and forks, a report of the caller's,
  transactions (`indexes`), `AnnVerify` (form, bounds, reachability, every row's code), primitives for DF250's walk.

## Results (raw/lab.txt; k = 10, 300 questions, warm, one thread; scan = this section's row by row, not DF248's kernel)
| rows, dimensions, metric | build | recall at effort 40 / 80 / 320 | p50 / p95 ms at 80 | all codes | scan | cold at 80: pages, p50 | 20 new rows |
|---|---|---|---|---|---|---|---|
| SIFT 90,000 x 128 l2sq | 15.7 s | .981 / .996 / 1.00 | 0.67 / 0.92 | 7.8 ms | 173 | 317, 13 ms | 5 ms, 174 KB |
| GloVe 90,000 x 100 cosine | 18.1 s | .802 / .868 / .946 | 0.69 / 0.97 | 6.4 ms | 144 | 444, 25 ms | 5 ms, 171 KB |
| Fashion 27,000 x 784 l2sq | 6.5 s | .999 / 1.00 / 1.00 | 0.88 / 1.13 | 10.6 ms | 348 | 202, 10 ms | 5 ms, 140 KB |
| NYTimes 54,000 x 256 cosine | 17.1 s | .766 / .838 / .924 | 1.24 / 1.69 | 8.0 ms | 297 | 981, 35 ms | 5 ms, 162 KB |
| lastfm 90,000 x 65 ip | 8.1 s | .986 / .993 / 1.00 | 0.23 / 0.33 | 6.7 ms | 86 | 124, 6 ms | 6 ms, 177 KB |
| OpenAI 27,000 x 1536 cosine | 23.7 s | .974 / .983 / .997 | 2.24 / 3.27 | 20 ms | 619 | 596, 28 ms | 6 ms, 152 KB |
| GloVe 1,065,163 x 100 cosine | 430 s, heap 1.7 GB | .716 / .789 / .882 | 1.39 / 2.07 | 81 ms | 1697 | 875, 49 ms | 7 ms, 247 KB |

- After 10% new and 5% dead rows by refreshes, recall at 80 is at most 0.003 below that of an index built again (six sets). Rows arriving by kind: within 0.018 of the plain build; **lastfm
  fell to 0.735** at first, since a new region went in as one batch without entries; growing batches and entries of its own give 0.975 (raw/before.txt).
- Against faiss, 100,000 rows, ef 80: NYTimes .840 and .840, GloVe .849 and .853 here, SIFT .988 and .997, for 18 to 52% more comparisons here. faiss uses SIMD and was not timed.
- The index takes 18.8 MB beside 49.5 MB of rows (SIFT), 44 beside 171 MB (OpenAI). A tail going in costs 0.3-0.7 s at 90,000 rows, 1.1 s at 1536 dimensions.

## Negatives and limits
- **Recall is not exactness**: GloVe and NYTimes stay below 0.95 at effort 320. Comparing all codes found all ten in every set; up to some 50,000 rows that may be the better default.
- A build is one piece of work in memory (bounded, refused by estimate over 4 GB) and starts over when interrupted; 7 minutes for a million rows. DF254 owns more.
- Dead rows are not repaired: a quarter dead builds again. Deletes of a whole cluster were not measured apart.
- "Cold" is without this store's caches, not without the system's. A walk of many small reads gains little there over reading all codes of a small index.
- A likely bound (3 steps, Hoeffding) decides what is read for an approximate answer; rounding that all goes one way breaks it, and a test shows such a row. Complete answers use the sure one.
- First guesses changed after the lab: rows read (30, then bounded), insertion batches, entries of a tail. The graph's parameters were chosen on SIFT, GloVe and synthetic sets, and kept:
  the recall of Fashion, lastfm and OpenAI is held out. Rules came later from NYTimes (rows of zeros), OpenAI (which rows are read) and lastfm (tails: its skew figure is no holdout).
- Graph links of a vector field under `workspace apply` are not merged: the index is left behind and refuses until refreshed.

## Proof
8 tests and a fuzz target against a model that shares only the distance (itself checked in rational arithmetic), 25 existing tests of the changed paths, both modes, 30 s each
(raw/tests.txt); race, fuzz. 23 altered indexes refused or found by the check. 28 of 28 planted defects caught; of the first 30, 11 were missed: the tests were extended, three that another
check hides were dropped, and one that changes an answer once in 10^7 rows (raw/defects.txt). No fused floating-point step on arm64 (disassembled, not run there).
