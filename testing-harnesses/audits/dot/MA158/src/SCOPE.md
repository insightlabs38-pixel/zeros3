# MA158: native dictionary warm cache and decode-window residency

MA157 isolated warm global lock contention from cold duplicate
decodes. The current verified dictionary table caps entry count (64)
but the values vary from a few KiB to over 128 KiB and each native
dictionary owns a sync.Pool of prefix-primed decode windows. Audit
this footprint separately from packed-page and descriptor caches.

Compare a one-entry immutable hot pointer with precise eviction and
current identity against the tested lock-only control. Separately
bound per-dictionary idle windows (not active correctness work).
Measure native 4/64 KiB and full reads under one hot dictionary,
many/frequently evicted dictionaries, low/high concurrency and
forces of GC. Report heap residency vs cumulative allocation and
prefix-copy CPU. Preserve verified digest, copy fallback, codec,
record lengths and all observed bytes. No store feature or change
to remote page-cache or DF47/48 physical layout logic.
