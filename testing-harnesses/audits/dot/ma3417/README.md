# MA3417: remove the temporary hex string from identity comparisons

Pinned DF104/105 engine: `379e2843c58b26c3a97af3799f458a923bb302ab`.
Across six native microbenchmark repetitions the two comparisons used
128 B and two allocations per iteration with the original code, versus
zero after stack encoding. Median 84.57 → 45.08 ns; stock had a 328 ns
outlier. This is isolated comparison work, not whole GC or verification.
Native ordinary and race runs cover 1,536 comparisons and real graph,
authority, full-scan and snapshot compatibility. Exact lowercase
matching is unchanged; no checks were dropped. MA3421 gates the clean patch.
