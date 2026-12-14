# MA3261: Check what the DF97 pool's byte counter does not include

DF97 shares verified decoded frame programs in a pass-local LRU.
Each dependent still retains frame references in its own nested
context. If a program is evicted from the pass LRU, one or more
contexts may keep it alive. The context byte gate estimates from
the top record; this is a separate charge, not evidence of a bug.

Instrument the exact DF97/98 engine at the end of each real body
proof while its context is open. Deduplicate decoded op backing
slices in that context, count their charged bytes not resident in
the shared pool, and report the gate quote for that sample. Use
actual migrated multigeneration bodies under three pass budgets
and one/four workers, normal and race. Every body must still
verify. These are per-context charged bytes, not total heap, RSS,
or the sum of potentially aliased charges across workers.
