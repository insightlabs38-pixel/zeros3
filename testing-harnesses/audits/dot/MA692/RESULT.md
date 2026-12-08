# MA692: exact packed membership removes the native warm penalty without stubs

Two authentic captures, eight complete graph generations per repeat, two repeats per mode; pinned DF55, identical plans against the cache-disabled full graph in all 128 measured generations. Packed-only files (not even empty stubs) occupy 860,160 B TypeBox and 700,416 B Vue vs 5,042,176 B and 1,388,544 B separate. Includes serialized index, not directory or inode-table cost.

| Family | Native A (ms / 8) | Packed native metadata | Packed index presence | Packed presence + in-pass liveness |
|---|---:|---:|---:|---:|
| TypeBox | 428–675 | 2,283–2,288 | 498–513 | 378–410 |
| Vue core | 277–297 | 1,192–1,198 | 266–350 | 260–285 |

Index presence fixed both hidden probes, removed 1,216 / 248 unwanted E reads and restored 8,472 / 1,488 useful packed reads. Holding presence constant, routing ordinary get/touch to a true membership check instead of failed file timestamps restored the native in-pass used counts (TypeBox 1,212 rather than 1,059; Vue 217 rather than 186). This is about protected working set, not just timing. In the final arm allocated bytes were 559.5/231.3 MB, versus native 571.7/239.5 MB. Native A/A wall is noisy: do not claim a stable speedup against loose. Two targeted probes explicitly count D/P; Vue exercised the D path here.

No native eviction or format integrated. Physical age persistence, multi-pass TTL, scoped/full safety, admission and compaction need independent proof. MA693 checks real complete/scoped optimizer calls around native prune and exact key membership.
