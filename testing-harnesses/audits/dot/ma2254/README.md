# MA2254: Run a one-part in-memory feature extraction inline
DF81, same 16- and 32-byte window sequences and output ordering. A single
4 MiB-or-smaller window partition can be handled inline; avoid one goroutine,
semaphore, extra bottom-k merge and slice concatenation. Multi-part paths and
the custom region generator stay unchanged. The original per-part sampling
cap and adaptive level are preserved in the single-part arm.

Two pinned TARs per family, 144 real member files per family across three
size bands. Five paired runs each, all 30 receipt digests exact, plus 17
explicit lengths at empty/minimum, 4 MiB and multi-part edges.

| Family | Paired CPU ratio | Allocated-byte ratio | Allocation-count ratio |
|--|--:|--:|--:|
| nginx | 0.735 | 0.727 | 0.500 |
| zstd | 0.701 | 0.716 | 0.494 |
| curl | 0.613 | 0.687 | 0.495 |

CPU and allocations improved in every pair. This is an in-memory extractor
experiment on real file contents, not a whole optimizer claim. The clean
MA2259 source is separately gated on candidate/index and planner lifecycle tests.
