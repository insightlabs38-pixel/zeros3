# MA3171 · Compact snapshot session identifiers, initial proof

Both legacy and paged snapshots passed 15 exact signed comparisons
each for real historical objects, absent keys and closed-token
fallback. The existing session tests and fuzz seed corpus passed.

In a separate 32,768-entry fixture, accounting fell from 4,653,056 to
3,080,192 bytes (1,572,864 less, 48 per row). Building the index over an
already decoded descriptor allocated exactly 2,097,328 bytes either
way. The compact form allocated one string per extracted manifest ID
when forced to escape, versus zero for stock. The wide fixture reuses
one actual manifest across synthetic keys, so charge is not a live
heap or workload latency measurement.

Hold the default until the live-heap benefit and signed per-read cost
are measured together on independently opened, wide restore sessions.
Neither on-disk descriptor encoding nor reply bytes changed.
