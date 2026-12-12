# MA2258: A/A controls locate whole-index timing noise
Follow up MA2253 with a rotated three-arm native index build on DF81:
two identical stock arms and the exact MA2248 sketch path. Nine triplets on
curl, three on nginx, same 12-source manifest as MA2253. Time the real
manifest ReaderAt plus its content hash separately. The remaining elapsed
time includes the sketch and catalog/run publication, not the sketch alone.
Exact native catalog/run bytes, current restore, source bytes, and per-case
source request counts were unchanged throughout all 36 builds.

| Lane and comparison | Median paired whole wall | Median paired source-read/hash wall | Median paired remaining wall |
|--|--:|--:|--:|
| curl, identical stock B/A | 0.737× | 0.421× | 0.977× |
| curl, direct/A | 0.546× | 0.407× | 0.633× |
| curl, direct/B | 0.675× | 0.886× | 0.640× |
| nginx, identical stock B/A | 1.040× | 1.081× | 1.026× |
| nginx, direct/A | 0.736× | 0.952× | 0.681× |
| nginx, direct/B | 0.708× | 0.830× | 0.662× |

Curl remained at 94 ReaderAt calls and 97,280,000 bytes, nginx at 31 calls
and 30,738,944 bytes. The curl A/A source phase was much noisier than its
remaining phase. The direct path won remaining wall in 9/9 curl pairs and
3/3 nginx pairs versus either stock label (whole wall 8/9 and 3/3). This
supports an actual exact sketch-path saving on both, but not a quoted
universal whole-index speedup. The original uninstrumented regression did
not persist in this control and its exact phase attribution is unknown.
