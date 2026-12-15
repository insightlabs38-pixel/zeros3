# MA3892: price reconstruction windows once per immutable locator snapshot
The reconstruction estimator looks up the same piece again for every
probe after building current/planned positions. Precompute inclusive
window limits with the existing formulas from one checked locator
snapshot. Compare separately against reusing a bounded transient
window set between serial probes. Exact current/planned counts, both
families of locations, packed data, missing controls, repeated probes
and entire reconstruction plan remain unchanged. This is planner
CPU/scratch pricing, not a new servicing or placement policy.
