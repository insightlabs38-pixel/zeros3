# LR701: Avoid rerunning WideCDC; optimize an exact similarity sketch instead
The FAST '27 [WideCDC preprint](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-udayashankar.pdf)
covers overlapping wide extrema and exact gating; [VectorCDC](https://www.usenix.org/conference/fast25/presentation/udayashankar)
accelerates a separate hashless boundary family. The actual [LR301](../LR301/RESULT.md)
already implemented an overlapping and gated scalar WRAM-like variant. Its
gate matched the oracle, but none of the widths reduced paid storage versus
the canonical Gear path on the release holdouts. Do not rerun that question
or reinterpret the papers' SIMD speed as a Go or engine gain.

[FAST '19 Finesse](https://www.usenix.org/conference/fast19/technical-sessions)
changes feature selection to improve candidate grouping; [2025 RabbitSketch](https://academic.oup.com/bioinformatics/article/41/5/btaf249/8120415)
shows that exact bottom-k feature extraction can merit its own performance
work. Neither result supplies a portable, drop-in replacement for ZeroS3.
The narrower hypothesis was to retain every original window and hash, but
process contiguous native bytes instead of maintaining a per-byte ring.
MA2245 saw 24–27% less bottom-k file-backed extraction CPU and 17–22% less in
the combined call, with exact output. MA2248 keeps the original buffer pool;
MA2249 is the independent clean qualification. MA2251 tests fused feature scans
against the improved dual path rather than double-counting the first gain.

No change to frozen chunk boundaries, fingerprint identifiers, similarity
ranking or on-disk format was proposed. Whole-index speed and cross-generation
reranking need separate evidence.
