# MA2418: multipart snapshots and scoped statistics
Baseline: DF84/85 `1e8387833974f850320e4300b07b1a7cdcfc0d91`.

Multipart expiry already takes at most 128 matches without sorting; it is not an unnecessary full sort. Its configured empty/sparse scans are a separate indexing question, not part of this patch.

Two separable candidates:
1. Clone multipart upload values into contiguous storage but return the same pointer list and clone the part maps. Measure snapshot time while holding Store.mu and allocations, including high part counts where map cloning may dominate.
2. Compute stats-only multipart totals without taking a second full part-map snapshot. This maintains the single-lock view for totals but moves matching and summation under Store.mu. Benchmark this separately across scopes and part densities; do not select based on allocation alone if lock hold regresses.

The fixtures store metadata only for scale. The exact fixture verifies that snapshots survive live pointer replacement/removal; coverage of physical formats and files comes from existing GC, completion, and stats controls.

## Verified result
All six focused tests passed, including original expiry retry, multipart GC survival and abort collection, DeepVerify, exact Stats sharing, and the new snapshot-isolation fixture. Five benchmark repeats per arm:
- Contiguous headers cut alloc counts from 131,073 to 65,538 for 65,536 empty sessions, at the same allocated bytes, and 49,153 to 32,770 in the narrow populated mix. Snapshot time improved 32% and 17%, respectively. The few-wide session control slowed 22%; do not select unconditionally.
- Direct totals removed all temporary allocations for the measured second-stats-snapshot phase. Narrow whole-scope method time fell 5.53→1.88 ms; empty 24.1→3.26 ms; wide 8.71→6.28 ms. These are not whole Stats timings.
- This is not safe evidence for putting every sum under the shared lock: wide direct totals hold it for their entire 6.28 ms, versus a separate stock snapshot probe of 1.70 ms and off-lock summation. MA2421 tests a scope-filtered small-map sum with the existing clone-and-unlock treatment retained for wide maps. Do not promote MA2418 directly.
