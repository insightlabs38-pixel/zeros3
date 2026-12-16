# MA4372: avoid a cold whole-roster map for one authenticated node

The range caller normally has a fresh repCall, while window replay
can reuse one. Compare one-shot and repeated access independently.
After the entire role validation, take only the chosen node's
declared size, honoring the original last declaration for repeated
content addresses. Use this only for a cold, single-node range with
at least 128 members; retain incumbent multi-node and already-warm
paths, address verification and all size limits. On synthetic real
encoded node records, report allocation, never database latency.
