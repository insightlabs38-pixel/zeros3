# MA3130 · Match finalizer pack-tail thresholds in the joint forecast

On exact DF95/96-close, compare the forecast with the actual
`planPackBatches` record membership and block charging while holding
tier, input order and stored record prices fixed. Test both loose
compaction and already-packed replacement, around the exact minimum,
across pack crossings and block alignment. Treat locality, tiers,
record compression and old live copies as separate sources of bias.

Qualify a local estimate correction only if the native ordered oracle
matches and the default non-joint policy is unchanged. Any claim about
a better selected plan needs a real applied holdout with identical
root reachability. Do not conflate accurate pricing with smaller data.
