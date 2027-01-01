# DF257: joins, groups and order in a budget, with a spill file

Contributor slot 2 of DF256-DF259. Pin research/next f8d58d95. Section 16zz19 of zeros3.go, `zeros3 records relate`, `POST records/relate`. Host 4 vCPU, 15 GiB, Go 1.27.5.
Read: Kuiper et al. 2025 (external hash joins, page-level spilling), X100 (batches), DuckDB's joins; 16zz9 (batches, expressions), 16zz5 (host budgets). Nothing ported.

## Gap and choice
On the pin a query had one source, one group, and an order of at most 65,536 rows. Compared, all built and measured: a hybrid hash join, an ordered merge, sort and merge, groups hashed and in a stream.
**Taken: all, behind one interface (`bagOp`), on one budget of pages.** Not taken: a fixed share of memory per operator (the operator that can free the most lets go, whoever asks), a file per partition (one file without a
name), a choice by estimates (a part on disk is joined by the side that turned out smaller).

## What was built
- **Joins** inner, left, right, full, semi, anti, NOT IN; several keys, a condition over both sides, either side held. Parts that do not fit wait on disk, are divided again, and where one key is most of them are met in chunks. Pairs are given as
  they are found. A filter keeps rows off the disk that match nothing there. A merge holds one key's rows of one side and fills batches over many keys.
- **Groups** count, sum, min, max, avg, each also distinct. Sums of integers and decimals are exact in 192 bits and refused beyond 38 digits; sums of floats are rounded once. A stream where the input is in order.
- **Order** by any fields, nulls first or last, limit and skip. Ties go by all other fields: an ordered answer is the same bytes for every budget and way.
- **Budget**: what is allocated is charged, not what is used; pages by the budget (4 to 64 KiB). Queries together get at most a quarter of the host's memory, and less is granted before one is refused. The spill file is unlinked when it is
  made, checked by CRC-32C, bounded, and leaves the store its free space.

## Evidence (raw/)
- judges.txt: 14 relations on TPC-H 0.1 and 9 on OpenFlights and wiki-Vote (11M pairs by skew, nulls, NOT IN), at 256 and 4 MiB: **46 of 46 answers equal**: 22 relations to DuckDB, 6 of them to SQLite too, one to exact sums in Python.
- costs.txt, TPC-H 1, medians of 3 in turns; equal work twice differs by up to 5%:

| | budget MiB | s | CPU s | first rows s | charged MiB | heap MiB | spilled MiB |
|---|---|---|---|---|---|---|---|
| scan of lineitem alone (6.0M rows) | 256 | 3.6 | 4.1 | 0.001 | 0.4 | 59 | 0 |
| orders x lineitem, merge | 256 | 5.3 | 6.1 | **0.002** | **0.9** | 60 | 0 |
| hash, orders held | 256 | 5.2 | 5.6 | 0.85 | 82 | 215 | 0 |
| hash, orders held | 8 | 5.8 | 6.4 | 0.82 | 8 | 70 | 218 |
| hash, lineitem held | 1024 / 16 | 5.7 / 5.8 | 6.1 / 6.4 | 4.2 / 5.0 | 313 / 16 | 559 / 83 | 0 / 233 |
| inputs not in order: sort and merge / hash | 64 | 10.7 / 9.3 | 11.6 / 9.9 | 9.0 / 7.6 | 64 | 184 / 189 | 422 / 383 |
| 800,000 groups of 6M rows, hash | 256 / 16 | 5.3 / 4.7 | 5.7 / 5.2 | 5.2 / 4.1 | 65 / 16 | 182 / 87 | 0 / 277 |
| 6M rows in order | 1024 / 16 | 7.4 / 6.2 | 7.9 / 6.8 | 6.5 / 5.8 | 329 / 16 | 570 / 87 | 0 / 195 |

  A tenth of the memory costs about a tenth of the time; there is no cliff. Two thirds of a join is the scan.
- tests.txt: 11 tests in both modes, race: operators against a model that shares no code, in budgets down to some fifty pages, with hashes made weak; ends by errors, cancels and damage at every kind of point. defects.txt: 34 planted, 34 caught; three were
  missed at first and the tests extended. The tests found while they were written: rows given twice when a part was let go while its rows were given; the lab: a merge that gave a batch per key (1.5M batches), a budget passed by 6%.

## Negatives and limits
- **The Go heap is not the budget**: it is 2 to 3 times what is charged, and about 60 MiB more for the scan's garbage.
- Sorting and grouping in memory are slower than in small runs (7.4 s against 6.2): runs that fit the cache are not made when memory is there. A sort and merge never beat the hash join on inputs without an order.
- One goroutine. DuckDB on one thread is several times faster on most of these, mostly by its columns in memory.
- The list of pages on disk is charged too, so a file can be some hundred times the budget (about 130 at 4 MiB, 500 at 256). A join needs about 40 pages, whatever it joins.
- Pages that are let go of are written as they are, not compressed. A row larger than a page is in memory twice while it is written.
- A join on float and integer keys is refused (cast first). A served query keeps its grant as long as its client reads, and maintenance waits for it as for an export.
- -0 comes before 0 in an order (as in 16zz9), and equals it in keys.
- No fuzz: what is decoded is the process's own file, behind a checksum; plans are read by exactJSON.
