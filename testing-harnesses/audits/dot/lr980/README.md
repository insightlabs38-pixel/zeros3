# LR980: price residence before and after reclaim separately

[DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf)
separates capacity spent on stale data from compaction writes.
[XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
shows that independent stage-local decisions can duplicate physical
writes despite a valid logical representation. [Waiting to
Decompress, CIDR 2026](https://vldb.org/cidrdb/papers/2026/p34-kipf.pdf)
frames compression as a break-even problem across compute and capacity.
These measurements do not transfer to ZeroS3. Our narrower question:
how long can the optimizer carry excess allocated blocks before a
hypothetical future saving ceases to pay even in byte-time?

MA4104 exact normal/race inputs: +630,784 B after ordinary reclaim,
versus a predicted 209,449 B modeled reduction. Simulate a later
recompression that realizes 25/50/75/100% of the modeled saving.
If it does not finish during retention, the higher observed footprint
persists; the probability grid is sensitivity only. Normalize any
one-time CPU or write cost as a separately assumed byte-time/H charge.
Do not treat it as a measured I/O quantity. No capacity price is assumed.

- Full savings, guaranteed completion and zero extra cost: must settle
  before 24.9% of the retention horizon.
- Half savings with guaranteed completion: 14.2%; with 90% completion:
  4.7%. With 75% completion, even the full modeled saving does not win
  at zero delay in this two-outcome model.
- Full savings at 90% completion with cost equivalent to 10% of the
  modeled savings over the horizon: maximum delay 13.8%.

This model is conditioned on one held fixture, assumes a stable CDC
control, and does not establish the future physical footprint or
probability. MA4134 tests explicit native recompression before revising
those assumptions. Peak staging bytes and write work are still separate.
Reproduce: `python3 lr980/screen.py >lr980/sensitivity.json`.
