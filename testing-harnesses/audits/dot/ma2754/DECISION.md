# Portable protection against all-live group churn

Carry forward MA2750 alone on the exact owner base. Accumulate
data/tomb frame bytes as derived index state during append/reload;
do not change the format, utilization reporting, stale/tomb/underfilled
selection or explicit forced-compaction cases. Require no repeated
writes through reload at default and dense targets, while native
growth and tombstone tests produce identical semantic receipts.
Repeat real B9 and producer tests under race; verify clean apply,
generated-only sealing and Linux amd64/arm64 builds.
