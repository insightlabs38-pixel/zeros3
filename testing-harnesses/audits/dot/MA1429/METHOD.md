# MA1429: fairness of the history watermark under repeated actual prunes

MA1428 matched a forced-fresh reference after one history prune. Here the same test-only engine repeatedly commits a prune to an unrelated key, while the fixed candidate mark still describes 48 real partly-live raw packs. The prior estimates are conservatively stale by watermark, even though this fixture's candidate membership has not changed. Compare original fixed enumeration with resuming from the first pack that exhausted the existing payload budget. Preserve the ordinary output ordering and tie order of candidates.

For four churn calls count distinct packs reached and payload sampled. Stop pruning for two more calls and check that each mode can finish sampling and returns to zero probe work. This is a helper fairness/control test, not a standalone deployment patch. Report repeated re-sampling cost and the limits of a global watermark after unrelated changes.
