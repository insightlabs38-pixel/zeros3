# MA4272: one Size lookup per immutable structured CAS component

The bounded structured getter now reuses its first Size result for the
declared length, general cap and actual read; generic getters remain
on their previous route. The structured 32 MiB sentinel, missing
object error, mismatch and digest checks are unchanged. Strictly a
second metadata lookup reduction, not fewer data reads or network calls.

Across three preferred Parquet and two native RocksDB SST fixtures,
the isolated exact typed replay used 778 → 389 Size callbacks and the
same 389 component reads. Exact signed replies, nine differential error
cases and real loose/sealed controls passed normal and race. Unsupported
Pebble v7 and all-Gzip Parquet keep their existing fallback paths.

On each 128-component physical batch, loose allocated 960,216 →
896,728 bytes (−6.6%) and sealed stayed 757,984. Elapsed results
did not show a speedup: two of six loose and one of six sealed paired
wins, with background scheduling and initialization variation.
No broad latency or adoption claim; keep the clean patch for future
work. Both Linux builds and exact forward/inverse qualify this isolated
artifact. Before default integration, repeat under a mixed real source
workload and ensure there is no transition or failure-order regression.
