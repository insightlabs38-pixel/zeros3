# MA1760: prove the lifetime of a captured grouped metadata snapshot

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Test-only Linux descriptor-lifetime check. Capture the current grouped winners and independent read handles under the group-index read lock; release the lock. Then perform ordinary appends, namespace expiry, authority retirement and group compaction before reading the captured frame locations. On this filesystem, the captured handles remain valid even if their group paths are unlinked.

All ten captured groups were actually unlinked. The pinned handles still yielded the old snapshot's 384 checked records and 38,072 record bytes in ten bounded file reads, with matching forms/depth. A fresh native status returned 148 current records and all current bodies matched after reopen.

This is a controlled capture → mutate → read interleaving, not general live-CLI qualification, fairness benchmarking, or a proposal to retain file handles across requests. The lifetime of older unlinked bytes now needs an explicit resource bound in any candidate. Mixed legacy records were deliberately excluded. Existing frame and decoded identity checks remained in force.

No engine patch. Add the test to the pinned root Go package and run `go test -short -v -count=1 -run '^TestMA1760PinnedGroupedSnapshotAcrossCompaction$'` on Linux.
