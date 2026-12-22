# Exact partial-boundary admission for nested decoded-window caching (F39/DF114)

**Accepted final scoped variant.** Exact DF127 `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. Existing B9 opt-in cache already bypasses first touches and coalesces adjacent first-touch windows. A broad parent range crossing a nested spliced child boundary can nonetheless touch one partial child window, then the following adjacent serial range touches its complementary part. The old two-touch rule treats that as a reuse signal and materializes the full child window, even though the caller did not re-read bytes.

Native candidate history: a blanket partial-boundary bypass reduced serial admissions but caused repeated 64 KiB reads to regress severely (initial repeated cache-on 62.8ms stock versus 1.12s); held and preserved. A more informed span-aware ghost rule remembers exact per-window relative start/end for broad partial requests, only admitting the exact same repeated partial span. Different boundary spans remain direct first-touch-like reads; ordinary small touches and every already cached/in-flight window retain original behavior. Applying span-aware admission universally failed existing TestB9WindowCache's established top-level reuse expectations, whereas the exact stock test passed. This broader variant is held with raw failure. Final version scopes span tracking to nested splice child reads exclusively; top-level cache behavior remains stock, same existing CRC, data-fill/reconstruction, identity and cache-lifetime contracts. A ghost value now adds eight raw bytes (at most 524,288 bytes across the bounded 16×4096 ghost entries, excluding map allocator overhead); the decoded cache byte budget and user-visible opt-in remain unchanged.

Actual native package history uses two pinned Go source-file releases wrapped in the existing nested gem constructor, then archive optimizer produces a native spliced representation. Exact reads validated on each real object and the native fixture deep-verified. Three rotated final stock/scoped runs, 16MiB existing cache, identical traces:

| trace | stock median elapsed | scoped median | stock misses/decoded bytes | scoped misses/decoded bytes |
|---|---:|---:|---:|---:|
| serial 64KiB, 25 reads | 600.24 ms | 411.73 ms | 24 / 393,216 | 0 / 0 |
| nearby 4KiB, 48 reads | 14.94 ms | 16.03 ms | 2 / 32,768 | 2 / 32,768 |
| random 4KiB, 48 reads | 188.67 ms | 173.98 ms | 9 / 147,456 | 9 / 147,456 |
| repeated 64KiB, 48 reads | 44.82 ms | 42.98 ms | 5 / 81,920 | 5 / 81,920 |

Repeated 64KiB hits identical 230 each, nearby hits identical 74; uncached controls also exact, but serial uncached medians 597→453ms establish shared-host timing variability. The primary gain is elimination of 24 unnecessary window materializations (393 KiB decoded) without changing the useful reuse counters. This does not establish a default-cache benefit or universal speedups.

Independent exact owner patch replay engine blob `7ab8a629ffb0cb44b2e0a7d055b35fbc484f49de`. Three ordinary and three outer-retire focused native cases passed (new span policy, original B9 cache lifecycle, B10 native nested cache). Earlier two alternatives and stock-vs-broader failure explicitly retained; no existing test changed or relaxed. The native fixture code and source hashes are supplied separately; no full gate.
