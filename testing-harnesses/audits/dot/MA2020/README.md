# MA2020: reuse the disk-page serialization buffer
Pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. A
cache fill or a scan seed can reuse its private byte buffer while
leaving the actual cache records, CRC, positional write, reservation,
statfs checks, eviction and error handling untouched.

Three alternating pairs; same signed backend payload and page writes
per phase (265/787). Across pairs, median process allocation for four
signed cold whole reads was 24.64→20.04 MB, and deep verification
86.31→72.36 MB. Every pair reduced allocations, with variable
magnitude; CPU was noisy. Signed whole GET grouping varied (12–15)
with identical bytes; deep verify used 28 GETs in both arms. Every
fresh reopen served all objects exactly with zero backend bytes.

Measurements include both in-process endpoints. These are allocation
totals, not retained heap or filesystem footprint. The test-only
switch forces stock per-write allocation for the control. Candidate
qualification is tracked separately in MA2024.
