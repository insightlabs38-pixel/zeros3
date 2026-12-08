# MA639: exact closed-file stat allocation effect

All 120 profiled native A/A/candidate arms retained exact physical accounting and written page readback. On the dedicated 768-file pressure block, full-rate allocation profiling attributed 1,887,808 → 1,141,504 bytes (−39.5%) and 12,940 → 9,352 allocations (−27.7%) to reconciliation. One FileInfo object removed per closed-file receipt; open descriptor and filepath/syscall path allocation are unchanged. Whole experiment allocations including the larger fixture were only −2.1%; not a general remote workload percentage.

Native put median CPU0 went 11.01/11.31 ms base/alias → 12.66 ms; CPU8 10.97/11.37 → 10.75 ms. Required scan medians CPU0 3.18/2.90 → 3.03 ms, CPU8 3.58/3.13 → 2.86 ms. Do not claim CPU or latency improvement. Exact-path regression and composed source qualifications queued; this is not yet selected.
