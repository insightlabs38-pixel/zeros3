# LR647: historical promotion on current DF80/DF81
Pinned `4074ce8cc838b1dfee37962979978d1adcefa1ea` (LR644 replay).
Actual three old-version promotions each on archived curl and zstd
releases. Exact current bytes local after each conventional rebalance,
and protected local backup restored exactly in all four arms.
Hot copy uses ordinary verified packs; the second copy is a no-op.

| Family | Full placement GET + PUT | Bounded hot-copy + placement GET + PUT |
| --- | ---: | ---: |
| curl | 75,827,708 + 37,813,392 B | 8,280,330 + 685,901 B |
| zstd | 42,151,340 + 20,994,708 B | 7,341,176 + 685,833 B |

Totals fell 92.1% and 87.3%. Both arms ended at +24,576 ext4 allocated
bytes above initial local placement in both lanes. Visible payload
objects before collection were 4 vs 2 (not total live cloud storage).
The current hot-copy wire cost rose relative to LR644's DF79 4.9 MB,
but avoided almost all upload and most backend read bytes. Isolate
DF80 readahead from copy and rebalance before porting any control.

No production change, no remote billing inference. Copy the two tests
to the pinned Go package, set `LR631_CORPUS` to the LR631 release inputs
and `LR642_EXT4` to ext4 workspace, then run:
`go test -short -v -run '^TestLR647CurrentRepeatHistoricalPromotionLifecycle$' -count=1`.
