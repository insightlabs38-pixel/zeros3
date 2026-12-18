# Scoped statistics reproduction

In disposable worktrees, use the pinned history fixture helper in the ordered-prune reproduction directory, plus the scoped test here. Build stock/candidate test binaries with the same Go toolchain. Both binaries must reopen the same saved fixture; use AUDIT_ORDERED_HISTORY_FIXTURE. Record complete JSON scope digests before timing. Interleave baseline/candidate/baseline brackets; retain per-scope allocation and time. Use the actual command `zeros3 stats -store STORE -json`, optionally passing `-bucket`, `-prefix`, or `-key`, and compare stdout bytes across binaries.

The bucket-only and bucket-plus-history-copy removal arms are in arm.py. The raw-totals transform processes the persisted framing and thus requires validation parity, not just equivalent successful output. It is applied after the both transform for reproduction. The accepted native change is part of the single cumulative patch.
