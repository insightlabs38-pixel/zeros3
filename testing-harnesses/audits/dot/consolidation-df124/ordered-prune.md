# Broad retained-version planning without building protected rows

A bucket or prefix plan with a KeepLast criterion can walk the pinned namespace in key order rather than build and sort an intermediate map. If a persisted row set is fully protected, the scanner validates every row and obtains the count without allocating individual versions. An uncertain row falls back to the existing full decoder, preserving error behavior. Exact-key and age-only plans retain the existing snapshot path; this scope explicitly avoids extrapolating the point and dense age-only experiments.

On a reopened 1,024-key fixture, broad fully protected plans fell from 2.286 MB to 464 B of allocation, with median elapsed ratio 0.206× in six counterbalanced brackets. Mixed keep plans fell from 2.326 MB to 0.703 MB, with complete wins in five of six brackets. Dense keep and prefix cases also used less memory. The old exact-key path's allocation was unchanged in the latest control. These are warmed planner results, not end-to-end prune latency.

Historical reference: the earlier DF103 MA3362 variant was measured and qualified on a different engine. This patch re-evaluates its ordered/count idea on the current owner and keeps exact-key and age-only routes out of the change. An exact-key shortcut avoided most allocations on fully protected wide histories but did not carry a reliable general point-control result and remains experimental.

15 focused tests passed in each ordinary and race run, no skips. Validated count parity, generation-pinned reads, persisted plan digests, crash/reopen and shared-root checks passed. Both Linux builds, source-map anchors, and independent byte-exact 22-part replay passed. Combined receipts still refer to the preceding qualified engine, not this carry.

For reproduction, use the reopened fixture and benchmark source under ordered-prune-reproduction. Build the same root test executable on the prior and candidate engines, reuse a single closed fixture, and compare exact plan hashes before measuring.
