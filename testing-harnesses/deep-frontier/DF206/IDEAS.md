# Beyond DF206

- **Reading a stage as if it were committed.** A view that takes staged names from the stage and all others from the base would let the application's own tests run against the next release before it is decided.
- **Stages between servers.** A stage is a bucket, snapshots and forks; sent to a replica and checked there, both servers could commit the same `prepared` within one round trip of each other.
- **Compaction as a stage.** A rewrite of many small objects into few (Iceberg's rewrite) is a stage whose result is equal by content; its conflicts could be checked by the rows it read, not only by the names that it replaces.
