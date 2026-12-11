# LR477: projection in an actual key-ranked maintenance stage

Compare LR473 full ranks versus selecting and projecting only the live manifest digests present in planned hot batches. Both arms use the same rank placement and normal pack writer. All 24 reopened assets passed deep verification; 46,824 sampled visible object reads were exact. Within each pair the output pack content IDs matched.

| Native fixture | Full → projected rank slots | Allocated through repack | Faster pairs |
|---|---:|---:|---:|
| 8,192 roots, full rewrite | 8,192→8,192 | 150.81→149.45 MB | 2/4 |
| 16,384 roots, initial one-source fixture | 16,384→16,384 | 292.61→289.02 MB | 2/4 |
| 16,384 roots, genuine one-of-16-source selection | 16,384→1,024 | 68.21→62.86 MB | 2/4 |

The initial source cap was a control, not sparse: the store had one source pack so the cap still rewrote everything. A separately stamped replay sealed every 1,024 inputs, selected exactly one source and copied 2,048 records in either arm. Allocation fell in all four pairs; no consistent repack speedup. Results label maintenance allocation, not retained service heap. Next try reusing the existing mark table's verified current-root index to avoid a second scan altogether.
