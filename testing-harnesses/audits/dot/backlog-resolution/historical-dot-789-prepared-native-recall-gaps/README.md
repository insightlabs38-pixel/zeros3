# DF167 independent native cached recall gap concurrency
Exact DF167, successor to 784 reference. Use one additional worker only when recall's existing coalesced cache misses comprise multiple disjoint runs. Existing shared native request/background semaphores, exact range validation/retry, first error cancellation, worker join; single/no-gap fast path unchanged, complete pack ID proof and retry/rename semantics unchanged. Native path measured vs exact original sequential scan gaps on two genuine raw pack fixtures, signed owned loopback with controlled 2/20ms delays, same page seed geometries, five rotated pairs and identical GETs/bytes assertions. Actual native managed recall lifecycle with cache corruption/fallback and exact data/deep qualification; no remote provider or bandwidth claim.


Exact original historical artifact sha256: dc29036f7fc84494e84e84f883c55e81e93b4c5db9cc64252810dae6755f9cb3. Independent study or checkpoint; not a cumulative patch.
