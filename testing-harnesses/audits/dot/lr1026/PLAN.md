# LR1026: independent byte and call prices on actual archive evidence

The 2026 [cloud OLAP comparison](https://arxiv.org/html/2611.33977v1#S4)
separates per-remote-request overhead from transfer size; we use the
form alone, not its parameters or remote assumptions. Apply the
two-term sensitivity to the exact MA4234 source bytes and packed calls
per archived range profile. Independently mark robust wins/losses and
crossover prices at cache-disabled and cache-enabled stages.
Retained disk, cache admission/copy, decompression and concurrency
are intentionally unpriced. No service-level recommendation.

The [size-aware SIEVE preprint](https://arxiv.org/abs/2610.21035)
motivates an orthogonal shard eligibility/byte-allocation holdout.
The [throughput-versus-hit-ratio analysis](https://link.springer.com/article/10.1007/s11134-026-09986-1)
makes the negative control explicit: more cache hits or fewer modeled
source requests must not be translated to a CPU or throughput claim.
