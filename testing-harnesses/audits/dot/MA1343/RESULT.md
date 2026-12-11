# MA1343: retain only digests for one-pass exact sampling

A third arm streams the checked index once, storing only its
32-byte digest rows to complete the existing exact duplicate
check. It does not keep full entries or the cumulative-rank
array. Estimates, sampled bytes and budget errors matched the
current sampler and the two-pass variant in all 84 groups.

Full-pass allowance, medians over seven alternating rounds:

| Raw geometry | Baseline alloc / time | Two passes | One pass |
|---|---:|---:|---:|
| 65,536 × 128 B | 4.99 MB / 9.24 ms | 0.67 MB / 6.20 ms | 2.77 MB / 5.72 ms |
| 2,048 × 4 KiB | 372 KB / 1.66 ms | 202 KB / 1.46 ms | 268 KB / 1.46 ms |
| 128 × 64 KiB | 303 KB / 0.89 ms | 353 KB / 0.98 ms | 357 KB / 0.95 ms |

The one-pass arm beat baseline wall in 7/7 dense and 6/7 medium
pairs, but not in the small-index lane. It removes the need for
a second index pass without relaxing any integrity checks, at
the cost of more temporary memory than the two-pass alternative.
This is warm local evidence, with no device-cold claim.
