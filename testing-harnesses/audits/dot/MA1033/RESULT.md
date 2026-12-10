# MA1033: reuse estimates and avoid materializing unchanged refinements

Integrated DF65/66 097a411. Use the saved estimate's literal count in the native graph. Retain the incoming op slice until a refinement actually changes it, and reuse an eight-op scratch buffer while matching literals. Read-only borrowed inputs and new output storage on any semantic op change. Distinct operation shape and null/control cases retained in the test.

- Graph A/A, ranking-count-only, lazy-only and combined across three real archive-derived cohorts, three runs each. All 90 dry/apply core graph receipts matched exactly (same options, encodes, chosen states, changes and applies); all 225 signed 4 KiB reads and reopened logical contents matched. Each optimizer invocation actually reached five ranked rows and fifteen refines.
- Isolated 1,024-op copy-only refinement: 19.8–22.3→2.3 µs and 57,344→0 B. Few misses: 88.1–88.4→53.5 µs and 62,848→0 B. Mixed hits/misses: 122,880→57,344 B; no timing gain. Literal misses only: 122,880→0 B, ~1.15 vs 1.24–1.30 ms. No claim of general speedup.
- Aggregate dry/apply allocation variations are small versus full optimizer work; A/A and some control timing overlap gain. Maintain the clean patch independently; MA1035 qualifies the combined estimator/refiner without test counters. No format or dependency decisions changed.
