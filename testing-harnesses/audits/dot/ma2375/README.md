# MA2375: coalescing prefetch across adjacent members of an existing bundle

`remotePlan` originally groups by logical pack body pointer; two distinct members of the same verified object call the lower-level prefetch separately. The candidate tries a bounded grouping by store, object key, size and recorded SHA-256. It declines grouping where the rounded envelope would exceed one quarter of the existing remote-cache limit. Existing page acquisition, data verification and demand fallback are unchanged. Compare real adjacent bundle members, a deliberately tight cap, and two distinct remote object keys; verify demanded bytes against the original object before drawing request-count conclusions. Pending native results.

## Result

Five rotated native pairs over adjacent actual bundled packs. Default prefetched via 2 GETs, bounded coalescing used 1, with exactly the same 49,152 bytes and identical range demand. Under tight prefetch pressure both arms deferred the same demand fallback, and distinct objects still used separate requests. Each lane verified the demanded bytes against the original remote object. This is a direct planner test; MA2379 exercises actual signed serving across a logical boundary before deciding whether to carry the extra grouping work.
