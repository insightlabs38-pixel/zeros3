# MA2248: Exact sketch streaming without changing the original pool
DF81, with the existing 1 MiB read request and pool size. A 30-byte stack
bridge handles windows crossing each read, and contiguous windows use direct
byte indexing. The combined sketch path uses its existing 31-byte overlap.
The old reader and the prototype emitted identical sketch/fingerprint metadata
in 60 real file-backed receipts and 140 boundary/fragment paired cases.

| Two pinned TARs per family | Standalone sketch paired CPU | Combined paired CPU |
|--|--:|--:|
| nginx | 0.609× (5/5 better) | 0.755× (5/5) |
| zstd | 0.677× (4/5) | 0.768× (5/5) |
| curl | 0.655× (5/5) | 0.739× (5/5) |

Five interleaved pairs per extractor and family. Combined allocation remains
flat. The standalone's existing pooled 1 MiB scratch was sometimes allocated
and sometimes reused after GC; observed differences in that allocation are
not credited as a stable saving. This qualifies the optimization direction,
not whole indexing latency. MA2249 is the clean port and lifecycle gate.
