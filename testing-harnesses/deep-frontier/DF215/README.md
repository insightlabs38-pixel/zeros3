# DF215: Iceberg tables that move, whole or by what is new, to any address

Integrator of DF212-DF215 (integration and gates: last sections). Baseline research/next b1a0a294 (DF208-DF211, engine 13e90f42). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Used: DF158, 163, 172, 179, 188, 191, 206, 211 and the current source; Iceberg's specification (versions 1 to 4, read as text). Zarr's core specification
and perf-book were not consulted: arrays are not touched here. Atlas 180's tiles do not apply, no layout is chosen.

## What was missing (cost map on the pin)
- Iceberg metadata up to version 3 holds absolute names; relative ones come with version 4, which is not adopted. **A bucket restored elsewhere, or a prefix copied, has all files and no table.**
- Snapshots, bundles and archives take a prefix. They do not know which objects a table can read, and cannot say that one is missing.
- What engines offer: Iceberg's `rewrite_table_path` for Spark, a plan and rewritten metadata that somebody then copies; pyiceberg and DuckDB have nothing but writing all rows again.
- Compared, not taken: a new kind of root for tables (DF212's subject), and a container of its own (archives have index, repair and a reader without this program).

## What was built (zeros3.go 16zj4; OPERATIONS "Tables that move")
`zeros3 iceberg show|files|verify|clone|export|inspect|import|clean`, on a running server or a stopped store. No route, store format, feature or journal record is new.
1. **Closure:** every object that a table's snapshots can read, with role, size and SHA-256; the digest over these is the table's state.
2. **Clone** at another address by reference, one snapshot or all. Dropping or purging one table takes nothing from the other.
3. **Export** as one archive, with `-base` only what an earlier export lacks. **Import** where the table was, byte for byte, or elsewhere with metadata written anew.
4. **Relocation keeps what it does not know:** Avro records are cut into encoded fields, and only names and lengths are replaced. Position delete files get another dictionary, deletion vectors another footer.
5. **Publication:** staged (DF206), read through under the future names, then one transaction on the condition that nothing changed there. An increment needs exactly its base, checked by content.
6. `verify` compares metadata, lists, manifests and Parquet footers; `clean` removes what is not named, only with the catalog's metadata file.

## Held out (code/HOLDOUT.md, fixed before the fetch; raw/held.jsonl, raw/held.txt; medians of 3)
Spark writes yellow taxi trips in three generations: a month by payment type; another month under a second partitioning, with a tag; a month (in A with a new column), a merge-on-read delete and an update.
After each, the table goes to a second store at another address. Sums over the three; every result read by DuckDB (all rows, and one selective query) and equal to what Spark says of the source.

| | A: 2024-11 to 2025-01, 170 MB: wall s / CPU s | B: 2019-01 to 03, 338 MB |
|---|---|---|
| **export and import elsewhere** | **1.83 / 3.7** | **2.92 / 5.9** |
| export and import, same address | 1.68 / 3.3 | 2.86 / 5.6 |
| pin: snapshot, bundle, restore (same address only) | 1.78 / 3.7 | 3.26 / 6.9 |
| Spark's `rewrite_table_path` and a copy | 2.98 / 8.3, **third generation failed** | 3.25 / 8.4, the same |
| pyiceberg reads all, writes a new table, no history | 8.5 / 19.8 | 13.2 / 39.3 |
| a clone in the same store | 0.21 / 0.6, +0.5 MB | 0.20 / 0.6, +0.4 MB |

- Increments carry exactly the new files (1.000). Rewritten: 249 and 202 KB of 170 and 338 MB.
- Spark 1.10's procedure stops in all six rounds with `AlreadyExistsException` on a position delete file that two snapshots name.
- **Expectations.** Met: 1, 2, 5, 6, and a third of `again`. **Missed: 3**, half of Spark's time: 0.61 and 0.90 of it, though Spark's sum lacks the generation that failed (its first call also warms up; CPU is 0.45 and 0.71).
  One round of the integrated engine agrees (raw/confirm.jsonl).
  **Missed: 4**, rewritten bytes at most 1.1 of the new metadata: 1.45 and 1.28; the bound forgot that delete files lie among the data.

## Proof
- Tables of pyiceberg 0.11 and Spark 3.5/Iceberg 1.10 as fixtures: schema and partition evolution, tags, position deletes, deletion vectors, statistics, files added from elsewhere. There and back again, all manifests say what they said.
- Readers of the results: Spark, pyiceberg (which also goes on writing), DuckDB; pyarrow for 16 kinds of rewritten delete files; the archive's own Python reader without zeros3 (raw/cli.txt).
- Copies of the store at every step of a clone and an import: no table or all of it, and the command run again completes it. Other writers at each step refuse the commit. 13 exports that lie, 24 flipped bytes, every file of a base changed: refused.
- 48 of 48 planted defects are caught (raw/defects.txt), three of the integration among them, three only after the tests were made stronger. Both storage modes, race detector, 2.3 million mutated files (raw/tests.txt).

## Limits
- **Supported is not compliant:** this carries tables; it is no catalog, reads no rows and commits none. Version 4, encryption, names outside S3, and position deletes in ORC or with delta encodings are refused.
- Without a catalog's word the metadata file with the highest number counts; two with the same are refused.
- `verify` believes values inside Parquet files. A clone keeps no log of earlier metadata files. Files that a source expired stay at the destination until `clean`.
- One host and loopback: a slow link would favour what sends least, and that was not measured.

## Integration of DF212, DF213 and DF214
All three were READY on the common pin with released leases: c1d3175d, 9ce842e5, a364b37e. Each keeps its own report. Every line that a branch added was looked for in the result; what is missing are names (below) and joined table rows.
- **Allocations.** Sections 16ze2 (DF213), 16ze3 (DF214), 16zj4 (DF215), 16zz2 (DF212). **No store feature, root version, journal record or archive feature is new.** Discovery `tables` 1, `views` 2, `dataset` 1. Commands `table`, `iceberg`, `dataset changes|fetch|publish`,
  `view open -columns -where`, `view plan`. A view's lease with a selection has version 2.
- **Names.** Three of the four wrote types for the same specification. DF214's are `dsIce*`, DF215's `berg*`, DF212's `ice*`; `icePQColumn` was `pqColumn`. The reader of Parquet footers is one now (`pqFooter`, `pqReadMeta`); the writers of
  manifests stay two, since DF214's tables have to come out byte for byte the same each time and DF212's leaves are laid out otherwise.
- **Gap between two parts, closed:** a selection (DF213) of a tree that is a table (DF212) had the files of all its snapshots, so rows that were deleted came back. It has those of the current snapshot now. Files keep the names that columns had, so a column that was
  renamed is refused; its rows would have been missing without a word.
- **`iceberg` takes tables out of trees** (`s3://tree-ID`): files by reference to their chunks, each composed under its SHA-256. A clone of one reads all of it once.
- Producer sums changed for one function: the scan of the plan cache leaves DF213's facts alone. Cached plans are made again once.

`TestDF215GroupTables`: files of two writers are versions of a directory, are published, go to another server in two files under another name, become a native table that drops and renames, are collected, cloned, sent home, and are read through 78 conditions: 252 of 468 row groups are
kept, exactly those where DuckDB had found a row. `code/group.py` does the same with real months, read by DuckDB and pyiceberg at each of six places (raw/group.txt).

| | for whom | writes rows | delete files |
|---|---|---|---|
| `table` (DF212) | a table that this store decides, also for writers by the REST catalog | takes files | refused |
| `dataset publish` (DF214) | a directory that jobs write, readable as a table | no | none |
| `iceberg` (DF215) | tables of any engine, taken elsewhere | no | carried |
| `view -where` (DF213) | readers that know Parquet only | no | not applied: a table with them is not a selection's |

Not combined: field numbers in selections (they would find renamed columns), and increments of `iceberg export` cut at chunks rather than files.

## Gates (raw/gate.txt): both clean
Commit 980a08ff, engine 57fb5ab3; the commit after it holds only this report. A first start of `fast` stopped at a static check of the source map before any test was selected; the map was made again.
- `scripts/validate.sh fast`: exit 0, 287 s; 3193 selected, 2901 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 0, 1163 s**; 3653 selected, 3371 pass, 282 skip; natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips.
- Costs of the group's 55 new tests were added, no entry changed: 306 of the 3193 that fast selects have none (9.6%, limit 10%). Not run: race lanes beyond the named tests, root-qualify, qualify.
