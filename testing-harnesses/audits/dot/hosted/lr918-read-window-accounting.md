# LR918: separate journal comparison tails from segment gaps

[DF104 report](https://github.com/insightlabs38-pixel/zeros3/blob/b82b981af56f90bbc8201e3eb055948b738b2ffa/testing-harnesses/deep-frontier/DF104/README.md)
reported 7.4 MB of additional I/O during segment-unit discovery.
[MA3383](../ma3383/README.md) counted 64-to-256 reads when checking
already-decoded units against the journal. These are different
steps. Do not attribute the same bytes to both.

[ThinkAhead, FAST 2026](https://www.usenix.org/conference/fast26/presentation/chen)
separates read amplification from I/O scheduling;
[DPAS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/seo)
shows completion overhead can vary even when transfer size is
unchanged. Neither supplies an appropriate gap size for ZeroS3.

In a serial service model, merging one G-byte gap pays only when
G/B is below the cost of an additional read. At 1 GiB/s, 64/256
KiB cost about 61/244 us; at 4 GiB/s they cost 15/61 us. These
are envelopes, not measured timings. Sparse holes, warm cache,
readahead and sealing alter both terms. MA3383's widest synthetic
control traded 63.96 MiB for 192 additional reads.

Keep gap cutting experimental. Use MA3389 to establish whether
tail-only trimming costs fewer bytes in actual shared opens.
If further optimizing discovery, measure per-segment gap extent,
resident versus cold pages, exact read counts, and A/A controls.
No scheme may skip an authenticated unit or journal comparison.
