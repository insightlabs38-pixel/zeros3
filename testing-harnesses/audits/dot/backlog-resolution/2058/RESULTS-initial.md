# Native exact O(1) remote read-index recency

All original normal, focused race (including real duplicate cold misses and concurrent verified hits), producer identity, zero-fuzz replay succeeded. Exact standalone Git blob 1bc0480bf79cd120eb8b4b626e613d205916bf0e, SHA-256 6db2d771d0dc83322af63586f62f3c18e1a7365ad1ec61541d4b1c7bd39de44b. Exact parsed native index objects/entry bytes, ordered eviction/charge at every step, and unchanged invalid digest fallback. Controlled actual native stubs, not remote throughput.

Four alternating pairs, process CPU ms for 32,768 hot calls:
| Paths | Tail stock→candidate | Rotating stock→candidate |
|---:|---:|---:|
|16|5.704→1.776|2.131→1.778|
|512|101.616→1.265|11.079→1.916|
|4096|1613.963→1.482|101.932→4.365|

Zero timed hot allocations both. Cold fill 16/512 near parity (0.188→0.212ms, 2.435→2.551ms); 4096 median CPU 34.259→66.009ms with two particularly slow candidate arms (99.5 and 160.4ms), which could reflect noisy host or genuine admission cost. Candidate 4096 allocated bytes 3,726,872→3,697,592, allocation calls 32,830→41,007 (two list allocations per entry). Same charge semantics, no tighter capacity. Strong hot result and correctness, but defer final acceptance until exact same-source cold-fill holdout 2064 resolves magnitude and direction. No checked full-remote workload claim.
