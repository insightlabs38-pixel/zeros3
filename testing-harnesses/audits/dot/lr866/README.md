# LR866 — matched boundaries on structured SQLite snapshots

Eighteen real SQLite files created by applying official release-tree
edits, in incremental and VACUUM layouts. Each passed an integrity
check and exact row comparison before replay. One training snapshot
(curl, first, incremental); the other 16 layouts are holdouts and
the training release's VACUUM counterpart is recorded but not replayed.
All 16,384 gating oracle boundaries match.

No width meets the measured ±10% mean chunk-size guard on all four
holdouts. The only curl-qualified arm was the one-byte reference:
−991,462 unique bytes (−2.5%) incremental but just −121,485 (−0.3%)
after VACUUM. All two-, four- and eight-byte arms fail even the curl
size guard. All widths fail the libarchive size guard (roughly 31–33%
shorter). The measured SQLite result does not transfer to the paper's
Redis workloads, nor does any size-unmatched unique-byte number show an
improvement from the boundary rule. Keep Gear as incumbent, without a
new production format or accelerated-throughput claim.
