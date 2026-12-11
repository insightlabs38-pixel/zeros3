# MA1325: borrow the live history prefix and defer name allocation

Clean independent add-on to exact MA1298, or cumulative alternative
against pinned DF69/70. Plan history snapshots stay immutable.
The original sorter still handles nonascending or tied histories,
and the eligibility helper used by tests retains its owned result.
The production consumer filters age inline, reads eligible pointers
without copying them, and copies each selected key out of the
borrowed view only when needed. Reopened projection is unchanged.

MA1319 found that a live 4,096-key no-op allocated 131,453 → 381 B;
the curl-name holdout allocated 14,781 → 493 B. Dense savings
are modest. These are plan allocations, not durable-apply timings.
Focused scope/validation, selection, replay, deleted bucket, and
producer checks passed normally and under race. Both Linux builds
passed, and zero-fuzz cumulative and additive patches reconstructed
the same source. No other prune variants are prerequisites.
