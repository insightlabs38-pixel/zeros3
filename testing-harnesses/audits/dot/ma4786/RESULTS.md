# MA4786: standalone DeleteObjects queue/slab/XML patch

Read-only owner f6020da0439d4ae0cfb017bd66b943afba88cefd;
engine 9ad1f5781e42094dc7573beacee8df0a469fac7a. Qualified
producer engine 47dcccab2aa92f0901c26a378113578b6203fce5.
Apply the forward or reverse exactly; do not stack producer stamps.

Ten ordinary and ten race test groups passed, including 12 concurrent
real signed DeleteObjects batches, exact reopen, existing DeleteObjects
table/bounds/history/GC, queue cut, grouped journal failure, panic with
followers, and grouped publication sync. All three focused retire-all
groups passed; Linux amd64 and arm64 builds and the exact inverse passed.
The interrupted first arm64 artifact copy returned ENOSPC. Only that
phase was resumed; the prior successful receipts were verified and reused.

MA4776 measured allocation and timing on absent keys. The current
qualification covers real deletions but makes no live journal latency
claim. A separate fresh-store live benchmark is MA4788.
