# MA1513: stage-two raw-compression sampling near a rewrite decision

Price every trial record with ZeroS3's native encoder and verify its replay against the original bytes. Mix release-derived text with compressed Git/FFmpeg bytes, across 48 synthetic pack tables and 16 resampling seeds each. Compare the exact weighted payload saving against the raw pack's V2 framing plus payload, with zero reclaimable bytes and the 25% cutoff. This is a shadow of the screen, not actual pack rewrite results or inclusion of dictionary/repack output effects.

| Rule | False accepts / rejects | Sampled payload | Needless rewrite estimate | Potential missed saving |
|---|---:|---:|---:|---:|
| Baseline | 73 / 110 | 124.42 MB | 213.12 MB | 101.22 MB |
| Narrow ±0.08 band | 53 / 98 | 149.89 MB | 184.91 MB | 102.06 MB |
| Band or fewer than 3 unique records in large pack | 71 / 77 | 206.01 MB | 250.04 MB | 69.99 MB |
| Always extend | 70 / 77 | 233.67 MB | 249.61 MB | 69.99 MB |

Counts sum over fixed paired seeds; bytes are modeled sample records, estimated needless input rewrites, or potential payload savings, not actual device traffic. The narrow band reduces wrong counts while keeping costly wide-record misses; unconditional extension improves mean absolute error yet would rewrite more needless bytes. This is deliberately threshold-rich, unlike the released DF72 receipt. No new default. Future calibration needs live workloads with actual near-threshold candidates and a fixed per-pass byte/CPU budget.

Reproduce at DF71/72 with the supplied Go test and the Git/FFmpeg inputs from MA1510, curl source sample from LR508, plus the pinned engine source, arranged as the relative file paths shown in the harness.
