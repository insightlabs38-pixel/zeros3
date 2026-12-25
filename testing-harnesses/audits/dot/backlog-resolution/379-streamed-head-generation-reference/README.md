# 379: Bounded generation-directory head enumeration
Held native candidate on exact DF151 source 41fabe8c60e7769a411d3dde0321347790e42840. Streaming directory batches preserve validation of all entries and lexicographically first invalid-name error, distinguish no generations, preserve volume flush-log name exception, no cache/stale-head shortcut. Existing full generation list behavior retained. Test actual native volume and native file-tree 4096 committed generations each, actual heads1/32/512/4096, 64 lookups in three interleaved rotations, same exact root commitments, actual malformed names/directories checks identical, genuine mixed in-place bundle heads, full deep Verify and compiled identity pass.

| Root kind/count | Stock → bounded stream median (64) | Allocation |
|---|---:|---:|
|volume 4096|158.4→132.6ms|40.71→32.38MB|
|tree 4096|83.9→88.2ms|40.70→32.38MB|
|volume 512|13.79→12.97ms|4.52→4.19MB|
|tree 512|15.15→16.62ms|4.51→4.19MB|

Small histories mixed (volume32 1.71→2.86ms). Allocation down, but disk scan still O(N) and real wall not uniformly stronger. No native disk-head adoption. More meaningful separate in-place bundle root lookup improvement: actual three-generation view head volume22.1→4.2µs and tree13.1→4.9µs per64, allocation3584→0; existing sorted native root slice can also support binary search on exact generation. Split to unit383 rather than accept combined patch. This archive preserves fully tested alternative without claiming independent qualification or cumulative work.
