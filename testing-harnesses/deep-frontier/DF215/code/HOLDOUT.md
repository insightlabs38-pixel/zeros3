# Held-out plan, written before the files were fetched

Development used green taxi trips of 2024-11 to 2025-02 and yellow ones of 2023-01.

- **A:** yellow taxi trips of 2024-11, 2024-12 and 2025-01 (the last has a new column). **B:** yellow trips of 2019-01, 2019-02 and 2019-03.
- `lab.py`: Spark 3.5 with Iceberg 1.10 writes three generations: a month partitioned by payment type; another month under a second partitioning, with a tag; a third month,
  a merge-on-read delete and an update. After each one the table goes to a second store at another location.
- Ways: `table` (export with the last export as base, import elsewhere), `exact` (the same file to the old name), `prefix` (the pin: snapshot, bundle, restore; old name only),
  `spark` (Iceberg's rewrite_table_path and a copy of what it lists), `again` (pyiceberg reads all and writes a new table; no history). Three rounds, one after another, nothing else runs.
- Each result is read by DuckDB, all rows and one selective query, and compared with what Spark says of the source.

Expected:
1. All results equal; `verify -deep` finds nothing.
2. An increment carries at most 1.02 of the bytes of the new files.
3. `table` takes at most half of the wall time of `spark`, and at most a third of `again`, summed over the generations.
4. Rewritten metadata and delete files are at most 1.1 of the new metadata's bytes, all generations summed.
5. The clone takes under 1 s and the store grows by less than 2 % of the table.
6. `exact` with its export is at most 1.2 of the wall time of `prefix`; the files are within 3 % of the bundles' size.
