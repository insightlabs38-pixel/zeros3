# MA2049: isolate native read-ahead in actual signed archive paths
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Private per-test remote-store switch; same exact archive versions,
1 MiB memory cache, no persistent cache. 48 signed waves alternate
the stock and disabled controls at 0 and 30 ms fixed backend delays.

- Sparse: no readahead triggered; both families' backend byte and
  GET counts identical with the control.
- Clustered curl: also unchanged. Clustered zstd: stock 2 readahead
  windows; disabling cut backend bytes 1,458,176→1,327,104 (−9.0%)
  at identical 29 GETs, independently of the delay.
- Whole: neither family changed bytes. GET partitions and elapsed
  time varied under the same byte totals.

Both delay lanes had exact current responses. Zstd clustered saved
wire but the other five shape/family combinations did not. Delay
and pair variation prevent a p95 claim. This does not justify a
global change, and it explains the demand-only estimate discrepancy
for one observed family. It does not try to distinguish path/format
labels in a product policy.

Use LR642 helper, pinned LR631 corpora, and the diagnostic generator.
Run TestMA2049ServingReadaheadIsolation in the temporary pinned engine.
