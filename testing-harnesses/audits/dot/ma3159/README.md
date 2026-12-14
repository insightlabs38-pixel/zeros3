# MA3159 — exact net component membership in joint forecasts

Current DF95/96 owner, with the actual packed layout partition built.
Metadata is charged separately from the cached component price, while
the bitmap records whether each component has changed membership since
the previous complete forecast. Temporary zero crossings can cancel
without a fingerprint or probabilistic equality. Repricing clears the
private delta bitmap; packing arithmetic is unchanged.

All 192 mutation controls are exact: stock 192 full scans, metadata
split with zero-crossing invalidation 128, net membership 64. The
partitioned live graph is much less favorable. At both migration
weights, stock and metadata-only make 838 scans; exact net membership
makes 807 (−3.7%) with 12 bitmap words per shown evaluation
(96 bytes). The complete reports, selected options, and reopened
objects match in both ordinary and race runs.

That answers the missing-cause question for this graph: transient
component changes, not just metadata accounting, created the repeat
forecasts. It does not justify default changes or a claim of lower
end-to-end CPU. Keep the experiment for release workloads with measured
heavier net-zero churn.
