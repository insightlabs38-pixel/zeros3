# LR881: Where a negative expiry memo can save work

[Primary literature and contracts](SOURCES.md) distinguish temporal
queries from asynchronous reclamation. An arbitrary time index is
unnecessary for the one negative eligibility test in the idle gate.
Compare the stock scan to caching the earliest matching initiation
at the same published journal position, recomputing cutoff each tick.

Reproduce `python3 lr881/simulate.py`. This is a deterministic
exposure model with the owner's one-hour default, 24-hour full recheck
and 128-item expiry cap, and also a six-hour control. Assumes a pass
can finish before the next tick; no policy edits except a model
source exercising ordinary unrelated journal churn.

For 65,536 entries over 72 hourly ticks:
- At a quiet young or unrelated roster, 69 eligibility probes touch
  4,521,984 rows stock vs 65,536 memo; three full passes remain.
- During the modeled expiry burst, scan work drops before the cutoff
  (1,507,376→65,584 total probe visits), but actual expiry visits 6,272
  rows with both layouts and the same 49 pass count.
- With journal churn on every tick, the dirty gate excludes all idle
  probes already. The memo removes no work; it cannot speed reclaim.

Count-only, not native time, external TTL timing, disk space reclaimed,
or a claim about production workload mix. MA3219 separately checks
the runner's exact cut and real expiration/reopen.
