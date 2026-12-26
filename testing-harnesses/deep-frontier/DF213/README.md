# DF213: selections, the Parquet files of a view by what their row groups can hold

Contributor slot 2 to DF215, which integrates and runs the gates. Pin research/next b1a0a294 (DF208-DF211, engine 13e90f42). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Used: DF113, 114, 172, 173, 192, 205 and the source; parquet.thrift and the Iceberg spec on bounds, NaN and defaults; PostgreSQL's minmax-multi for the idea of several intervals. perf-book was not consulted.

## What was missing
- Readers leave out row groups by footers. That needs all footers first, and **real footers often say nothing**: 11 of 12 TLC files of 2023 have no statistics, Spark's INT96 times have none, one trip dated 2009 stretches a month to 14 years.
- For a lookup in a column with many different values, true minima and maxima exclude almost nothing. A wrong footer drops rows without a word.
- `dataset columns` (DF172) projects one file, by row groups that somebody already knows, and stores the result.

## What was built (zeros3.go 16ze2; OPERATIONS "Selections", ARCHITECTURE, PROTOCOL)
1. **`view open|run -columns A,B -where "..."`**: a member of a view shows, under the same names, Parquet files with those columns and the row groups that can match. Any S3 reader takes them. Nothing is written: a file is ranges of its source and a new footer.
2. **Contract: no matching row is missing; the reader applies the condition again.** A literal is the hull of what readers take it for (exact, as a double or float, in any zone). What is not known is kept and counted.
   Types and columns may differ between files; a column that a file lacks is null, or has the value that its path says. The first file of each schema stays, without rows, so that readers infer the same types.
3. **Facts, not claims.** A column is decoded once (2 to 160 ns a value, all codecs but LZO and the old LZ4, the usual encodings). Kept per column chunk: counts of nulls and NaNs, up to 16 intervals, a Bloom filter once an equality asks. The key is the
   chunks that hold the bytes, so **a rewritten table with a column more or less needs 0 of 50 facts anew**, with 2% fewer rows 2. They are in `plan-cache/`, at most 128 MiB, checked when read, and disposable.
4. `-trust-statistics` uses footers alone; without it, footers that contradict the values are reported. `view plan` lists row groups by number for readers that take such lists (pyarrow, DataFusion).
5. The view's lease has the request and a digest of the result: the same files after a restart, or none.

## Held out (code/HOLDOUT.md, committed before the fetch; raw/held-table.txt; medians of 3; DuckDB 2.0.1)
| | alone: s, MB sent | selection, facts there | first time | row groups kept / with a row / all |
|---|---|---|---|---|
| Bitcoin transactions, 61 Spark files, a hash | 0.16-0.18, 17.9 | **0.11-0.12, 0.24** | 0.15-0.16, 0.6 | 1 / 1 / 61 |
| the same, a window of 2% | 0.16, 9.6 | 0.12, 0.55 | 0.15 | 4 / 2 / 61 |
| the same, above the median (control) | 0.18, 19.4 | 0.18, 11.5 | 0.24 | 61 / 61 / 61 |
| TLC for-hire, 6 files, a base | 0.15-0.31, 37.7 | 0.15-0.32, 6.1-37.6 | 0.21-0.38 | 10 / 10 / 18 for three |
| Wikipedia, 1 file, a title | 0.12-0.14, 5.8-6.2 | 0.11-0.13, 0.75 | 0.14-0.15 | 4 / 3 / 726 for three |

With 10 ms each way (raw/more.txt, after the held-out rounds): a hash 1.16 to **0.29 s**, a title 0.98 to 0.28; on the 6 for-hire files 0.7 to 1.2 of the reader alone.
**600 random conditions on these tables and rewrites of them (nulls, no statistics, 6 codecs, INT96, decimals, NaN, partitions) gave DuckDB's answer on the files themselves, every time** (raw/check.txt).

**Expectations.** Met: 1, the bytes of 2 (0.013 of the reader's; the bound was 0.15), 4 (1.2 in the median), 6 (1.03 and 1.00). **Missed:** 2, the time of a hash is 0.68 to 0.75 on loopback (bound 0.6), mostly the start of two programs;
3, the window keeps 4 for 2 (bound 2.8), since INT96 says no zone; 5, facts are 3.4% and 0.02% of their column chunks, but 9.8% for titles (0.3% of the table).
**After the fact:** a column that the path names, too (`date`), was not judged; now either value may match. The same 100 conditions on Bitcoin again: exact, 3903 instead of 4162 of 6100 row groups.

Development, 1290 files of NOAA's GHCN by year and element (raw/dev-table.txt): a station that is not there 1.6 s and 344 MB to 0.25 s and 0.01 MB, 1.2 s the first time. Evidence compared (raw/prune.txt), row groups kept for 14 with a row
in three windows of a day: footers 27, one interval 27, intervals 14; for a zone in 2 of 51: footers, one interval 51, intervals 3, with filters 2.

## Proof
- Facts of 9 fixture files, 284 conditions with the row groups that DuckDB finds (2031 kept for 1997 of 6804), brute force on numbers and strings, restarts, damage, 49 of 49 planted defects (raw/defects.txt; several only after tests were made stronger, some on earlier candidates).
- pyarrow, Polars and fastparquet read selections and copies; the pin's build opens, verifies and moves the store and leaves such views alone (raw/readers.txt).

## Limits
- Row groups, not pages or rows: one large row group per file is all or nothing, and terms on two columns are judged one by one.
- The first use of a column costs its decoding while the opening waits, and online maintenance waits with it. A quick reader near the server gains little on few files.
- No `NOT (...)`, functions, LIKE, lists, TIME, UUID or FLOAT16. Texts compare by bytes. Footers of more than 2 million values: the file is shown whole.
- Catalogs (Iceberg, Delta) are not read. One host, one virtual disk; no power loss.

## For DF215
- **Taken:** section 16ze2, `ViewRequest.select`, `ViewMember.select|selected`, `/_zeros3/v1/view/plan`, `view plan`, flags `-columns -where -of -trust-statistics` of `view open|run`, discovery `views` 2, lease version 2, `plan-cache/facts`, `facts.old`. No store feature, format, journal record or kind of root. New import `math/big`.
- **Shared code that changed:** `pqProject` is `pqReadMeta` and `(*pqMeta).project`; `tcReader.most`; `viewRoot.file`, `listAll`, `input`, `choose`. The fixture of TestDF205Restart asks for the version after the current one.
- **DF212:** a table's file list can replace the listing in `selectFiles`: it needs path, entry and `composeInput` per file. Iceberg's `initial-default` and field IDs must be resolved before `resolve`, which takes a missing column for null.
- Not regenerated: source map (its row is in srcmap.py), producer sums (TestDF45 fails until then), test costs (raw/tests.txt).
