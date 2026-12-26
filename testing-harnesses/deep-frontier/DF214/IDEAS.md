# Beyond DF214

- **Rows, not files.** A file that was replaced in place is read again as a whole. Two versions of it, compared by their pages (DF172's cuts make equal pages equal chunks), would give position deletes and a small file of new rows, in Iceberg's own form, for a table that
  consumers follow row by row.
- **Format 3** has a type for columns without a type and nanoseconds: pyiceberg could read what it refuses now. Its row lineage would need IDs that stay the same when the same table is made again.
- **The way back**: what an engine commits to a branch of a published table becomes the next capture of the dataset, files of its own included. The dataset would then have two ways in, and needs a rule for who comes first.
- **Puffin files with sketches** of distinct values per column, made once per content from dictionaries and kept by SHA-256: a rewrite of the metadata would never read a file twice, whichever table has it.
