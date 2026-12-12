# MA1903: Exact similarity ranks with independent rolling chains

Stock, prior [MA47](../MA47/) contiguous-only path, an in-loop full-sketch
threshold sieve, and four scalar chains. Reused the production
similarity reader so its full SHA-256 receipt and consumed count were
verified. All 36 timed cells matched; 84 partial-boundary combinations
and additional short, k and empty controls also matched.

| Source | Stock / MA47 / sieve / four-chain CPU per call |
|---|---:|
| Unaligned 6.5 KiB | 34.17 / 30.24 / 23.24 / 19.63 µs |
| Authentic 2 MiB Go archive | 10.71 / 9.52 / 6.48 / 5.76 ms |
| Repetitive input | 12.61 / 12.31 / 11.45 / 10.90 ms |

Medians of three repeats. No change to hashes, bottom-k values, chunk
boundaries or reader semantics. Pool-related allocation variance is
not assigned to the loop. [LR614](../LR614/) describes the work
decomposition from recent literature. Stage-level holdout is separate.
