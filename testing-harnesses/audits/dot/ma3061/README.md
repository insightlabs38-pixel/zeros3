# MA3061 · Split anchor columns help misses, not all matched reads

All 8,388,608 anchor cells, matched programs and wide fallback
controls were exact. The split reduced build allocation by 25%.
Unlike interleaved cells, it also improved the compressed release
lookup lanes, where few probes needed the colder high tag. Those
lookup CPU medians fell 17–48%, with A/A variability.

Two unpacked controlled-edit loc=0 cases regressed 24% and 33%;
one positive build case regressed 30%. That misses the global CPU
gate. Keep the wide default and retain the split as an exact
memory/negative-lookup option for a demonstrably constrained
workload. No windowed input or recycled-table change.
