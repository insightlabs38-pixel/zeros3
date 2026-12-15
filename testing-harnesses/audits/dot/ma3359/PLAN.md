# MA3359: shared-aware archive prefetch candidate

Retain MA3348's invariant request endpoint and structural
single-candidate checks. Defer reading only when no shared
cache participates, where later candidates cannot become
cached while a payload read is in progress. Shared-cache
paths check each candidate in the incumbent acquisition
order. No coalescing, layout change, callback or new policy.

Launch only after the real MA3357 controlled check. This is
a standalone DF103 candidate; exact normal/race, inverse,
both builds, served, primed and shared proof tests remain
required. No claim that local or scan work improvements
transfer to a shared end-to-end workload.
