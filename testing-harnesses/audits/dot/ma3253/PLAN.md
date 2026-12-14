# MA3253: Diagnose writer variance instead of promoting the reserve

MA3249 dense capture allocated substantially less but the 15 ms
small-page signed test had much worse scheduled writer tails in
two candidate runs. All arcs also had host/runtime stalls. Reuse
exactly the three MA3249 arms, select the contested workload, and
collect per-arm Go mutex and block profiles over two interleaved
rounds. Compare holder-attributed/list/writer stacks, not just
aggregate p95; instrumented latency isn't a clean benchmark. All
signed XML remains exact, and no engine source or policy changes.
