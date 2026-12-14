# MA3253: Diagnose writer variance instead of promoting the reserve

MA3249 dense capture allocated substantially less but the 15 ms
small-page signed test had much worse scheduled writer tails in
two candidate runs. All arcs also had host/runtime stalls. Reuse
exactly the three MA3249 arms, select the contested workload, and
collect per-arm Go mutex and block profiles over two interleaved
rounds. Compare holder-attributed/list/writer stacks, not just
aggregate p95; instrumented latency isn't a clean benchmark. All
signed XML remains exact, and no engine source or policy changes.

Interpretation: the [Go mutex profile](https://pkg.go.dev/runtime/pprof#hdr-Mutex_profile)
attributes accumulated waiter time to the unlock site, not the
duration of each holder's critical section. The block profile puts
the cost at the waiter. If these do not explain the scheduled-writer
tails, consider a bounded [execution flight recorder](https://go.dev/blog/flight-recorder)
around an outlier to separate runnable-but-unscheduled workers, GC
assists, blocked locks and syscall time. Do not interpret profiler
wall numbers as uninstrumented performance.
