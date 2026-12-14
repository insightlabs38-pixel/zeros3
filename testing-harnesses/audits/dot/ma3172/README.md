# MA3172 · Qualified protected-row prune planner

The [standalone patch](sealed-df9596-protected-prune-plan.patch) reapplies
and reverses with zero fuzz on DF95/96 engine `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`.
Candidate blob `0e1e16d505e4f5eb12756c0d2aa4e1eed9b8fb65`.
Do not stack independently stamped patches manually.

Real independent applied stores matched the stock and candidate removal
sets before commit, wrote six journal frames per arm, and on reopen
preserved 24 current bodies and 32 retained versions while removing the
same 16 selected versions per store. Twenty focused and twenty race
groups passed, including original crash boundaries and snapshot-pinned
history through GC. Linux amd64 and arm64 both built.

The earlier [MA3154 plan-only replay](../ma3154/README.md) measured
736 bytes versus ~143 KB allocated when all 287 historical rows were
protected, and lower allocation in mixed cases. There is no additional
reclaimed-capacity or throughput claim. Full original decoder errors
still win any no-allocation parser refusal.
