# MA1212: immutable wire rows plus compact offsets

**Advance signed cache integration.** Keep the original verified wire
buffer, not a second wide pointer-bearing record array. Each payload
only needs a nonpointer start offset. Offset lookup compares the original
sorted on-disk row IDs, and all returned data, kinds, order and hits were
exact on actual raw/DEFLATE/LZRC indexes at two alignments.

| Native pack lane | Cumulative parse allocation | Paired search CPU | Modeled retained wire + rows |
|---|---:|---:|---:|
| Raw archives | 0.227× | 0.489× | 0.854× |
| Block DEFLATE | 0.255× | 0.472× | 0.957× |
| LZRC | 0.225× | 0.483× | 0.957× |

Six alternating pairs per lane, no on-disk format change. All paired
search CPU and parse allocation comparisons favored compact rows.
Retained figures include wire payload and backing arrays, not RSS or
cache-map overhead. Block payloads dominate compressed-lane residency,
so large allocation savings do not mean a large steady-state memory
win there. Keep default budget untouched pending a signed mixed-cache
experiment separating parser compactness from more complete charging.
