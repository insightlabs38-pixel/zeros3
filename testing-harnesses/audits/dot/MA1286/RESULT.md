# MA1286: late sidecar reuse holds the buffered pack through readback

Two GCs before baseline, two after successful PUT and before beginning
HEAD/full readback. Four interleaved pairs per size, separate origin.
In both variants end-to-end checks and published signed ranges passed.
The early variant computes the same sidecar before PUT, releases the
snapshot after PUT, and retains only the index and proof metadata.

| Pack bytes | Additional live heap after PUT, late → early |
|---:|---:|
| 974,172 | 991,720 → 19,088 B |
| 15,744,224 | 15,761,104 → 65,136 B |

All 16 signed ranges matched; both arms had the same wire bytes,
source capture, one PUT and independent full verification. For the
wide lane post-PUT heap deltas ranged 15,751,848–15,762,064 B late and
65,136–65,184 B early. This isolates snapshot lifetime, not peak memory,
RSS or endpoint throughput. Both must still hold that pack during PUT.
GC was injected intentionally, so ignore timing in this receipt.
No added worker. The proposed early derivation remains an alternative
until an uninstrumented timing and foreground panel; do not confuse
this with MA1277 overlap or with MA1278's bounded body.
