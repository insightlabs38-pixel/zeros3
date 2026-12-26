# Ideas beyond DF215

- Delta Lake and Hudi tables have relative names for data, but logs of their own: the same closure, state and increments would need another reader and hardly any relocation.
- An export for several bases at once, for one table that goes to many stores.
- A follower: import each new generation when a catalog announces it, with the state as the only thing that has to be agreed on.
- Selections of tables by field numbers, with `initial-default` and renamed columns resolved, so that a reader of plain Parquet gets the names of today.
