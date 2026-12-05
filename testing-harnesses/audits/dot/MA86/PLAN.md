# MA86: Aggregate replay limits and exact SST ranges

Active. Explicitly closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, contiguous lines 123106–124265 (shared replay budget and capability classification through the complete initial SST encoder/restart discovery). No changes to protected branches. Optional prior same-wire audit patches are applied only in scratch.

1. Preserve every cap and the read/verification ownership of publication floor and replay reporting. Measure whether a read-only replay report can reuse already verified closure facts within the same transaction; no global facts cache or removed required durability proof.
2. For exact SST ranges, locate first physical block and logical group without building a full offsets array, avoid copying uncompressed payload solely to attach a trailer, and handle exact short writer counts. Compare real LevelDB/RocksDB/Pebble bytes, physically read components, tail/cross-boundary and wide ranges, archive recipe equality.
3. Reduce restart-copy allocations and redundant block walk work only after proving same restart/framing/key results. Explore initial SST grouping and encode/cutter ownership. Use multiple authentic table producers and held-out parameters; retain negative outcomes.
4. Keep unsupported codec/data framing and all malformed input refusals unchanged. MA87 resumes at DF40 line 124266, the SST family and footer reader, unless a newer explicitly closed pin is mapped.
