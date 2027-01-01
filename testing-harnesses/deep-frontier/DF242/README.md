# DF242: Iceberg row-level deletes for external consumers

Contributor slot 3 of DF240-DF243 (DF243 integrates). Pin research/next 04a60687 (tested source 50c87e6e). Host 4 vCPU, 15 GiB, Go 1.27.5.
Clients: Spark 3.5.7 with Iceberg 1.10.0 (SQL and the Java API through py4j), pyiceberg 0.12.0, pyarrow 27.0.0 (raw/data.txt).

## Selection
The owner's supplementary item: DF212 refused delete files, DF215 carried them, DF213's selections could not apply them. On the pin
(code/probe_pin.py, raw/probes/pin-on-pin.out) Spark could not use the catalog at all: its signer sends the body digest in base64 and
signs a namespace path encoded twice. With that fixed, Spark's DELETE/UPDATE/MERGE in merge-on-read were refused (400), so every row
change rewrote whole files. Compared and set aside: a restic REST backend and NBD over TCP (STATE.md).

## What changed (sections 16zz2, 16ze2; no new store feature, format, root kind or journal record)
- **Signing below the catalog**: a base64 `x-amz-content-sha256` is compared with the body and signed as sent; a path with `%` may be signed
  encoded twice. A metadata table name (`t.files`) answers 404, so Spark reads metadata tables itself.
- **Delete files in tables**: manifests of content 1 with position and equality deletes (fields 135, 143), from the catalog or `add_deletes`.
  Each is proven when it comes: a position file names live data files of the branch (or of the commit) in one partition, not removed;
  equality columns exist with compatible types and the partition is given. Data files keep the writer's sequence number.
- **Reading by Iceberg's rules**: plans name each data file's deletes (sequence numbers, partition, referenced file, path bounds); summaries
  and `check -deep` count and read them; removing a data file takes the position files that name only it.
- **Moving**: forks, `iceberg import` + `table import`, and catalog commits that name files still under the writer's staging address write
  the paths in position files anew (DF215's mapping); expired metadata of a catalog commit stays until the next change (Spark reads it).
- **Selections** of such a table leave out row groups that are deleted whole and write anew, without the deleted rows, those deleted in
  part (flat columns: plain, dictionary, RLE, byte stream split, the three delta encodings; codecs as selections read).

## Evidence
- **Spark and pyiceberg** (raw/probes): DELETE/UPDATE/MERGE in merge-on-read, `all_delete_files`, `rewrite_position_delete_files`,
  `rewrite_data_files`, `expire_snapshots`; results equal before and after, deep check clean. Equality deletes by Iceberg's Java API.
  A Spark table with deletes imported from DF215's fixture reads 277 rows in source, native table and fork. Selections equal Spark's rows.
- **OWID COVID-19** (429k rows, 67 columns; code/lab_owid.py, raw/lab_owid.jsonl, 3 interleaved rounds, medians): a retraction, a
  correction and a revised week by MERGE take 0.63 / 0.40 / 0.93 s and write 61 / 49 / 147 KB in merge-on-read, against 2.26 / 1.21 /
  2.02 s and 8.3 / 3.3 / 3.0 MB in copy-on-write (the pin's only way). Both end with the same 395,311 rows and digest in Spark, pyiceberg
  and a selection (173 rows, equal to Spark's). Reads cost more with deletes: Spark 0.28 against 0.16 s, pyiceberg 0.15 against 0.07 s,
  selection 1.6 MB against 0.17 MB (5 row groups rewritten, plain).
- **Tests** (zeros3_df242_test.go, raw/tests.txt): TestDF242Columns (parquet-testing files against pyarrow), Positions, Rules, Deletes,
  Selection, Catalog, Signing, about 0.3 s together; FuzzDF242Flat (5 min, 395k inputs, no failure). With DF212-DF218 and SigV4 tests: PASS.
- **Planted defects** (code/defects.py, raw/defects.txt): the first pass caught 8 of 16. Four scan-rule defects hid behind each other (a
  referenced file and path bounds both exclude), one refusal behind a later one, one row count behind decoding; TestDF242Rules and sharper
  checks were added. The final pass on the candidate caught 17 of 17. One mutant is equivalent (an unchecked base64 digest is refused by the later payload check).

## For DF243
Seams: TableAddDelete, TableDataFile.Deletes, TableSelected rows_deleted / row_groups_deleted / row_groups_rewritten. No conflicts with
research/df240, df241 or df243 (git merge-tree, 2026-12-31). Contributors ran no validate.sh suite; new tests are in raw/tests.txt.

## Limits
No deletion vectors (version 3); position files above 256 MiB are refused (read whole); a selection refuses repeated columns in a row group
it writes, equality deletes by other-typed or nested columns, and more than 64 MiB of deletes. No CLI for `add_deletes` yet. Position
deletes that a catalog writer leaves dangling are kept. DuckDB could not be tried (its extensions could not be fetched here).
