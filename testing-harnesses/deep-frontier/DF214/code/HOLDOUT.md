# Held-out plan, fixed before the data was fetched (2026-12-26)

Development used green taxi 2022 and 2023, NOAA GHCN 1780-1799, Bitcoin blocks of January 2015 and Bitcoin transactions of 1-24 June 2010. Nothing named here was looked at. The engine is frozen at the commit of this file.

| set | what | names |
|---|---|---|
| `transactions:2011-01-01:2011-02-15` | Bitcoin transactions as AWS publishes them, by day; Spark, INT96, nested | `date=` |
| `ghcn:1860:1884` | NOAA daily climate, by year and element, many small files | `YEAR=/ELEMENT=` |
| `taxi:2024:0` | New York green taxi, by month | `year=/month=` |

Versions (code/lab.py `versions`): the first half of the periods; then a twelfth of the periods more, each time; then one file in twelve rewritten in place, rows in another order; then two files rewritten with a column more; then the
oldest periods deleted; then nothing changed. 3 rounds, order of arms changed, new stores each, loopback, medians.

Arms for a table with all versions: **zeros3** (`capture take` and `dataset publish` after each change); **add_files** (pyiceberg 0.11: a job lists, compares with its last list, registers new files; it cannot say that a file changed in place or went);
**rewrite** (the same job deletes and appends rows through pyiceberg). For a consumer that goes from version to version: **feed** (`dataset fetch -since`), **whole** (`-since none`), **walk** (list the live prefix, compare ETags, GET what differs; it knows no version).

Compared with: a fingerprint over all rows and columns of each version's own files, read by DuckDB from local disk, against the table's snapshot read by DuckDB, pyiceberg and Spark. Lists that are null are also compared as empty ones, as pyiceberg reads them.

**Expected**, reported whether met or not:
1. DuckDB and Spark read every version of every set exactly from the zeros3 table; pyiceberg too, but for null lists and for files with untyped columns, which it refuses. If a set's columns do not fit into one table, the refusal is reported as a miss.
2. The other arms do not have all versions right, or store the data again: `add_files` fails or is wrong from the first rewrite in place on; `rewrite` writes at least 1.5 times as many server bytes as zeros3.
3. Capture and publication together take at most a third of `rewrite`'s time, and under 100 ms for each version.
4. `feed` moves at most 0.25 of the bytes of `whole` in at most 0.6 of its time, and the same bytes as `walk`. `walk` may be faster: it starts no process and no view.
5. A table derived by the feed alone (lab.py "derived") has the right count in every version, reading at most 0.3 of what recounting reads.
6. After the base is pruned, the feed is refused and all snapshots of the table still read right.
