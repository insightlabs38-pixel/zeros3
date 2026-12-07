# MA264 complete: bypassing full manifest cache on HEAD is too expensive on reuse

**NEGATIVE_WITH_EVIDENCE.** Both HTTP HEAD and GET returning 304 need headers but not chunk references. The prototype uses a verified full-cache hit when available. Otherwise it reads and hashes the same native manifest, validates the binary record without constructing arrays, and returns fields without admitting a cache entry. JSON keeps its native parser. No serving call sites changed.

Seven rotating comparisons with matched stock A/A. 504 observations span two native formats, three widths and four access patterns. Timings include per-op typed header/result comparisons. Follow-up GET in this test means loading the verified manifest and locating the final chunk, not reading the object body or using network transport.

| Binary workload | 512 rows candidate / old | 16,384 rows candidate / old |
|---|---:|---:|
| Cold HEAD only | .954× | .728× |
| Repeated HEAD | 23.4× | 10.1× |
| Every HEAD followed by GET | 1.865× | 1.670× |
| Every eighth HEAD followed by GET | 1.073× | .988× |

Wide one-touch binary cold-only cumulative heap fell 15.07→7.20 MB. But repeated HEAD loses admission altogether, and HEAD→GET pays for another verified read. Neither argument justifies a default split. If revisiting, prove a bounded shared representation works without a second disk read and qualify its retention and freshness under warm HEAD→GET, not only one-touch HEAD.

Scoped base is MA262 early-dispatch preview; no code dependency selected.
