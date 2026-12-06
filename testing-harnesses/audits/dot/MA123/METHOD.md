# MA123 active: per-request pack window retention and concurrent misses

Preferred MA122 7656862225691384ff6d3b3e65d508b93fb6bc5bb93dee636ecd5b5b99e0b910 on closed DF43 1d9128d56b31f1c3a7feb1a2d0c6530579cbaf34. DF44's new remote heartbeat is active, so do not change or incorporate it. Only audit/dot publication. Separate from MA5's blocked-span parser and native decode scratch.

Audit sparse-authority's optional per-request 128 KiB pack window cache. Eight windows need not mean 1 MiB: records can span beyond an aligned window, and FIFO truncation can keep backing-array references and duplicate windows. Test explicit retained-capacity accounting, in-place compaction and clearing, and exact covered-flight reuse on concurrent misses. Examine path/geometry, short read and EOF behavior, and count only actual successful window reads. A covered follower must not inherit a leader's error or assume a larger request beyond EOF succeeded. Authentication remains in the existing pack record and span readers.

Compare baseline, residency alone, exact geometry versus compatible covered flights, combined policy and bounded large-window behavior. Use ordinary files, physically packed signed range proofs and bounded workers. Separate warm hit overhead, cold concurrent bytes, residency and output equality. No cache widening, new feature flag, or on-disk format.
