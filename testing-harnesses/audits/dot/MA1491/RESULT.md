# MA1491: compare compact parsed rows on actual pack sidecars

Build the remote read index from real, fully hashed pack images for raw, blocked DEFLATE, and native LZRC stores. Then compare the original and both [MA1490](../MA1490/RESULT.md) projections on every emitted row in shuffled order. All 170 verified offsets, kinds and payloads matched. This uses the producer's real sidecar bytes; no remote service or simulated network time enters the receipt.

| Pack | Wire bytes, charged today | Decoded rows, not charged | Rows with offsets only |
|---|---:|---:|---:|
| Raw | 8,480 | 2,120 | 424 |
| Blocked DEFLATE | 35,104 | 2,240 | 448 |
| Native LZRC | 39,405 | 2,440 | 488 |

The raw case holds 25% more wire-plus-row bytes than it reports. The compressed cases hold about 6% more because tables and dictionary payloads dominate. At an equal number of resident indexes the offset projection cuts this surcharge to 5% raw and ~1.2% compressed. These byte counts exclude Go allocation rounding, cache maps, and RSS; no full-capacity re-read claim. Test the layout replacement independently from any accounting-policy change, then stage budget pressure with a real request mix.

Reproduce with the supplied test and the MA1490 helper at DF71/72. The receipt records each emitted sidecar's SHA-256.
