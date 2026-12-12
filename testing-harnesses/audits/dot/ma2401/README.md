# MA2401: bound solver snapshots by the actual partition

The current solver copies the full selected-option vector before every movable partition and several group starts. Restoration reads only the entries in that partition. In a many-partition solve this can copy graph-scale bookkeeping per partition. Keep the evaluation's own full vector and all its global reads; make only the temporary rollback snapshots proportional to the ordered partition, indexing them by local ordinal. Preserve all objective comparisons, move ordering, outside dependencies and solver branches. Compare exact applied record outcomes, surviving reads and deep verification on real multi-history stores. Measure copied slots explicitly before treating allocation or one timing as whole-pass evidence. The one-giant-partition control shows overhead when there is no copying saving. Pending.

## Scope guard

For graph size N, partition sizes n_i and snapshot counts q_i, payload bytes copied are 4N times the sum of q_i today, versus 4 times the sum of n_i q_i with local copies. This is aggregate transient traffic, not retained memory or peak RSS. It is unchanged for a one-partition graph. A later clean candidate may fast-copy an exact contiguous slice for sorted unique partitions; do not infer an end-to-end speedup from that observation. Independently, the current/local solver modes never restore their saved vector, and group starts with no eligible option never need a snapshot. Measure those independently before combining possible savings.

Compare authoritative records directly as sorted serialized bytes, not a truncated fingerprint. Report the full framed SHA-256 as a receipt in addition to the equality comparison.
