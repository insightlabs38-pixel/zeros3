# MA1181: qualify one staging buffer per applied tier-move batch

Independent patch on pinned DF69/70. Existing `tier move` uses one lazy
1 MiB copy buffer for its serial CLI batch. Direct and other callers
retain their original behavior. A target already present or a no-op
repeat does not need to allocate the buffer. Pack staging, read lengths,
syncs, data verification, locator publication, and file retirement order
are unchanged.

Normal/race qualifies one- and 32-pack native moves at variable payload
sizes, exact ID retries and 12 signed range checks and deep Verify per
lane. Existing adoption, move/read and storage recovery cases passed.
Producer keys unchanged; zero-fuzz reconstruction is byte identical.
[MA1178](../MA1178/RESULT.md) owns the separate allocation measurements.
No migration latency claim or combination with MA1179 or MA1180.
