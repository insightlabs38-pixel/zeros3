# MA3246: Standalone single-decode multipart reachability patch

Apply the [forward patch](sealed-df9596-multipart-no-observer-reach.patch)
on DF95/96 close `e2a62797`, source blob
`f116e8feb7e5f94ae39034b7d017d6f2b774aee7`. Result blob
`787bfe67607979bd68167dffcad07272a5ef9de4`; [exact inverse](reverse-df9596-multipart-no-observer-reach.patch).
This is independent of grouping expiry and the snapshot/LIST portfolio.
Do not concatenate overlapping producer stamps.

When no locality/placement observer is attached, check a multipart
piece digest once, write it to the same live and direct dependency
tables, and format the diagnostic subject only if needed. Retain
normal ordered part traversal and leave the observer path unchanged,
including filtered-reference ownership. No on-disk format change.

Five focused groups passed normally and under race: exact healthy
and invalid digest cases with observation, actual loose expiry and
shared-byte reopen, both existing expiry modes, missing authority
base refusal, and producer identity. Both Linux builds and exact
forward/inverse passed. The allocation result belongs to the earlier
[controlled MA3240 trial](../ma3240/README.md), not a native throughput
claim for every maintenance scan. No production branch was changed.
