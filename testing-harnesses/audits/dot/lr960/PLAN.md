# LR960: entropy separation paid per random-read window
[Approaching Shannon Bound, ISCA 2026](https://arxiv.org/html/2606.15789v1)
aligns entropy decoding with GPU tiles. [Exponent concentration,
ICLR 2026](https://openreview.net/pdf?id=XI1CeufywD) explores
different floating formats; [incremental snapshots, 2025](https://arxiv.org/abs/2505.09810)
measures byte grouping and delta across revisions. None supplies a
ZeroS3 pack cost, disk I/O, or storage correctness result.

Compare the actual new owner's independent record compressor with
a reversible BF16 exponent plane + raw sign/mantissa byte. Pay
8-byte offset, 32-byte guard and one byte class per independently
readable window in every variant, and the plane's own length field.
Sweep 4/32/256 KiB, two generated model revisions and uniform
control. Check full bytes, guarded 4 KiB scattered reconstruction,
and count real coded bytes touched in memory. Not the older
DF110 version-delta probe, not a new format/codec recommendation,
and do not extrapolate ideal tiled GPU entropy or latency.
