# MA1344: one-pass sampler holds on actual dense ZMF4 packs

Three-arm holdout on verified dense fully live store packs,
including real V1 pack headers. Old, two-pass, and digest-only
one-pass estimators returned identical results and exact sampled
payload totals in all 21 groups. No writer or placement change.

| Fixture | Full index B / ms | Two-pass B / ms | One-pass B / ms |
|---|---:|---:|---:|
| Tiny source, 8,192 records | 916,496 / 1.094 | 195,744 / 1.101 | 457,968 / 0.932 |
| Mixed 4 KiB, 6,144 records | 903,688 / 1.733 | 314,008 / 1.734 | 510,472 / 1.694 |
| V1 source, 4,096 records | 593,296 / 1.091 | 183,840 / 1.018 | 314,768 / 1.028 |

The one-pass arm saved 44–50% allocation in every measured
pair and beat the original wall in 16 of 21. It preserves the
same index scan count as baseline rather than relying on a
second pass being warm. This passed the prespecified gate for
qualification on dense fully live raw packs only; leave other
packs and the compression decision unchanged.
