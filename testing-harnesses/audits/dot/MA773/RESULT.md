# MA773: Tail-only ordering validation — HOLD

Exact DF63. Checked shared prefix permits an exact comparison of the old and new tails before replacing reconstructed key scratch. Tested alone and with separator reuse when the separator lies within the shared prefix. All native open shapes passed exact namespace/history/metadata comparison against journal replay and no controls changed the checkpoint outcome.

Best allocated-byte ratios were 0.997 single bucket, 0.996 many buckets, and 0.997 history-heavy. No reproducible CPU saving; many-bucket medians were 1.099 and 1.117 for the two variants. The normal replay path was neutral in allocated bytes and CPU measurements were noisy. No candidate. Do not stack this with MA772 or treat equivalent checking as evidence of improvement.
