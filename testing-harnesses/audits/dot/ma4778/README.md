# MA4778 complete: one immutable payload digest per retry sequence

Clean standalone DF123/124 patch. Cache only the body digest after
valid request construction. Rebuild the request, canonical fields,
time and signature on every attempt. Body close ownership, waits,
context, attempt counts, discovery and commit reconciliation stay
unchanged. [MA4770](../ma4770/README.md) isolates the saved hash
when an actual replay occurs; no no-fault or WAN speed claim.

The clean 0/8 MiB signed matrix matched accepted requests and exact
responses on both buffered and streamed paths. Nine groups each
normally and under race cover peer replay, cancellation, directory
fallback, commit outcomes and the early restore response witness.
Two retire-all groups, Linux amd64 and arm64, one producer stamp
and exact forward/inverse checks passed.

Capacity recovery reused the verified ordinary/stamp phase, then
the race and amd64 receipts after the arm64 output copy failed.
Only the missing output was written to a checked alternate local
filesystem. Do not stack producer stamps or infer a production
integration from this standalone candidate.
