# LR1014: capacity from compressed data is strongly corpus-specific

The [PVLDB Dual-Density study](https://www.vldb.org/pvldb/vol20/p748-laspias.pdf)
admits groups that reach at least 2× compression. We round-trip DEFLATE-1
on each simulated 32 KiB content chunk and hold a fixed 16-shard CLOCK
and two-touch door. Test raw cache, eligible compressed retention,
and promotion after the first compressed hit. 225 capacity/workload
cells. No cache implementation, CPU, or device-latency measurement.

- Neither public checkpoint family has any eligible chunks (0/530 OLMo,
  0/546 Pythia). Real Parquet has 42/132; constructed SQLite 320/320.
- Mixed medium reuse at 8 MiB: estimated lower-tier bytes 57.38→46.34 MB
  with compressed retention, but this adds 21.17 MB of cache-hit decode
  output. Promotion prices 48.94 MB below with 4.16 MB of hit decode.
- On small-budget SQLite hot reuse, 2.10→0.67 MB estimated lower-tier
  bytes requires 41.94 MB of decode output. Compression ratio alone
  therefore does not establish a useful local-cache trade.

Reusing already available compressed bytes is a favorable assumption;
actual pack codec, cache purges, admission/expiry and I/O latency may
reverse selection. No universal compressed-cache default. Consider
native remote-backed measurements only where avoided reads justify
CPU and controls are otherwise equal. Reproduce: `bash lr1014/run.sh`.
