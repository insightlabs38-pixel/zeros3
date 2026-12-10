# MA1083: exact fixed-width group seek, held

On top of MA1081, compute a byte offset only within the selected already-verified group, when its fixed-width records cover the selected item. Preserve the ordinary scanner for variable-width rows, level runs and incomplete-group handling. A 5,080-point valid seek matrix (eight widths, five group sizes, 127 offsets) checked exact record bytes and identical component-replay stats; scopes passed under race, including whole and range replay of four native files.

On wide Snappy's 4 KiB control, the candidate ran at 1.33–1.51 ms. The faster unchanged repeats already ran at 1.32–1.52 ms; a second unchanged repeat in every round was slower. Comparing medians alone would manufacture a roughly 33% win. The native allocation receipts were unchanged, LZ4 was mixed, and no robust benefit emerged. Preserve the experiment but leave this optimization out of the clean native stack.
