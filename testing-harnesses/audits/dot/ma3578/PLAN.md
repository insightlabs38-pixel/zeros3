# Raw-only bounded per-slot scratch with genuine controls
MA3572 saved packed allocations but its compressed fixture
slowed, and the presumed loose fixture depended on default
placement. Explicitly require zero packed refs in the loose
fixture. Compare raw-only scratch against two stocks, with
large raw pipelined, raw serial, truly loose, compressed-only,
and 4 MiB raw (below activation) controls. An 8 MiB guard
prevents short completions from reserving a ring of arenas.
Workers borrow the arena indexed by in-flight slot; the
synchronous reader needs only one. Other callers of the
pack decoder keep existing scratch policy. Native objective:
keep major raw allocation win without compressed regression.
