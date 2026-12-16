# LR974: sampled distance does not beat known checkpoint order

[ZipLLM §3.4.3 and §4.4](https://www.usenix.org/system/files/nsdi26-wang-zirui.pdf)
uses full aligned Hamming distance for family inference and selects a compatible
base when lineage is unknown. [ULPack §3](https://arxiv.org/html/2610.14184v1)
suggests an ordered residual as a more direct local size predictor. The test here
is narrower: rank two already-matched bases for each of three timestamps, three
families, and three roles by sampled bit distance or ordered-residual bit length.
The comparison is to actual 16 KiB compressed bytes from LR972, not to entropy.

| One-frame sample, 256 elements | All 324 choices: misses | Latest only (108): misses |
|---|---:|---:|
| Closest timestamp, no samples | 24 | 0 |
| Sampled Hamming | 56 | 12 |
| Sampled ordered residual | 48 | 0 |

Across 1,944 ranked observations, all stratified samples touched 16 windows
per candidate. Even the strongest all-target sampled arm (1,024 ordered
samples, 16 windows) missed 38/324 versus 24/324 for timestamp, and incurred
22,463 total extra bytes versus 21,720 over the 12 repeated choices. For
the newest checkpoint in each actual trajectory, known chronology already
picked the lowest measured edge price on all nine roles.

Hold the sampled search when known aligned chronology exists. This result
does not test cross-family identification at full model width. The count of
windows is source geometry, not a proof of 16 separate storage reads.
DF110/111 already sorts eligible ZN7 bases by shared tensor bytes then
checkpoint proximity. This experiment supports leaving that proximity
rule alone when timestamps and shared shape are known; it says nothing
about choosing among unrelated kind-8 catalog candidates.
Reproduce after LR970/LR972: run screen.py with Python 3.12+.
