# MA1833: reuse two raw staging slots across output packs

Native test-only successor to MA1828 on DF79. Each input pack has 768 raw
64 KiB records and each run carries 576. Compare allocating the two slots
per output with reusing them during this one exclusive carry, releasing
them before the final publication stage. Alternate order in two fresh
process rounds per corpus; preserve single-output controls.

| Three-output run | Per-output slots | Shared across outputs |
|---|---:|---:|
| Independent total allocated | 31.76 MB | 15.74 MB |
| Go-source total allocated | 31.89 MB | 15.08 MB |
| Both, cumulative slot allocations | 25.18 MB | 8.39 MB |

The single-output arm keeps its existing 8.39 MB of slot allocations.
All 16 runs copied 576 records and had matched output lengths between
arms (37,788,144 B in three outputs; 37,787,984 B in one). All 48 signed
post-reopen ranges matched. Fresh-process RSS baselines and timings
varied, and some multi-output runs were slower; this is an allocation
result, not a peak-RSS or speed claim. Still need a clean combined patch
test for cancellation and variable-sized batches.

Reproduce from MA1828's generated DF79 source with the adjacent launcher,
test, generator, signed fixture helper and LR596 corpus.
