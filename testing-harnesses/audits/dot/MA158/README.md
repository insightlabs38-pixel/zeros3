# MA158: zero-allocation verified dictionary hits; no default decoder rewrite

The existing warm lookup allocated its 32-byte digest because the
same closure also held the slow proof path. Outlining that cold work
keeps the warm digest on the stack. Positive cache, FIFO, in-flight
sharing, full verification and all output bytes stay unchanged.

Across 120,000 calls, warm allocation fell from 3.84 MB to effectively
zero. Two alternating dictionary keys at four Go processors were
~5.62 vs 8.24 ms at one reader and ~11.21 vs 13.63 ms with 32
goroutines. The actual native allocation test verifies zero per hit.
A one-slot hot pointer was much faster for one key but not for
alternating keys, and needs coherent reset/eviction. Kept its code
and positive eviction check as an independent non-selected control.

Direct decoder history matched all 48 real/controlled streams plus
22,000 overlap cases. It removes the copied dictionary scratch
window entirely. An eight-context 4 KiB burst went from 2.83 MB to
0.068 MB cumulative allocation, but real native spans showed mixed
elapsed and some regressions despite exact record bytes. Preserve
the isolated and shared-loop patches, not in the preferred chain.
A capped channel permanently retained 9.4 MB for 48 dictionary
contexts where stock idle pools cleared after two GCs. Do not
confuse in-flight workspace or cumulative allocation with live heap.
