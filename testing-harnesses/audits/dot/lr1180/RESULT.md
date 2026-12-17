# LR1180: wide extrema do not clear this Gear holdout

Used pinned public curl train and curl/CMake validation archive pairs.
Exact frozen DF123/124 Gear boundary source extracted by the launcher.
Each alternative pivot picked on the earlier curl pair by closeness to
Gear mean and p95 chunk size only. All overlapping candidate cuts agreed
with the ungated comparator. Reuse required SHA-256 and exact bytes.
Timing is isolated scanner+histogram in fixed arm order, not a system claim.

| Corpus | Width | Train mean | Holdout mean / p95 | Reused bytes (%) | Median scan ms |
|---|---:|---:|---:|---:|---:|
| tar curl | Gear | 125,095 | 122,449 / 262,144 | 3.15 | 11.62 |
| tar curl | 1 | 126,717 | 129,724 / 262,144 | 2.33 | 20.76 |
| tar curl | 2 | 127,049 | 129,724 / 262,144 | 2.72 | 24.69 |
| tar curl | 4 | 126,720 | 123,024 / 262,144 | 3.54 | 23.90 |
| tar curl | 8 | 123,822 | 119,654 / 262,144 | 2.73 | 21.89 |
| tar cmake | Gear | 125,095 | 127,891 / 262,144 | 4.95 | 35.15 |
| tar cmake | 1 | 126,717 | 124,302 / 262,144 | 3.24 | 81.15 |
| tar cmake | 2 | 127,049 | 148,155 / 262,144 | 2.58 | 79.33 |
| tar cmake | 4 | 126,720 | 142,631 / 262,144 | 2.58 | 81.54 |
| tar cmake | 8 | 123,822 | 122,137 / 262,144 | 3.12 | 71.42 |
| gz curl | Gear | 62,526 | 56,678 / 109,629 | 0.00 | 1.63 |
| gz curl | 1 | 64,961 | 65,713 / 66,315 | 0.00 | 4.36 |
| gz curl | 2 | 63,484 | 63,862 / 125,858 | 0.00 | 4.82 |
| gz curl | 4 | 129,153 | 110,591 / 262,144 | 0.00 | 4.69 |
| gz curl | 8 | 129,153 | 110,591 / 262,144 | 0.00 | 4.14 |
| gz cmake | Gear | 62,526 | 70,208 / 132,597 | 0.00 | 5.10 |
| gz cmake | 1 | 64,961 | 65,598 / 66,342 | 0.00 | 12.21 |
| gz cmake | 2 | 63,484 | 67,297 / 131,025 | 0.00 | 16.46 |
| gz cmake | 4 | 129,153 | 119,160 / 262,144 | 0.00 | 29.51 |
| gz cmake | 8 | 129,153 | 119,160 / 262,144 | 0.00 | 11.74 |

Hold: the near-size-matched four-byte curl TAR trial gained 0.39 percentage
points of raw cross-release reuse, with about twice the scan time. That
reversed on CMake TAR (lower reuse, more scan time), and all gzip reuse
was zero. The widest gzip alternatives failed size matching entirely.
This does not refute the paper: different comparators, release data, and
no SIMD. Without broader gains even before pack layout and migration
cost, leave the frozen CDC unchanged.
