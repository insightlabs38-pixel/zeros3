# MA2251: Keep the two rolling feature scans separate
Compare the already improved MA2248 combined stream against a fused loop on
DF81. The 16- and 32-byte recurrences keep their own hashes; alignment by each
window's ending byte allows both to consume the same incoming byte. The dense
sampling cap and feature ordinal are unchanged. Similarity scores never use a
new approximation.

All 30 file-backed receipts matched the same metadata digest; the boundary
and short-read comparisons also matched. Median paired CPU was 1.180 nginx,
1.220 zstd, and 1.140 curl, with only one faster pair out of 15. Combined
allocation did not move. Fusing the loops is therefore rejected rather than
included in the validated direct-window patch. The independent forced
adaptive-level exercise, when run, is a correctness guard, not a speed test.
