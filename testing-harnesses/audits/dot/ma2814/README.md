# MA2814: standalone active-segment footer reservation

Reserve 64 bytes for the footer when allocating the existing index buffer. The footer fits in place instead of reallocating and copying the complete index. No change to bytes, write count, sync order, or publication protocol.

- In the prior [MA2811 paired experiment](../ma2811/README.md), this design saved 4.26 MB (44%) of allocation at 65,536 rows. This standalone qualification did not rerun the performance matrix.
- At 65,536 rows, both native sealed files matched the prior V1/V2 SHA-256 anchors exactly, including V2 under race. Each dense replay validated eight signed responses.
- Focused normal and race checks passed. Five simulated interruption points from index sealing through rename and final seal recovered all acknowledged objects and passed deep verification.
- Native Linux amd64 and arm64 builds passed. Producer closure digests matched the pinned owner; the source-stamped patch reapplied with no fuzz. This tests process interruption, not hardware power-loss atomicity.

See [method](METHOD.md), [patch](sealed-segment-footer-reservation.patch), and [receipts](raw/byte-proof.txt).
