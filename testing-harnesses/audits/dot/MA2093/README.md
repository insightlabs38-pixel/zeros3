# MA2093: live heap for exact-width compiled offsets
Use the same 77 real release-derived programs from MA2087. In a
single binary compile 96 copies of the catalog (7,392 programs) in
each alternating arm. Force wide exact offset storage or allow the
narrow representation. Keep all programs alive across two GC passes,
validate exact operation materialization in each arm, and measure
incremental `runtime.MemStats.HeapAlloc` (not process RSS).

Median charged bytes: 13,119,168 → 11,901,504 (−9.3%).
Median live heap delta: 13,759,856 → 12,485,136 B (−9.3%).
All three pairs agree closely. This does not include a store's full
working set or capacity-tier behavior; MA2090 reports mixed native
cache hits across budgets despite the reliable footprint reduction.
