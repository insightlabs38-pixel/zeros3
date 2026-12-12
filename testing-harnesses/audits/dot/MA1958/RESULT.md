# MA1958: Full region graph parity on release histories

Compare stock DF79 with MA1957 on one unchanged, uncached store
per family, genuine curl and nginx source histories. Three
fresh-process paired rounds. Full canonical graph digest,
feature counts, and attempted encodes are exact in all runs.

| Region graph | Features | Stock / candidate median CPU ms | Stock / candidate allocated MB |
|---|---:|---:|---:|
| curl | 16,487 | 601.52 / 596.83 | 145.94 / 144.34 |
| nginx | 19,418 | 1731.53 / 1133.97 | 349.65 / 350.42 |

Timing was not stable enough for a whole-graph speed claim.
One nginx stock round ran at 1081 ms and was faster than its
matched candidate; curl pairs disagree in direction. The
isolated posting/feature measurements remain the evidence for the
patch rather than these noisy whole-graph medians.

Reproduce by rebuilding the pinned DF79 test binaries with
`ma1958_test.go`, `LR620/lr620_test.go` and optionally the
MA1957 patch, using LR620's exact archives. Set MA1958_ARCHIVES,
MA1958_ROOT, MA1958_FAMILY, and MA1958_ROLE. Seed once on stock,
then alternate `stock` and `candidate` roles on the same store.
