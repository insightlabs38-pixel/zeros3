# MA3208 · Signed Copy improves with 512 unrelated authority records

The timed interval includes signed local HTTP, the point proof, and
the real manifest/journal commit. Signed Get of the destination was
outside time; all 72 actual copy/readbacks matched the curl archive.
Six interleaved orders included both stock and an identical stock
replicate; the only treatment is the MA3204 point constructor.

| At 512 unrelated bodies | Elapsed vs stock / duplicate | Allocation vs stock / duplicate | Wins vs duplicate (elapsed) |
|---|---:|---:|---:|
| Grouped | 0.690× / 0.707× | 0.524× / 0.513× | 5 of 6 |
| Legacy | 0.437× / 0.493× | 0.451× / 0.452× | 6 of 6 |

The grouped duplicate had one large scheduling outlier; keeping it
did not drive the median. With zero unrelated records, results did
not separate from the two loose controls across both layouts. At
512 the proof produced no whole-store inventory scan in the
treatment, while both stock arms scanned it. No WAN or general
Restore latency claim. The signed treatment is the constructor
change, not the separate redundant-root-read optimization.
