## DF212 IDEAS (056f71667bdd25eea45dda7eed78e3eca10b4ad6)

# Beyond DF212's mission

- **Delete files of a table's own.** Position deletes as sorted rows of the tree beside a data file, rendered as Iceberg delete files (or deletion vectors of format version 3) when a reader asks. DuckDB and Spark could then change rows.
- **Partition statistics out of the pages.** Files without footer statistics (the TLC files of 2024 have none) could get bounds from the decoded column once, by the reader that DF213 builds.
- **Materialized joins of two tables' snapshots** as a stage (DF206) that follows both by their `snapshot-log`: a transaction already publishes two tables and an object at one instant.


## DF213 IDEAS (f46ae7896e1053a88bb37e7a5e964a79f8166114)

# Ideas beyond DF213

- Ranges of rows inside a row group: facts per block of rows, handed to readers that take row selections (arrow-rs, DataFusion). A Parquet file cannot say it, so it is another interface.
- Facts for other formats in the CAS, by the same key: Zarr and TensorStore chunks, columns of CSV objects, tensors by norm.
- A planner that proposes how to rewrite a table (sort order, row group size) from the facts and the conditions that were asked, and says what it would save before anything is written.
- Facts signed with the commitment they belong to, so that a client can use them against a copy of the content elsewhere.


## DF214 IDEAS (d8e04b18b4c18384139bdc3f4ed98f7f6e59c205)

# Beyond DF214

- **Rows, not files.** A file that was replaced in place is read again as a whole. Two versions of it, compared by their pages (DF172's cuts make equal pages equal chunks), would give position deletes and a small file of new rows, in Iceberg's own form, for a table that
  consumers follow row by row.
- **Format 3** has a type for columns without a type and nanoseconds: pyiceberg could read what it refuses now. Its row lineage would need IDs that stay the same when the same table is made again.
- **The way back**: what an engine commits to a branch of a published table becomes the next capture of the dataset, files of its own included. The dataset would then have two ways in, and needs a rule for who comes first.
- **Puffin files with sketches** of distinct values per column, made once per content from dictionaries and kept by SHA-256: a rewrite of the metadata would never read a file twice, whichever table has it.


## DF215 IDEAS (803c30ed3913bd129d67d4acf2c1a57372a9b461)

# Ideas beyond DF215

- Delta Lake and Hudi tables have relative names for data, but logs of their own: the same closure, state and increments would need another reader and hardly any relocation.
- An export for several bases at once, for one table that goes to many stores.
- A follower: import each new generation when a catalog announces it, with the state as the only thing that has to be agreed on.
- Selections of tables by field numbers, with `initial-default` and renamed columns resolved, so that a reader of plain Parquet gets the names of today.

