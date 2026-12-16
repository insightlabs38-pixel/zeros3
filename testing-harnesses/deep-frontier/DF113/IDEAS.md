# DF113 ideas (genuine, not done)

- Quiet small stores never seal their active segment (8 MiB) nor batch loose components (8 MiB pack floor), so
  after optimize their dead CDC data stays allocated indefinitely (h-issues 6.9 MB put, 9.7 after optimize, 7.2 after maintenance and compact, vs 4.7 MB steady state).
  An idle-time seal/pack trigger sized to the store, not a fixed floor, would reach steady state online.
- The persistent plan cache is 30-45% of converged allocation on stores under 10 MB (raw/lifecycle). Size it
  against data bytes, or drop entries for objects whose plan already converged.
- Native DELTA_BINARY_PACKED only if V2-page writers become common: bound today is 3.3% of logical (raw/dbp).
