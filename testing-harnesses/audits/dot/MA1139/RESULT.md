# MA1139: cost of the serving-only cold probe

Same binary and real packed manifest-backed Concat data, toggling only MA1138 compact serving. Four three-cohort rotations per regime; 60 exact signed ranges per cohort (1,440 normal, 1,440 race). "Cold" purges the engine root and wrapper cache between requests; it is **not** cold disk. All checks, no-fallback and deep Verify passed.

- Large (640-ref) table is 160 B instead of 5,128 B. The adapter performs exactly 40 additional verified opens per cold/purged sparse cohort, zero warm or with sparse disabled. That is one more open for each eligible root miss (128- and 640-ref roots; the 48-ref root is the dense control).
- Normal cold CPU ratios across the four rotations: 0.999, 1.207, 1.021, 1.037. Normal allocation ratios: 1.007, 1.010, 0.996, 1.008. Warm CPU ratios span 0.885–1.050; normal warm allocations 0.983–1.012. Race cold control drift reverses some CPU pairs and race allocation changes cannot be generalized to ordinary workloads. No stable throughput or p95 claim.
- A recurring extra open is real; extra physical disk I/O is not measured. Do not prefer MA1138 by default solely to avoid MA1136's one-time disposable cache rewarm. MA1140 tests promoting immutable cached offsets after the ordinary range open, with no dedicated verification probe.

Summarize directly from the two logs with `python3 summarize.py raw/focused.log` (and repeat for race).
