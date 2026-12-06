# MA196 complete: one-pass resident table/filter build (preview only)

Separate scans revisit already-sorted locRec rows. Four variants tested
stock separate, fused stock bucket loop, fused row-centric, and separate
row-centric. At 1,048,576 rows (10 rotated samples), row-centric fusion
cut the isolated builder from 21.39 to 17.92 ms on uniform prefixes and
19.34 to 16.33 ms on clustered prefixes; all four allocated 3,416,088 B.
At 131,072 rows the isolated gain was 3% or less. The preview takes the
fused path only for fresh filtered builds at >=262,144 rows, never for
inherited OR filters. Every table entry and filter word is identical.

True ext4 open on 256 native packs x 4,096 inputs, all-resident, warm page
cache, same fixture and alternating binaries: independent confirmation
(24 opens/variant per lane) was **207.72 -> 211.44 ms (P2)** and
**159.89 -> 155.70 ms (P4)** at effectively identical allocations.
First panel showed P2 consistently slower and P4 mixed. The measured
phase advantage is not an end-to-end reason to select this, and the P4
gain is small versus block variability. The smaller 128 x 1,024 control
is below the dispatch point and showed order/run noise. No default or
selected source changes; preserve the tested preview for revisiting if
fresh table/filter construction dominates a different open pipeline.

**Verification:** isolated exact table and Bloom oracles at 1, 16K,
262K-1, 262K and 1M rows, plus inherited filter OR; native focused
locator/direct pack race regression 141.655 s, standalone build and
single-file vet passed. Baseline selected SHA-256:
`cef074bd5793b1fa217806b9106cfe3532fe10c318b5f237e66446a150438cbd`.
Preview SHA-256:
`c95edad1311c31a8f87a3297e710bcd998d65b8acd74a1dab8aa3c366a91cb7d`.
