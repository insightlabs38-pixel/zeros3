# Actual Java branches assign different row IDs to the same retained files
Official Apache Iceberg1.11 actual in-memory catalog, two branch refs created on the same V2 snapshot, V3 upgrade, same third file URI appended to each branch sequentially. Java `planFiles()` actual first row ID/data+file sequence, independent FastAvro manifest inheritance and PyArrow original physical data are exact across all four snapshots (exit0). Exact metadata/data fixture13 files, archive SHA256 c8fa780b94598a32df65db14509df481f5c821227429d0e35e678b893e7cf7c7.

| Ref | Original logical `i` values | First row IDs | Data sequences |
|---|---|---|---|
| main (pre-upgrade) | 1, 2 | null, null | 1, 2 |
| left | 1, 2, 3 | 2, 1, 0 | 1, 2, 3 |
| right | 1, 2, 3 | 5, 4, 3 | 1, 2, 4 |

All three exact file URIs and actual bytes identical across left and right. Global next-row-id6 and historical main unchanged; first V3 branch commits allocate disjoint identity ranges [0,3) and [3,6). Any native cache that reuses lineage inferred solely from a physical URI/content digest would give wrong row identity despite intact data. Include exact root/snapshot plus manifest context in the planned read-only lineage contract; ordinary V2 writer refusal remains. This is genuine producer evidence, not a native V3 claim. Add the four exact snapshot file plans to queued unchanged-owner native reference5194, which now covers 33 genuine snapshots including rewritten and branch-upgrade statuses.
