# MA2763: read only the unindexed append suffix

A separate shared reader already tracks the last parsed byte, but
on growth reads the entire active file before parsing that suffix.
Read from the last *valid* frame, not the last observed file size
(which can contain an unfinished frame). Preserve whole-file reads
on shrink and absolute locations/diagnostics.

All 36 native paired runs republished exact authority records
through another open store; new frames, final group bytes and
reopened records were exact. The small and wide controls crossed a
real seal/new-file boundary. A separate test checked each legitimate
partial-append length with absolute offsets far into a group.

| Workload, 192 refreshes | Tail bytes returned, stock → suffix | Go allocation | Paired CPU |
|---|---:|---:|---:|
| 1 MiB target, single record | 155,152,704 → 18,048 | 383.3 → 1.0 MB | 0.013× |
| 64 KiB target, four records | 6,511,364 → 97,680 | 15.9 → 0.79 MB | 0.227× |
| 1 MiB target, 32 records | 126,565,349 → 988,899 | 289.5 → 6.82 MB | 0.077× |

All six pairs per lane improved. Numbers include only the shared
reader refresh, not write/fsync, whole-store open, or S3 request
timing. Tail bytes are those returned to this path, not cache
misses or physical reads. The intended safe scope is derivation
of an already-known suffix; preserve the durable format and all
publication/fence behavior. A separately sealed patch follows.
