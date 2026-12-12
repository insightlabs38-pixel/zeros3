# MA1905: Qualify the streamed MA55 tombstone reader on DF79

The exact older [MA55](../MA55/) hunk applied at zero fuzz on DF79 with
only a line offset. Retained the proven 16 KiB scratch. Each input
still has exact size, complete SHA-256, order, and ordinal validation;
the typed ID array is installed only after all checks pass.

[MA1900](../MA1900/) found 15.28→2.11 MB of cumulative allocation at
524,288 IDs, versus 4.20 MB for dual presizing. These are reader-phase
results. The standalone patch supersedes MA1899 for independent
integration; never apply both.

Five focused and four race checks (including actual refresh,
reactivation, and compaction), producer stamp equivalence,
zero-fuzz reconstruction and both Linux builds passed. The
durable writer and similarity ranking are untouched.
