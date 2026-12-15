# MA3494: equal-work signed namespace holdout
Four position-balanced normal batches per arm on 64 and 4,096
durably created buckets. Each batch had 16 signed LIST, 128 HEAD,
and 16 durable PUT operations and then verified every output:
full LIST hashes, HEAD status, all PUT readbacks. Both normal and
separate reduced race workloads passed exactness.

At 4,096 buckets, detaching the unchanged sort (no typed change)
cut median held lock time to 4.46 ms from the two stock controls
31.45/29.15 ms. HEAD p95 3.98 vs 8.21/5.75 ms (lower than both
in 4/4) and PUT p95 5.05 vs 13.62/8.76 ms (3/4). LIST p95 and
whole cohort completion did not improve consistently. Detached
typed was similar on contention, not a persuasive additional win.
This is a fairness improvement in a controlled mixed workload,
not an across-the-board speedup.

At 64 buckets, direct hold time fell but signed HEAD and PUT
latency did not improve consistently. Keep small roster behavior.
MA3500 checks 256/1,024/2,048 entries before a threshold is proposed.
