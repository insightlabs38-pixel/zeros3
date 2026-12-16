# LR1084: larger files can sharply reduce sparse projection transfer
Same controlled 512-column generator at four row counts and two Vortex 0.97 writer modes. For every projection, decoded data equals its actual Arrow input. Both modes reach the same cliffs; compact changes physical size by at most 760 bytes here, so it is not the solution.

| Rows (default writer) | Object bytes | Six spread columns | Eight spread columns |
|---|---:|---:|---:|
| 7,168 | 5,375,136 | 4,430,252 | 4,651,484 |
| 8,192 | 6,095,688 | 5,031,124 | 5,283,332 |
| 9,216 | 6,877,424 | 211,960 | 5,915,556 |
| 10,240 | 7,580,480 | 220,408 | 6,547,772 |

A 12.8% larger default file at 9,216 rows used 95.8% fewer bytes for six selected columns, but eight still merged. The larger six-column gaps cross the stock 1 MiB merge limit; files remain readable and ordinary metadata demand is unchanged. This is a local HTTP observation with synthetic row values, not a recommendation to pad/rewrite files or claim lower query latency.

Compare [WaRP, Oct 2026 preprint](https://arxiv.org/html/2610.29689v1), which plans from actual per-query intervals, estimated concurrency and request budgets rather than using a gap threshold as the decision. Its authors evaluated ANN in Lance on AWS S3; neither their gains nor latency model can be assumed for ZeroS3. Adopt the distinction between a predicted plan and physical layout: calibrate under controlled read mixes first, then compare weighted grouping with exact signed client outputs. The legitimate default remains unchanged.

Reproduce by running generate.py on LR1080 sweep.py, then each row-count case with LR1084_ROWS and each writer with LR1084_COMPACT=1 or unset. Reuse LR1080 wheel pins and run summarize.py.
