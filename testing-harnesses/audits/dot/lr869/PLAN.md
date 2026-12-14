# LR869 · Can byte-aware replacement beat a larger request-local cache?

2026 SR-Gadgets explains why scan loops can create cliffs in segmented
policies; 2026 size-aware work advises separate byte/object objectives.
OSDI's S4-FIFO changes policy parameters from cache-wide evidence, which
does not justify a model trained per short ZeroS3 request. Test three
small causal mechanism controls instead: LRU, fixed-credit SIEVE,
and extra protection for below-running-mean sizes. Add an explicit
warm-seeded protected/probation control to see if scan reuse survives.
This is not a reproduction of all three papers or a production patch.

Always use equal payload budgets (8/12/16 MiB), score avoided bytes
and requests, and enforce exact occupancy. Use the two independent
MA3176 completed-raw-read sequences as filtered controls, not demand
traces, plus synthetic repeated scans, one-shot scans between hot
pieces, and a changing hot region. Do not claim an actual cache win
without a native instrumentation pass and separate live heap cohort.
