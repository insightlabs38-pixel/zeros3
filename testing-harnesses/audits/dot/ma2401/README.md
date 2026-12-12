# MA2401: bound solver snapshots by the actual partition

The current solver copies the full selected-option vector before every movable partition and several group starts. Restoration reads only the entries in that partition. In a many-partition solve this can copy graph-scale bookkeeping per partition. Keep the evaluation's own full vector and all its global reads; make only the temporary rollback snapshots proportional to the ordered partition, indexing them by local ordinal. Preserve all objective comparisons, move ordering, outside dependencies and solver branches. Compare exact applied record outcomes, surviving reads and deep verification on real multi-history stores. Measure copied slots explicitly before treating allocation or one timing as whole-pass evidence. The one-giant-partition control shows overhead when there is no copying saving.

## Scope guard

For graph size N, partition sizes n_i and snapshot counts q_i, payload bytes copied are 4N times the sum of q_i today, versus 4 times the sum of n_i q_i with local copies. This is aggregate transient traffic, not retained memory or peak RSS. It is unchanged for a one-partition graph. A later clean candidate may fast-copy an exact contiguous slice for sorted unique partitions; do not infer an end-to-end speedup from that observation. Independently, the current/local solver modes never restore their saved vector, and group starts with no eligible option never need a snapshot. Measure those independently before combining possible savings.

Compare authoritative records directly as sorted serialized bytes, not a truncated fingerprint. Report the full framed SHA-256 as a receipt in addition to the equality comparison.


## Result

At six real four-version histories (24 nodes, six partitions), copied rollback slots dropped from 864 to 144. At 24 histories (96 nodes, 24 partitions) they dropped from 13,824 to 576. In both stores the full sorted serialized authority records, restored objects and deep verification matched. These are respectively 83% and 96% reductions in this copying, not in optimizer allocations. The larger whole optimize allocated approximately 763–764 MB in both arms; avoiding ~53 KiB of rollback copies there is too small for a measured end-to-end CPU claim.

In the 65,536-node microbenchmark, snapshotting a 64-node partition allocated 256 bytes instead of 262,144. A whole-graph partition allocated the same 262,144 bytes and gathering was slower (median 121 vs 86 microseconds). MA2404 retains a bulk-copy path for sorted contiguous members, including the single giant partition, and independently qualifies the local snapshot patch. The extra idea of skipping unnecessary snapshots is not included.


The follow-on MA2404 qualification exercised a minimum-gain rollback that the two measured histories did not enter. Its standalone generator corrects that additional call site before full qualification. Treat MA2401 as a scoped measurement, not an applicable patch.
