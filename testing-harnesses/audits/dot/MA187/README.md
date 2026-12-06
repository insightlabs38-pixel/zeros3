# MA187: one verified read for adjacent identical packed references
**Selected.** Coalesce only consecutive native manifest references with the same full digest and exact logical length. At most 64 logical repeats share a single owned result; the unchanged CAS code still validates that result and follows normal fallback. The run charges its one held chunk rather than the logical repeated output. Ordered chunks and range geometry remain unchanged; the fast path neither touches disk format nor builds a general cache.

| Same-process signed GET, ext4 P4 | Native whole → selected | Native unaligned range → selected |
|---|---:|---:|
| 32 MiB zeros | 38.61 → 30.39 ms | 36.19 → 31.03 ms |
| 96 MiB constructed sparse release blob | 115.38 → 106.93 ms | 107.87 → 109.36 ms |
| Distinct curl TAR | 26.37 → 26.80 ms | 25.69 → 24.20 ms |

Eight samples per mode and range. Every signed response is streamed through SHA-256 and matched to the exact expected interval. The trace's sparse read-task count fell 294 → 73 with single-buffer charging; that is reader jobs, not disk operations. This is a sparse-object improvement, not a universal GET speedup. Most pinned standalone TAR/gzip files had no adjacent duplicate chunks. Native and race tests also close a partly consumed run and reject a manifest reference when its underlying chunk is absent.
