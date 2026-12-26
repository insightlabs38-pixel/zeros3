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
  **Missed: 4**, rewritten bytes at most 1.1 of the new metadata: 1.45 and 1.28; the bound forgot that delete files lie among the data.

## Proof
- Tables of pyiceberg 0.11 and Spark 3.5/Iceberg 1.10 as fixtures: schema and partition evolution, tags, position deletes, deletion vectors, statistics, files added from elsewhere. There and back again, all manifests say what they said.
- Readers of the results: Spark, pyiceberg (which also goes on writing), DuckDB; pyarrow for 16 kinds of rewritten delete files; the archive's own Python reader without zeros3 (raw/cli.txt).
- Copies of the store at every step of a clone and an import: no table or all of it, and the command run again completes it. Other writers at each step refuse the commit. 13 exports that lie, 24 flipped bytes, every file of a base changed: refused.
- 45 of 45 planted defects are caught (raw/defects.txt), three only after the tests were made stronger. Both storage modes, race detector, 2.3 million mutated files (raw/tests.txt).

## Limits
- **Supported is not compliant:** this carries tables; it is no catalog, reads no rows and commits none. Version 4, encryption, names outside S3, and position deletes in ORC or with delta encodings are refused.
- Without a catalog's word the metadata file with the highest number counts; two with the same are refused.
- `verify` believes values inside Parquet files. A clone keeps no log of earlier metadata files. Files that a source expired stay at the destination until `clean`.
- One host and loopback: a slow link would favour what sends least, and that was not measured.
