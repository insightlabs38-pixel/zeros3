# Exact external compressed-block selectivity: PASS

All 168 actual selected/full array slices from eight pinned external frames matched reopened Blosc2 values and the previous exact output SHA. Actual physical regular headers + block start tables + selected compressed bytes, excluding unchanged single frame metadata acquisition:

- Zstd map: point and single global map 109,058→13,633B (8.0x less); region527,579→501,136B; random window median105,389→40,120B (2.63x). Complete temporal series reads essentially the full data; no universal benefit.
- Zstd point: single point19,010→1,090B (17.4x), temporal series106,927→21,946B (4.87x), map880,847→228,376B (3.86x), region73,854→11,461B (6.44x), random median43,455→7,539B (5.76x).
- LZ4 unfiltered map: point/map169,242→21,220B (7.98x), region842,696→800,517B, random window168,841→63,566B. Full visible arrays omit only entirely padded physical blocks; exact visible values unchanged.
- Physical-zero full constructor: complete regular header/special repeated value proof (34B typical), no fictitious compressed stream. Virtual zeros frame: no physical chunk data read at all. Initial narrow special code1 assumption rejected genuine code3 with two explicit zero value bytes; corrected actual external decoding passed, code3 evidenced only, no claim for NaN/uninitialized or arbitrary filters.

Raw source pins, per-query actual physical+decoded+output counts, calls, SHA and measured local elapsed retained. These are actual file read ranges in a test-only external decoder; not native CAS authentication or remote billing. Native block access may be limited by immutable chunk geometry: evaluate exact selected range proof, existing authenticated block slice primitives, coalescing and per-row/storage cost before new representation or default.
