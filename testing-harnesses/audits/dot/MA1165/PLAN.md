# MA1165: keep owner-only accounting without a second cache lookup

LR435 found a 4 MiB live-cache CPU cost signal for the validated MA1161 correction; MA1159's per-request-purged/warm workload did not. One plausible cost is that a worker with ownership probes the shared cache again after the scheduler's miss. This diagnostic still counts only a reader that owns the flight, but a worker with an already observed miss records it directly without taking the shard lookup lock again. The foreground uses the incumbent validated lookup, and verified bytes/length checks do not change.

Repeat the original DF70 control 16 ordinary and eight race times on the same exact source. If it qualifies, use identical live/warm signed workloads to compare baseline, re-probe and no second lookup; do not infer cause or choose an artifact from the accounting gate alone. No production merge.
