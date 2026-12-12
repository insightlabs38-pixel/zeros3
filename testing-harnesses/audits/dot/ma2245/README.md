# MA2245: Preserve sketches while removing per-byte ring maintenance
Read-only DF81 engine `35aa81b3156f777d4d929b35fd3ea93998caff60`. Original takes
one ring-buffer lookup/write per byte before mixing each 16-byte feature. Prototype
reads contiguous windows from the existing block and retains only a 15-byte
overlap, so the sequence of hash inputs, minimum set, fingerprint output and
level remain unchanged. This is not feature sampling or a new similarity index.

| Input, two pinned original uncompressed release TARs | Bottom-k CPU | Bottom-k + fingerprint CPU |
|--|--:|--:|
| nginx | 0.733× (5/5 better) | 0.787× (5/5) |
| zstd | 0.746× (5/5) | 0.832× (4/5) |
| curl | 0.756× (5/5) | 0.779× (5/5) |

Median paired process CPU for five interleaved pairs per lane in each path.
All 60 native receipts match each path's exact metadata digest, as do 140 paired
boundary/short-read cases. This is file-backed extractor CPU, not whole-index or
whole-similarity-planner time. Combined-path allocations stayed essentially flat.
The standalone extra 15 bytes in the pooled buffer can step up the allocation
class, so an implementation follow-up retains the original pool geometry.
