# MA2113: size journal-binding scratch to unverified bytes

Standalone against pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Return the same hash list immediately when all its blocks were already
verified. Size dispatch to the remaining block count and each reader
buffer to at most the bytes it may need, including a short suffix
continued from the journal seal's previously verified SHA state.

No journal, checkpoint, cursor digest, or integrity behavior changes.
Unverified bytes still go through the same SHA computation. No new
cache or storage format and no coupling to the reader portfolio.

MA2109 measured 1,049,248→200 B for an entirely verified prefix and
1,049,459→1,424 B for a 532-byte unverified tail, with identical bytes
read and exact independent SHA values on all lanes. These are scoped
allocation results, not a whole-service speed claim.

Qualified engine: `8ff827969612a837042b6c1de7917fe6bbf6abb4`.

The clean patch passed the 4 KiB/16 MiB sealed J1 cursor cases,
normal/concurrent journal sealing, exact signed release lifecycle,
and producer signature checks. Six focus and four race groups,
both Linux builds and clean pinned application. Producer closure
digests unchanged.

[MA2112](../ma2112/) confirmed the allocation reduction on an actual
reopened J1 cursor at the default block size. [MA2116](../ma2116/)
did not reproduce MA2114's intermediate-lane slowdown in a longer
holdout and confirmed the short-tail benefit.
