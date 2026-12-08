# LR359: frozen P+D grouping does not generalize enough for selection

Independently acquired exact npm tarballs of webpack, ESLint and YAML (six stable versions each; see SHA-512/version and per-member SHA-256 receipts), plus SPDX from LR337. Nothing in the four external cohorts tuned P+D kind placement, 32 KiB cap or 256 KiB retained scratch. Native optimizer lifecycle completions across both modes, with exact retained/final key sets. Grouping order only from scoped trace; benchmark from later real post-prune and warm. 48 matched replay cells, 3,414 exact reads. Two matched Python brackets; not Go engine wall or disk-cold latency.

| New family | Native → fixed P+D blocks | Warm CPU µs native → P+D | Conservative warm ratio | Post-prune conservative ratio |
|---|---:|---:|---:|---:|
| ESLint | 991,232 → 815,104 (−17.8%) | 412–691 → 894–979 | 2.37x | 2.38x |
| SPDX | 1,093,632 → 1,093,632 (0%) | 23–24 → 24–25 | 1.05x | 1.17x |
| webpack | 671,744 → 569,344 (−15.2%) | 450–520 → 589–604 | 1.34x | 1.43x |
| YAML | 73,728 → 57,344 (−22.2%) | 55–96 → 94–95 | 1.71x | 1.90x |

Only two of four meet both explicit warm bounds, with noticeable sampled post-prune CPU costs even there. The held-out gate fails. Keep original native compressed frames as the leading general packing strategy; keep TypeBox/webpack/YAML selective grouping evidence for a future low-overhead engine-bound test, no preset chosen. Preset DEFLATE dictionaries also failed broad transfer (LR353). This does not refute smaller authenticated sub-indexed groups or a better co-access predictor.
