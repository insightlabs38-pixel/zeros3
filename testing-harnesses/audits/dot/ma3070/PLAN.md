# MA3070 · Qualify grouped LIST private iterator scratch reuse

Isolate MA3068's seek-scratch arm only. Keep the exact ListObjectsV2 source
body, its delimiter threshold, cursor strings, page cache and validation.
Reposition the already-owned table iterator and its prefix reconstruction
buffer instead of allocating a new iterator on every seek. Reset all page,
payload, validity and error state; keep only table and key capacity.

Require exact base row/decoded signed LIST results and resumption, including
real uncached read failure, recovery after reset, both Linux builds, and
normal/race coverage. Do not claim a throughput gain from noisy MA3068 CPU
results; allocation only, and only when groups trigger actual seeks.
