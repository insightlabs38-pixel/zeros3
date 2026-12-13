# MA2853: qualify the guarded closed-pack signature column

Use full-ID, physical tier and live-bit checks after the optional
signature prefilter. Keep the 4,096-row gate and do not construct a
cold column for an open-segment insertion. Reuse an already coherent
column, clip inherited spare capacity at snapshot forks, and safely
fall back when a different generation has no column.

Require exact physical publication of 96 sealed stages into the
4,096-file inventory in normal/race, precise sibling/resurrection
tests, active seal, producer identity and both Linux builds. Do not
infer ordinary networked PUT latency or a claim for eager setup.
