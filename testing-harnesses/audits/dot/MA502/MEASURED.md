# MA502: known complete-frame extent can remove 2.56 MB per fixed read
**Promising, scoped, not selected.** Byte-exact source 1c823c54f7a5b57f51198d45d68813af015b3a500fb5c48bccd3fe2b01f5522f. Seventeen native recipe digests exactly match canonical. Four ablation modes preserve original bytes on nine native Zstd streams and 32 actual DuckDB pages. Twelve native model pages independently shrink the previous-position ring and history as expected. Normal checks and the producer identity pass; multiblock, race and standalone are in progress.

Real physical data: 8,640 measured, exact 4 KiB reads, mirrored processes across six workload cases, GOGC72. Time and allocation are separate.

* 16-column Zstd middle: 3,254,201 → 697,331 allocated B/op (−78.6% both processes). Process CPU falls 39.6% and 29.2%. This is not a wire/storage reduction.
* 128-column Zstd middle has effectively identical allocation (−0.6%, +0.3%) and CPU +31.2%, +0.8%. Do not assume either middle always reaches a modeled page.
* 16-column Zstd tail allocation stays unchanged in scope (−1.2%, +1.0%) yet CPU shifts −10.7% and +409.1%; 128 tail and plain controls also vary. These process timings alone cannot establish regression or mechanism. Keep the complete measurement. Condition on modeled page reads and repeat with the same-binary placebo in [MA506](../MA506/PLAN.md).

[Raw](raw) · [Ablation](raw/ablation.log) · [Physical summary](raw/summary.tsv). Existing large/formal history, hash cutoff, checks and recipe are unchanged.
