# LR597: an offline rewrite-byte budget is not a source-pack count

Use native DF79 replacement on five mixed-size candidate packs with different live populations and a 7 MiB estimate of staged replacement space. Compare greedy expected reclaimed bytes, greedy reclaimed per predicted write byte, and exhaustive best predicted benefit for this small candidate set. Study separates the prediction from physical st_blocks after apply. Both independent and overlapping Go SSA source-derived bodies, two rotated repeats. All 588 signed survivor range checks after reopen matched.

| Data | Selection | End allocated bytes | New pack bytes |
|---|---|---:|---:|
| Independent | Benefit-first | 37.60 MB | 6.70 MB |
| Independent | Ratio / exact predicted optimum | 34.84 MB | 3.94 MB |
| Source-derived | Benefit-first / exact predicted optimum | 25.27 MB | 7.06 MB |
| Source-derived | Ratio | 26.66 MB | 4.41 MB |

Ratio ranking can free more and write less (independent), but is not universally optimal (source-derived). The latter is a real trade: ratio pays 2.65 MB fewer writes but leaves 1.39 MB more on disk. The exhaustive result is a small fixture bound, not a scalable online selection method. No default ranking change.

Reproduce by using the exact LR596 fixture (`LR596_CORPUS`) and running `go test -short -v -count=1 -run '^TestLR597BudgetedRepackOptions$'` on an ext4 scratch volume via **GOTMPDIR**.
