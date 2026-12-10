# LR432: clearing window state makes phase-aware resizing slower

7,560 exact signed ranges on actual curl/nginx and the same structured/root cohort, three counterbalanced rounds. With a fixed 4 MiB total charge, compared no window reserve, a fixed 1 MiB reserve and an oracle knowing the exact phase boundary but using the existing reset-and-resize operation. Each trace alternates native metadata-only and archive-repeat phases. Exactness, no fallback and deep Verify passed.

- For two sweeps per phase, fixed-off CPU is 1.585× and oracle is **1.820×** fixed 1 MiB (oracle range 1.688–1.979×). The fixed window reserve gets 40 hits vs zero after the oracle's resets.
- For five sweeps, fixed-off is 3.419× and oracle is **1.803×** fixed 1 MiB (1.627–1.828×). Fixed gets 160 hits vs 120 for the oracle; fixed decoded 327,680 B across the trace while oracle decoded 655,360 B.
- On the observed trace the fixed window cache retains the archive working set through the intervening metadata phase; an oracle that clears both resident and first-touch history sacrifices that carry. CPU is paired process work, allocations include transient reconstruction, and neither reports deployment p95/RSS. Do not build a default dynamic policy via SetWindowCache resets. LR433 asks whether retaining the resident window set and lending only unspent nominal reserve is worthwhile.
