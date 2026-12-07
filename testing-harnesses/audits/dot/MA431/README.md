# MA431: exact arithmetic skip for constant runs in Gear CDC

Frozen CDC v1 uses H(next)=2H+G[byte] modulo 2^64. On a run of one byte, H+G is multiplied by 2 each iteration. After the full 16-bit predicate lookback, the low mask bits no longer change. Replay and check the entire prefix normally (a cut there is legal), then skip only verified identical runs with the full high/low arithmetic update. Masks wider than the frozen lookback use the original scan. This never changes boundaries or CAS identities.

Native controls compare exact terminal hash and first cut across 8,000 randomized streams, all byte repeated values, and global frozen CDC goldens with irregular stream segmentation. Native DF45 and the focused race tests passed. In five repeats, sparse scan took 5.42 → 2.29 µs and all-zero took 115.30 → 20.39 µs; random was 5.32 → 5.51 µs. Tracked engine source was essentially unchanged (1.794 → 1.790 ms), but the genuine compiled Go tool slowed from 5.99 to 6.75 ms. The sparse wins do not justify a default at this point. Continue with a cheap phase-density gate and compare a separate real-binary control rather than tuning the selected algorithm against only repetitive input.

Apply to selected MA429. Run native TestMA431ExactConstantRuns, TestCDC_V1GoldenBoundaries, and the included benchmarks. BenchmarkMA431RealObjects needs MA431_ENGINE_SOURCE and MA431_GO_TOOL.
