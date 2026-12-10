# LR-SQLITE-RELOCATION: reversible interior-pointer normalization is immaterial

Two real generated SQLite databases were tracked through ordinary churn, incremental vacuum, and complete vacuum. SQLite integrity checks passed and 24 independently byte-restored page streams matched SHA-256. The shadow baseline reproduces ZeroS3's existing leading-prefix splitting policy; record bytes use a normalized common codec price, and full digest references plus reversible side fields are charged. These are comparable model bytes, not native allocated space.

| Page size | Retained states | Baseline price | Rightmost only | All child pointers |
|---|---:|---:|---:|---:|
| 512 | 1 | 4,400,291 | +0.009% | -0.294% |
| 512 | 3 | 10,044,913 | +0.013% | -0.090% |
| 512 | 4 | 11,098,132 | +0.100% | +0.018% |
| 4096 | 1 | 5,652,025 | +0.000% | +0.002% |
| 4096 | 3 | 12,201,720 | -0.024% | -0.056% |
| 4096 | 4 | 12,988,166 | -0.023% | -0.048% |

Masking all child pointers sometimes reduces the payload ledger, but the reference/side stream consumes nearly all of the benefit. The largest total win is 0.294% for the newest 512-byte-page database. Across four retained states both sizes are within about 0.05% of baseline; the 512-byte case is slightly worse. Do not extend the on-disk format for this signal. This does not rule out other forms of page-local redundancy, only these pointer-normalization variants under real repacking.
