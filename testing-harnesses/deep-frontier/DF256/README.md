# DF256: relations, typed batches over records, tables and Parquet files, expressions and scans (section 16zz18, `zeros3 relation`)

Contributor slot 1 of DF256-DF259; DF259 integrates and runs the gates. Pin research/next f8d58d95 (DF252-DF255), engine blob 462a6a2a. Host 4 vCPU, 15 GiB, Go 1.27.5.
Read: MonetDB/X100 (vectors of 1000, selection vectors, no whole columns), Arrow's layout, Parquet's encodings; 16ze2, 16zz2, 16zz4, 16zz6, 16zz9, DF242. Nothing ported.

## Gap and choice
Rows of a Parquet file could be left out (DF213) but never read as values; records had a predicate of field against literal (DF247), no computed value, and 16 bytes for each integer. Compared on the code
that is there: (A) whole column chunks (`pqDecodeFlat`), (B) a row at a time, (C) batches pulled from page cursors. **Taken: C**; A and B are measured below. Two parallel schemes were built and both stay.

## What was built
- **Batch** (`RelBatch`, `RelCol`): int64, 128 bits, float64, bytes or codes of a shared dictionary; states has / null / missing; a selection; the identity of each row (record key, or file and position), with the pin for good.
  Lent until the next one; `CopyTo` makes an owned one and `Held` says what is behind it.
- **Expressions** (`RelExpr`): three-valued logic, exact comparison of numbers of any two types, checked integers and decimals of up to 38 digits, casts and `try_cast`, if, coalesce, in, text search. Rules: the section's head.
- **Errors belong to rows.** A row without a value ends the answer there, after the rows before it, whatever the size of batches, workers or pushdown; a limit that is reached first hides it, as if rows came one by one.
- **Parquet cursors**: pages by header, unwanted ones passed over unread, levels and codes decoded for the batch, checksums compared, long values end a batch. All codecs and encodings that selections read.
- **Sources**: typed and JSON collections (16zz9's sources, key ranges), snapshots of tables with position and equality deletes, renamed and widened fields, values that only the partition has; files or directories of a tree.
- **Left out**: row groups by DF213's facts from decoded values (known ones by default; footers only on request), and only for conjuncts before the first that can fail. `NotUsed` and counts say what was done.
- **Operators** `Scan`, `RelWhere`, `RelProject`, `RelLimit`, `RelRows`; requests with tokens bound to request and generation; HTTP `records/relation` (owners too); `relation describe|scan|run`.

## Results (raw/lab.txt; medians; warm; zstd files)
| 2.96M trips, 6 columns | ms | allocated | peak heap |
|---|---|---|---|
| batches of 1 / 16 / 128 | 1783 / 471 / 380 | 276 / 84 / 69 MB | 14-16 MB |
| **batches of 1024**, A/A | **371, 380** | 71, 66 MB | 15 MB |
| batches of 65,536 | 392 | 95 MB | 20 MB |
| whole chunks (A) | 1031 | 2220 MB | 78 MB |

| workers | 1 | 2 | 4 | peak, 1 and 4 |
|---|---|---|---|---|
| trips, 19 columns, row groups of 1M rows: pages opened at once (taken) | 874 | 389 | **331 ms** | 29, 38 MB |
| the same, row groups side by side | | 759 | 755 | 64 MB |
| lineitem, 8 columns, row groups of 122,880: side by side (taken) | 450 | 260 | **162** | 20, 60 MB |
| TPC-H Q6, its rows: side by side (taken); pages at once | 89 | | **34**; 93 | 3, 14 MB |

- So row groups of at most 2^18 rows are read side by side, larger ones by pages. The threshold lies between two files and has no holdout.
- Late reading, 19 columns: 1 row of 3M 121 ms against 835; 412 scattered rows 703 against 865; from 8% of the rows on nothing. First batch of 19 columns p50/p95: 99/109 ms, 4 workers 34/38.
- Typed trips (56,551): 13-14 ms for all, 16zz9's query 17; a row at a time 132. Nothing is gained or lost on filters.
- One range of 10 row groups: 42 ms with facts, 72 without. Making facts costs its decoding the first time.
- **DuckDB is 3 times faster** on the same files: Q6 29 and 12 ms, 19 columns 250-280 and 100-108. 80% of our time is our zstd decoder.

## Proof (raw/)
- judge.txt: 1,200 random requests three ways each, 1.0M rows, equal to DuckDB; six questions on TPC-H and trips (4.4M rows) too; 20 on four generations of a typed collection equal to SQLite.
- tests.txt: 17 tests and a fuzz target in both modes, race. Expressions against a reference that shares no code; 3,420 conditions whose row groups DuckDB found. defects.txt: 39 of 39.

## Differences, negatives, limits
- Against DuckDB: division by zero and casts that fail are errors (there null, or an error); int64 and float compare exactly (there as doubles); int32 + int32 is int64. Against SQLite: NaN is a value, overflow never becomes a float.
- DuckDB loses rows with NaN when it uses footers (judge.txt). `pqDecodeFlat` refuses one valid DELTA column of DF213's fixtures (bytes after the lengths), so equality deletes, and selections that write such a row group anew, should fail on it: not tried, not changed.
- Times have microseconds and no zone; a finer one is an error when its row is read. Dates are their midnight. TIME, FLOAT16, repeated columns, decimals over 38 digits are listed as unreadable.
- Records are one part: no parallel scan. Objects in buckets are not a source (a tree takes them by compose). A page is the unit of memory: up to 64 MiB for each column. Nothing is planned ahead for remote packs.
- A tree's footers are all read when it is opened, and again by each scan. Judging with `make` was not tuned.
- Whether selections (16ze2) judge a field rightly that only a partition has was not examined.
