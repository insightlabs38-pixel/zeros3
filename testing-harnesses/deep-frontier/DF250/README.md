# DF250: the nearest rows that a predicate selects (section 16zz12, `zeros3 records nearest`)

Contributor slot 3 of DF248-DF251; DF251 integrates and runs the gates. Pin research/next 9df15d57 (DF244-DF247), engine blob 022cfe98.
Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Read: ACORN (arXiv 2403.04871), pgvector's filtering and iterative scans, FoundationDB's record indexes,
16zz5-16zz9, and DF248's and DF249's trees as they came. Nothing ported.

## Gap and choice
On the pin a predicate gives rows and nothing gives neighbours. The question is which comes first. Compared on real data, over one graph, by share of selected rows and
by whether the filter selects near the vector, without regard to it, or far from it (raw/policy.txt):
- **Search first, filter after**, widened by the share of selected rows: recall 0.71-1.00 near, 0.26-0.89 without regard, **0.00-0.07 far**, even with half of all rows selected.
- **Measure all nodes met, keep the selected** (HNSW libraries, pgvector's scans in effect): recall 0.94-1.00, but far filters make it measure 10-75% of all rows.
- **Walk the selected rows alone** (ACORN-1): few measured, but from the graph's own start it is stranded: recall 0.05-0.54 far, at 5% selected or less.
Taken: **rows first, then whatever is cheapest for them**: measure all, or walk the predicate's subgraph from selected rows, with a budget.

## What was built
- **Request**: generation, field, vector, metric, k, an expression of 16zz9, fields; Go, `POST records/nearest`, CLI; owners' IDs all checked. Exact unless it says `"approximate": true`.
- **Meaning**: no row that the predicate does not select, ever: each answered row is read, judged by the whole expression and measured from its own vector.
  `complete` is true only if every selected row was measured. Null, missing and directionless vectors are in no answer and are counted. Ties by key.
- **Route**: selected keys by ranges, index or scan. All are measured if their price is below a usual walk's, or if fewer than 1 in 64 is selected. Else the walk: starts at 64
  selected rows, goes through others only where links are few, doubles its list until the k best stay, and goes over to the exact way once it has cost as much.
- **Prices are stated, not guessed from a share**: the source of vectors says what n rows cost (in memory, or blocks to read), the graph what it had to read.
- Above 2^20 rows to read, rows are judged as the walk meets them, after a sample of the graph; the set is made when that is cheaper.
- **The pass for the selected rows** runs on lent cores (16zz5) in parts, in order.

## Results through the store (raw/lab.txt; DF248's blocks, DF249's graph, code/compose; p50 / p95 in ms; 384 float32)
| filter | approximate allowed | exact | DF249's search, filtered |
|---|---|---|---|
| 100k rows, 0.1%, by days | **0.85 / 1.5**, exact | 0.74 / 0.92 | 2834 / 4785 |
| 100k, 1%, far | **5.1 / 7.6**, exact | 4.3 / 6.3 | 681 / 1867 |
| 100k, 10%, by days | **5.9 / 6.6**, exact | 5.9 / 7.0 | 13.8 / 17.6 |
| 1M, 1%, by days | **43 / 53**, exact (*) | 108 / 139 | 515 / 746 |
| 1M, 10%, near | **176** / 907, recall 0.98 | 704 / 1305 | 338 / **359**, 0.94 |
| 1M, 10%, by days | 427 / 680, 1.00 | 434 / 557 | **268 / 299**, 1.00 |
| 1M, 10%, far | 1158 / **1187**, 0.97 | **696 / 728** | 2230 / 6419, 1.00 |
| 1M, 30%, by days | **211 / 311**, 0.98 | 577 / 646 | 308 / 327, 0.95 |
| 1M, no filter | 6.3 / 8.5 (queries 300-309) | 685 / 700 | 8.6 / 11 |

(*) The same work as the exact column: its blocks were in memory by then. The exact column is the second of two runs; recall 1.00 if none is given.
- **Exact wins far longer than the literature's thresholds say**: 100,000 packed vectors are measured in 11 ms, so a walk pays only from some 65,000 selected rows on, or when vectors do not fit memory.
- The gain is the bound: in the final runs no routed answer took more than 1.2 s; the filtered search alone took up to 6.4 s, and 24 s in an earlier run.
- The pass on four cores: 15.8 to 9.7 ms, 9.7 to 5.9 ms (100k, 10%), 906 to 780 ms (1M, 30%, near); four times the allocation at 100k.

## Negatives and limits
- Ordinary filters at 1M: the walk and DF249's own filtered search are about equal, and by days at 10% the latter was 1.6 times faster. Cheap codes take away what ACORN saves.
- A far filter that makes the walk give up costs both: 1.7 times exact. Recall over far queries at 1M: 0.95-0.98.
- First versions were wrong and replaced after measuring: a cutoff of 2,048 rows (from vectors stored one by one), a budget blind to blocks that must be read, starts at even steps, which
  missed a third of the rows when IDs go round. Prices come from the same lab and host; queries 300-411 had no part in choosing them. Cold stores were not measured apart.
- k at most 4096, no pages. The set is at most 4M keys; above, all are measured in one pass. One vector a request (several: DF251).
- The lab's 1M index took 14 minutes beside compilers: no figure for DF249.

## Proof
Model against an independent evaluator and distances: 720 random requests, both kinds of collection, a generation that is not the head, duplicates, no and all rows, estimated distances. Graphs that lie
(other rows' names, links to nowhere, none, a name that changes), refusals, owners, CLI. Normal, retire-all, race (raw/tests.txt); 28 planted defects, all caught; 6 were missed at first and the tests extended (raw/defects.txt).

## For DF251
- Take 16zz12, `tqOpen`/`judge`/`decode`/`ready`/`reads`/`each` in 16zz9, the route, ownerPaths row, usage. `nearBinary` goes; code/compose/vectors.go.txt and graph.go.txt are the two adapters
  (they compile on DF248_READY with DF249_READY). **The seams grew since 07:35Z**: `nearVectors.price`, `nearGraph.read`.
- `nearExact`, `nearNodePrice`, `nearLinkPrice` and the adapters' 256 and 550 are prices: measure again if blocks, cache or pages change.
- Producer sums, costs and the source map are not refreshed; seconds of the new tests are in raw/tests.txt.
