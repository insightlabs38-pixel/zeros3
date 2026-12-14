# MA3055 · Bound the inventory fixture and force a real write during mark

MA3045's readiness change passed 56 ordinary repeats, but four passes
in one fixed-arm process took 37–58 s each with six processes on one CPU
and the 240 s process budget expired. That extreme stress was inconclusive.
This fixture bounds each worker to 48 posts, synchronizes their initial
orphan input, and explicitly performs one unrelated publication after
maintenance establishes its mark. Verify it survives by exact readback.
Keep the existing exact candidate/physical comparisons and reclaim
assertions. Compare under a bounded two-CPU run with incremental receipts,
and race-test. Production engine bytes stay unchanged.
