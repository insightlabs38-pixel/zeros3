# MA2290: retained scratch for exact COVER sampling
The DF82/83 small-context builder allocates two 1,048,576-entry uint16 arrays. This probe offers a scratch pair owned by the caller's compressor. Reuse clears both arrays before the next call, maintains the exact same dictionary bytes, and does not apply to the large native-context caller. Twelve total A/B/A rounds across cold (one context) and warm (twelve alternating contexts from three DF83 JSON seeds), 36 measured sequences. The compressor stays reachable for the post-GC retained heap check.

| Run | Median stock / candidate allocated bytes | Median stock / candidate retained delta | Candidate CPU / stocks |
|---|---:|---:|---:|
| Cold | 4.73 MB / 4.73 MB | .26 MB / 4.45 MB | 1.091 / 1.152 |
| Warm | 56.03 MB / 9.89 MB | .26 MB / 4.45 MB | .915 / .974 |

All context hashes matched. The warm path cut allocation traffic 82%, but retained 4 MiB per owner and did not help the one-context path. Keep this as a bounded-use experiment, not a default; a transient owner with many packs or a non-retaining smaller table would be separate changes. This does not measure full repack or serving RSS. Reproduce with `bash ma2290/run.sh` from the audit harness root.
