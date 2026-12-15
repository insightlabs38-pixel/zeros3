# Clean bounded history selection in PlanHistoryPrune
No whole-copy for the normal ordered read-only history
cohort, and only exact selected-pointer allocation for a
non-contiguous time filter. When every history row is
protected, return nil before sorting. Sequence disorder still
uses the original sorter; wall-clock corrections do not
move or miss an eligible version. Preserve exact caller
scope, durable prune grouping, replay, and shared-root
safety. No other code may mutate a borrowed prefix.
