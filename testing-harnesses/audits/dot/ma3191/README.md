# MA3191 · Warm optimizer cache reads benefit from reusing DEFLATE state

The DF95/96 owner already pools the writer, but each cache hit made
a fresh DEFLATE reader. A reset pooled reader avoids that workspace
allocation. Clear its input reference before returning it so a small
pool does not retain whole compressed entries. CRC, decompressed
size limits, stored bytes and cache admission remain unchanged.

| Warm graph family | Median allocation ratio | CPU ratio | Elapsed ratio |
|---|---:|---:|---:|
| curl 8.23→8.24 | 0.650× | 0.740× | 0.787× |
| libarchive 3.8.8→3.8.9 | 0.626× | 0.837× | 0.871× |

Four interleaved pairs per family, eight real changed source members
per store. Every warm graph was bit-identical by graph digest and
had the same native option/feature hit counts, with zero re-encodes.
All pairs reduced allocation, CPU and elapsed in this hot workload;
there is no cold or end-to-end optimizer speed claim. 48–50 and
68 reader resets were observed per treated graph respectively.

The original adjacent CMake pair was outside the predeclared modified
64–256 KiB selection band; the checked curl and ordinary exact
tests were retained from that invocation. The independent libarchive
run supplied the other eight arms. Standard exact and restart checks
also passed under race. MA3195 separately stamps and qualifies the
reader-only change.
