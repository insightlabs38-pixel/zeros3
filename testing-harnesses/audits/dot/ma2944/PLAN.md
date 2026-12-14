# MA2944 · Compact completed authority node state without rereading

Separate a currently traversed record from the facts later lookups
need: successful depth and recorded size. Store both in the same
completed map. On successful mark, remove the full record from the
pending cache instead of replacing its payload with a heap-allocated
authRecord summary. Keep incoming references, optional graph publisher,
size conflicts, fault precedence and path-cycle state unchanged.
Compare against the MA2939 merged-mark mode without its stack change.
Do not reload a previously verified record or weaken dependency checks.

Verify exact bytes, large/small and mixed authoritative inventories,
orphan counts and ordinary roots, and the existing delta and graph
controls. This is an isolated RAM/CPU alternative, not a format change.
