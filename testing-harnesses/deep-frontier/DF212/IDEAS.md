# Beyond DF212's mission

- **Delete files of a table's own.** Position deletes as sorted rows of the tree beside a data file, rendered as Iceberg delete files (or deletion vectors of format version 3) when a reader asks. DuckDB and Spark could then change rows.
- **Partition statistics out of the pages.** Files without footer statistics (the TLC files of 2024 have none) could get bounds from the decoded column once, by the reader that DF213 builds.
- **Materialized joins of two tables' snapshots** as a stage (DF206) that follows both by their `snapshot-log`: a transaction already publishes two tables and an object at one instant.
