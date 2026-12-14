# LR813 — Exact gap-coded native authority seal model

Grouped DF91 seals store each ordered frame's absolute offset even
when it starts immediately after the preceding one. Price forward
gaps and packed kind/zero-gap bitmaps using genuinely sealed ext4
groups from MA2885. Keep every full digest, frame length, tag,
and original replay order. No change to native authority format,
and no elision of CRC or retained checks in an engine.

Reconstruct the exact original seal payload from each lab encoding.
Price a synced physical shadow file with the original group body
and deliberately non-native modeled seal, plus unchanged active
group charge. Compare warmed metadata-only decoding against the
original varint layout. [DisCoGC (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/bian)
motivates charging full group bytes, not just seal size; it does
not provide ZeroS3's durability model.
