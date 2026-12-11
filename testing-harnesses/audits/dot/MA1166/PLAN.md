# MA1166: compare the two corrected prefetch paths under real pressure

If MA1165 keeps DF70's exact accounting stable, compare three arms against the same signed live-cache trajectory: original double-count risk, MA1161 owner-only counting with a second lookup, and MA1165 owner-only counting without reacquiring the lookup lock. Six counterbalanced rotations, 2/4 MiB steady chunk-cache capacities, scan/recurring phases, no per-request purges. Same source history and observables as LR435 so its 4 MiB cost signal is independently testable.

Exact data, no fallback, deep verification, misses, admits, evictions, shard throttle snapshots, paired CPU/allocated bytes. Use the full comparison before changing any recommendation; distinguish fewer counted misses from physical reads. No production deployment regardless of outcome.
