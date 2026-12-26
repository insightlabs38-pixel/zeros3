# DF212: tables, snapshots of immutable Parquet files that other engines read and write

Contributor slot 1 to DF215, which integrates and runs the gates. Pin research/next b1a0a294 (DF208-DF211, engine 13e90f42). MB = 10^6 bytes, KB = 10^3.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback; pyiceberg 0.12.0, DuckDB 2.0.1. Used: DF150, 172, 178, 182, 184, 188, 197-199, 204, 208, 211 and the source; Iceberg's specification (version 2, REST catalog) and page on branching. perf-book was not consulted.

## What was missing (cost map on the pin)
- `dataset` makes views of single files, and a scope's snapshot (DF182) knows keys. **No root knew which files are one table**, their columns, partitions or states. A query listed a prefix and read the footer of every file: 217 requests and 163 MB
  for one day of set 1 below; DuckDB has to do that for a listing, whatever is cheap in the store.
- Iceberg tables in buckets work, but **their catalog is a second authority**: the pointer lies in another database, nobody holds the files that a snapshot names, and a copy of a bucket has other addresses.
- **Tested before anything was built: pyiceberg and DuckDB read a table out of the S3 name of a file tree on the pin.** So the store's own form could be the one that others read.

## What was built (zeros3.go 16zz2; ARCHITECTURE "Tables", OPERATIONS "Tables", PROTOCOL "Table endpoints")
1. **A table is a file tree**: `data/` with the files byte for byte, taken from any root by reference, and `metadata/` in Iceberg's form, version 2. One generation is one commit of the catalog. Retention, transfer, captures, owners,
   transactions and collection needed nothing new; **no store feature, root version or journal record is new**, and the pin serves and verifies such stores (checked).
2. **Changes** (`table commit`): files in and out by path or predicate, schema and partition evolution, branches, tags, rollback, expiry, conditions, one operation ID, all as one generation. They are planned while the tree's writer is held, so
   those that agree all succeed. Several tables, objects and volumes change together in a transaction.
3. **Manifests as leaves** of a two-level tree, sorted by partition and age, at most 64 KiB before compression. A change writes the leaves it touches; the others are named again. The next metadata file shares the last one's beginning.
4. **Identity.** Columns by field number; files without numbers by name, with a mapping the table keeps, and a name such files may mean otherwise cannot come back. A file's partition is proven from its footer. Types that no table has are named, not guessed.
5. **Plans** (`table files -where`, `Store.TableScan`): manifests by partition, then files by partition and bounds.
6. **`table import`** takes over an Iceberg table with its history; **a part of the REST catalog** lets pyiceberg and DuckDB create, append, overwrite and alter. A commit of theirs becomes a change of 2.; their files are proven and taken over.

| where the rows of files could lie | finds by | why not |
|---|---|---|
| map of the tree, or a scope catalog (DF182) | name, in few reads | a plan needs partitions and bounds: every footer again; no other engine reads it |
| one manifest a change, merged later (usual writers) | partition, after merging | the number of manifests grows with changes, and merging them writes them again |
| **leaves by partition** | partition | each change writes a leaf again, about 20 KB: see "missed" |

## Held out (code/HOLDOUT.md, fixed before the fetch; raw/held.jsonl; medians of 3 rounds)
Yellow taxi trips of six months as 221 files of a day each, 40 of them for stray days. L: objects and snapshots on the pin; P: pyiceberg with an SQLite catalog on the pin; T: here, the start of the command included.

| | L | P | T |
|---|---|---|---|
| table over the first 104 files, ms / KB written | 10 / 12 | 847 / 70 | **35** / 253 |
| one day added, ms / KB | 2 / 3 | 101 / 40 | **10.4 / 37** |
| one day replaced, ms / KB | 4 / 6 | 276 / 138 | **11.7 / 50** |
| one day removed, ms / KB | 4 / 3 | 116 / 129 | **10.2 / 44** |
| DuckDB, one day: ms, MB read, requests | 49, 163, 217 | 17, 2.0, 6 | 19, 2.0, 5 |
| 75 snapshots expired, ms | - | 331, files stay | **33**, files go |
| store after gc and repack, MB | - | 352.0 (orphans deleted by hand) | 351.7 |

L's numbers are for a list of keys, which is all it has. One more round on the final engine (raw/confirm.jsonl) gave the same but for the query, which took 1.28 of P's time. Every compared state was equal: head, tag after expiry and after gc, and in T ten snapshots before it in each round.
Set 2, 60 files of NOAA's daily weather whose partition ELEMENT is only in the path: one change of 59 ms (beside other work); pyiceberg and DuckDB show the column in table and fork; a term on it leaves one file of 60.

**Expectations.** Met: 1, 3, 4 (query time 1.09 of P's, bound 1.1), 5, 6, 7. **Missed: 2**, a day added grows the store as much as P's does (0.93, expected a third): 22 KB of leaf, 6 KB of metadata file, 2 KB of list and about 16 KB of the tree's own nodes.
P writes a small manifest instead and its whole metadata file; its manifests pile up. The table over 104 files writes more than P, since short chunks and the tree's rows are written.

**What the held-out sets changed** (engine 0a270dc9 was frozen first; the runs are on eb1027fb; the final one, 8027cfc7, adds bounds for foreign files). The table took over from the first file that a column is never null, because DuckDB says so of any file without nulls, and refused the second file. With `-merge-schema`
`Airport_fee` would have become a second column beside `airport_fee`. A trial round showed that short chunks of the files were copied, 41 KB a file; they are named now. pyiceberg's schema needed the same care about nulls.

**Scale** (synthetic, raw/scale.jsonl): files of 20 columns in 400 days, in process.
| files | manifests | one file added: ms, KB stored | one file removed | plan of one day, cold: ms, manifests read | plan of all, cold / warm, ms | expire 65 snapshots, ms |
|---|---|---|---|---|---|---|
| 1000 | 11 | 5.0, 34 | 6.6 ms | 2.6, 1 | 7.6 / 1.5 | 83 |
| 40 000 | 398 | 7.1, 52 | 20 ms | 3.3, 4 of 395 | 240 / 38 | 384 |

## Proof
- **A model that knows only files, rows and partitions**: random histories with branches, tags, rollback, expiry, forks, five partition forms and reopening, with leaves so small that they divide and join all the time. Every state, each snapshot's own entries, and nine predicates a step.
- A table of pyiceberg with its own account of each state (testdata/df212). pyiceberg, DuckDB and fastavro on the engine's tables (raw/readers.txt). Hashes and transforms against the specification's values.
- Copies of the store at every step of a change, reopened: before or after, and the same change completes once. Eight writers beside someone who edits the tree. Race detector and two fuzz targets: nothing.
- 50 of 50 planted defects are caught (raw/defects.txt), 11 only after the tests were made stronger. The fuzzers and what they led to: schemas of foreign files whose types contain themselves or multiply without end are refused.

## Limits
- **No delete files.** DuckDB's `DELETE` and `UPDATE` are refused; tables that have them cannot be imported. Format versions 1 and 3, ORC and Avro files (except in imported tables), views and namespaces of several levels are not known. Spark and Trino were not tried.
- A file must hold one partition. Files without footer statistics (the green taxi files have none) can be in tables without partitions only, or on the sender's word.
- All changes of a table wait for each other; one took about 10 ms here. A plan of the whole table decodes every manifest once.
- A tree that was forked without `table fork` keeps the first table's addresses until its first change. Whoever edits `data/` or `metadata/` of the tree itself can break the table; `table check` finds it.
- `remove_where` takes whole files. NaN is not counted: a column of doubles never proves that all rows match.
- One host, one virtual disk, copies at hooks, no power loss.

## For DF215
- **Taken:** section 16zz2, routes `/_zeros3/v1/table/` and `/_zeros3/v1/iceberg/`, discovery `tables` 1, command `table`, field `table` of a transaction's root and `tables` of its answer, buckets' prefix `_tables/`, `testdata/df212`, import `math/big`. No store feature.
- **For DF213 (reading):** `Store.TableScan(id, TableScanOptions{Snapshot, Ref, AsOf, Where})` returns the files, the schema of that state and `entry`, the manifest's row with bounds by field number. `tableMetadata.match(pqInfo, schema)` says which field each column of a file is, also for files
  without numbers; `pqRead` reads a footer. An identity partition may be a column that the files lack: its value is `entry.part`. Predicates: no comparison holds for NaN.
- **For DF214 (changes):** entries with status added or deleted and the snapshot's number say what a snapshot did; `tableMetadata.ancestors` is the line. Everything is Iceberg's form already, so an export is a copy with other addresses (`rebase`).
- **Shared code that changed:** `FileTreeApplyOptions.plan`, `FileTree.clean` (a commit that folds), `treeRefs` has a least length, `authenticateHeader` computes a missing body digest below the catalog's path only, `Transact` plans tables before its checks.
- The source map is regenerated (one new row in srcmap.py), STDLIB.md has `math/big`. **Not regenerated:** the producers' source stamp (three TestDF45 tests fail until then; all digests are the pin's), `deps-proof.txt`, test costs (seconds in raw/tests.txt). **No gate was run**, by assignment.
