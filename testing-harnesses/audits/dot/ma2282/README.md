# MA2282: Binary digest membership did not improve the loose-file census
Compare the path-deferred tier census against itself (two identical
labels) and against binary digest-table membership. Both still perform
the same read-only ordered traversal and report real physical file sizes.
Digest tables contain the same canonical digest set before the measured
phase. No liveness, ownership, placement or candidate scope change.

| Native reference mask | Binary CPU vs A / B | Binary allocated bytes vs A / B | B/A stock CPU |
|--|--:|--:|--:|
| Entire live inventory | 0.992× / 1.055× | 1.000× / 1.000× | 0.990× |
| Selected live subset | 0.937× / 1.029× | 1.000× / 1.000× | 0.899× |

Nine rotated triplets, all 54 native maps equal digest-for-digest and
size-for-size. Parsing names eagerly does not consistently beat the
original string membership followed by decoding. This does not price
construction of either membership representation elsewhere. Keep the
verified path simplification MA2281 and do not add this second change.
