# MA2393: packed transient window-anchor staging

Compare exact stock worker staging against a compact value containing mixed home slot, original 24-bit tag and chunk-relative position. Fall back unchanged when the table needs more than 20 slot bits. Window scanners keep the same ownership and order; the merge performs the same bounded insertions, from the same start slot with the same tag and absolute offset. Explicitly check every final table slot, index read/anchor counts, and encoded container SHA. Test borrowed memory, authentic ReaderAt, high-entropy data and >20-bit table fallback. This experiment does not change resident index size or envelope admission.


## Result

All 24 builds produced slot-identical tables with exact read and anchor counters; both encoded-and-restored variants agreed for nginx, zstd, generated, and dense wide-fallback controls. The three eligible lanes reduced total index-build Go allocations by 29.1%, 19.9% and 26.8% respectively. The wide fallback matched allocations within measurement noise. Elapsed times were noisy, particularly on the ReaderAt lane; no CPU or whole-pass claim.

The table itself still occupies 8 bytes per slot. These are transient builder allocation reductions, not retained budget reductions or process RSS. A clean prototype should reuse the old two-slice per-chunk metadata rather than add another slice header (important for very large bases), remove the mode knob and qualify independently. MA2394 separately tests retained slot width.
