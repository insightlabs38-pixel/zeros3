# MA2612: real multi-MiB authority spool holdout

Require three genuine signed authority imports from independently
edited 12 MiB objects against actual previously imported bases.
Contrast MA2604's normal 16 MiB lookahead with a 1 MiB cap.
The observer records real temporary files and file sizes when a
prepared export is ready, without gating execution. Require
exact payload and order, matching transfer stats, and temp removal.
Observed file counts are sampled lower bounds, not instrumented
process RSS. A fixture that doesn't actually choose the closure
or create a >1 MiB spool is not a positive result.

All three real signed imports preserved exact bodies, listing
order and transfer stats (9,525,084 B). The 16 MiB cap staged
three files simultaneously (9,525,084 sampled bytes). The
1 MiB cap deferred all three and peaked at one 3,176,487 B
file at the ordered head. All files were removed. Wall time
was 207/218 ms in this one paired run; no throughput trend
or universal staging threshold is established from it.
