# MA2226: Real persisted locator memo, with a no-reuse control

Compare stock and a 512-slot per-pass positive locator memo after ordinary cold pack creation and persisted locator spill. Shared case: 128 keys across three generations and a retained snapshot, three locator runs. Unique case: one generation of distinct random bodies, no snapshot, six runs. All 28 dry reports, bundle membership and cohort digests matched.

For shared, actual probes 2,309→1,033, 1,276 memo hits per trial, allocation 0.938× (7/7) and wall 0.913× (4/7). For unique, 830 probes either way and zero hits; allocation 1.009× and wall 1.020× (3/7 better). Keep as an experimental high-reuse optimization. The mechanism clearly works, but generic enablement has an avoidable unique-input cost and the second wall holdout is mixed.
