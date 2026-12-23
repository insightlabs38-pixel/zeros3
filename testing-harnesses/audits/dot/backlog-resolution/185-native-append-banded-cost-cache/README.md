# 185: Native append-state cache with geometric reread-cost bands

Independent native patch against exact DF143 engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Replaces the raw-cost experimental variant from 184; does not require any other audit patch. Cache holds the same maximum 4096 verified append states. Use a bounded min-heap with GreedyDual eviction aging, recency tie-breaks, exact committed root size, and power-of-two cost bands floored at one normal CDC target chunk (64KiB). When an append replaces its own cached state, preserve its anchor/cost band until the root grows geometrically. This avoids giving almost equal-sized states different priorities because of a tiny append sequence or a band boundary. Cache miss still uses unchanged native verified reconstruction; digest identity, object publication, range checks, persisted formats and resource limits unchanged. Exact integer aging renormalization preserves comparisons on overflow.

Actual native controls and held-out mixed-size workloads. Same frozen two seeds, 32,000 requests per run, 7200 possible keys, four evolving hot phases and occasional 256KiB roots. Two interleaved rotations per arm. All final native objects compared against exact expected bytes after reopen and native deep verify, exact 4096 state bound.

| Seed | Stock / banded misses | Stock / banded logical reread bytes | Stock / banded median wall |
|---|---:|---:|---:|
|17|1599/1606|27.775MB/5.814MB|2481/2705ms|
|47|1590/1573|33.238MB/5.939MB|2999/2515ms|

Logical reread bytes -79.1%/-82.1%, with virtually unchanged miss counts and slightly lower transient allocated bytes. Total wall mixed and host spread visible; no universal throughput claim. Raw-cost 184 saved more in these two mixed workloads but regressed phase shifts. Banded controls: native large-root scan 64→0 full rereads, uniform 4224→4224, warm 0→0. Actual 3072→3072 small-root working-set shift 0/0 on both stock and banded; actual separate boundary holdout where 3072 old streams start at127KiB then cross to128KiB and 3072 new streams start at127KiB also 0/0 both. Every boundary root's digest matches independently computed expected body, sampled whole and every first/last range exact after reopen, native deep verification. No arbitrary cache capacity increase.

The heap gives O(log capacity) replacement instead of linked-list O(1), but the log workloads exercise actual per-append operation costs; warm control is near original, and heap is bounded by state entries rather than an unbounded stale-priority queue. Race test concurrently exercises independent real append streams plus eight synthetic cache streams and exact heap-index/map and age-normalization invariants. All pass. Producer identity and deterministic independent patch replay pass, blob 8a6b8a62e1ad7b06dbb146424e35e87137565194.

Accepted independently based on actual mixed-byte gains and phase-shift controls. Arbitrary future access distributions may still favor LRU; further trace-based cost modeling can use measured reconstruction CPU rather than logical bytes, without altering the correctness path. Standalone ordinary/race evidence, not G1 retirement coverage. No cumulative work.
