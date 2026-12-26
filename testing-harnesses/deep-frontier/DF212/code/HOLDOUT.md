# Held out: fixed and committed before any of it was fetched

Developed on: green taxi trips of January to June 2024 and files made by tests. Engine: the commit that contains this file.

**Set 1, yellow taxi trips of New York, November 2022 to April 2023** (six files, about 45 MB each; `d37ci6vzurychx.cloudfront.net/trip-data/yellow_tripdata_YYYY-MM.parquet`). The columns are said to change
their types or names within these months; I have not looked where. DuckDB writes them as one file a day of pick-up (`code/holdout.py`), so days before and after each month make small files: a skewed partition.
**Set 2, weather observations of NOAA's GHCN-Daily, year 2023** (`noaa-ghcn-pds.s3.amazonaws.com/parquet/by_year/YEAR=2023/ELEMENT=*/`), the first file of each element, at most 60 files and 300 MB, as they are:
their partition ELEMENT is in the path and, I think, not in the files.

**Three ways to keep them**, each in a store of its own, one client on the same host, engine and pin built alike:
- L: objects on the pin; a state is the listing of the prefix, kept by `snapshot create`. A plan lists and reads each footer (DuckDB, `read_parquet` of a glob).
- P: an Iceberg table by pyiceberg 0.12 (`add_files`, SQLite catalog) on the pin; its metadata are objects.
- T: `zeros3 table` on the new engine.

**Work, set 1**: the days of the first three months at once; then 60 days one by one; ten single days replaced by the same rows in another order; five days removed; a tag; the rest of the days at once; expire to one snapshot
besides the tag, then gc and repack. Three rounds, arms in turn. **Set 2**: all files at once, one element removed, a fork.

**Measured**: wall time of each change (command included for T), bytes the store grows by per change, metadata bytes of the state; requests and bytes DuckDB reads to answer a query for one day, and its time;
size of the store at the end; every state read by DuckDB and pyiceberg and compared with the source rows.

**Expectations**
1. Every state of T equals the source: the head, the tag after the expiry, and each of ten snapshots before it.
2. A single day added grows T's store by at most a third of P's growth, and by no more than 40 KB of metadata.
3. T's median time for one change is at most 60 ms with the command, and at most half of P's.
4. A one-day query reads at most a tenth of the bytes that L's reads, and T's time is at most P's times 1.1.
5. After expiry, gc and repack T's store is at most 1.02 times P's (whose orphans are deleted by hand), and the tag still reads.
6. The change of columns in set 1 is refused with a message that names the column, and taken with `-merge-schema`, or refused for a reason that this report has to explain.
7. Set 2: files come in with `-set ELEMENT=X`, readers see the column where they support that, and a term on it leaves out all other files.

## After the fetch
The first engine (blob 0a270dc9) refused the second file of set 1: the first one had no nulls, DuckDB calls such columns REQUIRED, and the table took that over. Columns taken from a file can now be null (blob 66a5f54f).
The same commit refuses, with `merge_schema`, a column that differs from another one only in case (`airport_fee`, `Airport_fee` in set 1), and has a check of free space. Untimed trial rounds of the driver (raw/trials.jsonl) then led to two
more changes: short chunks of a file are named and not copied, and a metadata file shares the beginning of the last one. The three timed rounds are on that engine (blob eb1027fb), one more on the final one (8027cfc7). The files of set 1 from February on were
written anew with the columns and types of November, for all three ways, because a DOUBLE cannot become a BIGINT.
