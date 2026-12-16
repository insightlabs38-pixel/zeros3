# F43 ideas beyond scope

- Pack envelope pieces into pack files instead of loose chunk files; loose-piece directory fan-out roughly doubles
  allocation for large residual envelopes (engine-wide, affects every XD/authority body).
- Bound or drop the AuthorityOptimize plan cache (~176-224 KB per optimized object); it makes optimisation a net
  loss on incompressible objects.
- Make bundles and revert carry gensrc bases and delta records instead of expanded bytes, so the transfer saving
  (megabytes -> kilobytes) is real rather than modelled.
- A delta-coded sparse-patch op inside ZS3D for dense scattered residuals (XD is up to 2.5x a compact patch).
- A word-SUB numeric residual transform for dense reinterpretations (ulp shifts, rescaling); only one synthetic
  case supports it.
- MT19937 seekability via jump-ahead polynomials rather than state checkpoints (checkpoints cost more than they
  save at 64 KiB spacing).
