# LR418: generic wrapper wire multiple overcharges metadata-heavy roots

The existing generic read cache charges four times serialized bytes plus 256. Native verified wrappers retain parsed member/index arrays and copied recipe/frame bytes, not a fixed multiple of their serialized form.

| Native wrapper | Existing charge | Explicit retained capacity | Independently held heap |
|---|---:|---:|---:|
| Wide plain Parquet | 648,620 | 167,512 | 147,519 |
| Wide Snappy Parquet | 648,612 | 167,512 | 113,702 |
| Wide Snappy SST | 854,964 | 378,936 | 357,439 |

Small formats' heap deltas were noisy; do not claim they retain zero bytes. Existing estimates remained above observed large capacities, but this evidence motivates a narrower conservative Parquet-only charge. MA1109 checks actual signed cache behavior; no generic estimator proposal follows from only three large controls.
