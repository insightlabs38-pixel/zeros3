# MA3140 · Program-cache fills did not displace this foreground set

Sandwiched an actual read-only optimizer pass between signed range
replays on the windowed and XD fixtures. Across eight arms, all 576
foreground byte ranges matched, and the paired optimized plans were
exact. Each pass made only three whole-source materializations,
rather than the repeated reads used by the MA3125 stress fixture.

With 16 MiB and the windowed fixture, stock admitted 94 programs
during the pass; the probe-only arm admitted none. Neither evicted
programs and both hit 78 times in the final foreground pass. At
128 KiB both behaved alike in the actual windowed planner, with 39
final hits and three first sightings. In XD, stock inserted five
each time, but both arms had matching post-pass serving counts.

No real contention benefit was demonstrated here; keep the default.
These are exact points and cache counters from a native focus
screen, not a stable wall-time/RSS result. A future test would need
an already crowded serving cache with plausible source replacement
rather than assuming duplicate admission implies eviction.
