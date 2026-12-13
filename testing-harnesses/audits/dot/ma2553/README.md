# MA2553: enumerate out-of-order completion schedules for a bounded ring

Explore legal claim, completion and consumption events for windows
of 1–8 slots and enough reads to wrap several times. All outstanding
IDs lie in one interval of width W and are therefore unique modulo W.
Consumption copies the value and clears readiness before advancing
the claim window; a later read cannot observe the old ready marker.
The model checks overwrite, stale-slot and dead-scheduler cases.

This is a hosted state-machine check, not a live Go race proof. It
does not model byte-buffer ownership, cache/prefetch I/O, cancellation
or reused read plans. MA2552 covers the actual engine separately.
Reproduce with `node model.js`.

Result: all seven windows, 14,451 reachable states and 59,536
distinct tested transitions across those windows, terminated without
overwrite or stale consumption. This supports the narrow scheduling
invariant only; it does not substitute for MA2552 native results.
