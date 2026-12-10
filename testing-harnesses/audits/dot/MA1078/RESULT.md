# MA1078: contiguous fixed-value transfer on native Parquet replay

Transfer complete fixed-width nonboolean records from verified cursor groups in spans. Preserve ordinary next at group boundaries, length bounds, count and cursor state. No backing-store format change. Compare bulk alone, preallocation alone and their combination, each rotated against two unchanged runs.

Whole-file paired ratios for bulk alone: Arrow LZ4 0.68/1.00/0.77; Arrow Brotli-Q6 0.97/0.89/0.90; wide plain 0.89/0.90/0.85; wide Snappy 0.98/0.81/0.42 (last unchanged pair differed by 4.59×; do not quote the 0.42). Whole allocations fell 6.6% on LZ4 and ~2% on wide Snappy/plain, and rose 3% on Brotli-Q6. Range times mixed and noisy. Preallocating on top did not consistently help, with a roughly 22% allocation increase on Brotli-Q6, so keep only bulk for clean qualification.

All checksums, counts and byte statistics matched on full replay, 4 KiB and 32 KiB. The repeated native matrix also passed under race. These are local decoder/reconstruction measurements, not signed transport timings. MA1081 qualifies new packing and signed checks separately.
