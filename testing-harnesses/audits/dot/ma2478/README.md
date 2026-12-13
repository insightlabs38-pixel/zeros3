# MA2478: static portability across DF87's prefetch settlement checkpoint

DF87's active cbc3466 checkout adds an epoch-based prefetch settlement barrier after its deep passes. Compare its source-only delta with 16a1be9, derive the exact new source blob bd00a1b7e54c63f347d2d1427cdc979eb1b2876b, then probe independent audit patch applicability in throwaway copies with zero fuzz. This does not validate runtime behavior across the barrier or indicate DF87 readiness. Existing loopback results explicitly drained prefetch in the fixtures and remain tied to their old pin. No upstream writes.

## Result
The source-only delta reproduced the exact published cbc3466 engine blob. Four independent patches (represented-root intersection, typed heap plus flat groups, no-repeat fast path, worker digest scratch) all applied with zero fuzz. The resulting blobs are recorded separately; they are not additive or newly qualified. DF86 reported READY while it waits for DF87, and no writes were made outside audit/dot.
