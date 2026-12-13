# MA2548: no invalid-chunk storage on healthy Verify, packed mask otherwise

Keep the exact digest-index membership test and existing treatment of
missing/corrupt chunks. Allocate nothing when the invalid list is empty;
otherwise use one bit per digest rather than one byte per digest.
Verify boundaries, reuse the exact existing clean 120,000-object
fixture, and compare stock corruption reports through the existing
native DF87 equivalence and race tests. This is independent of the
whole-object report ledger and does not change proof scheduling.

Result: two complete deep Verify runs of the existing 120,000-object
fixture produced exactly the same report; the packed mask boundary
test and both official deliberate-damage equivalence tests passed.
Those two damage groups also passed under the race detector. MA2545
is the separate mask allocation and membership measurement. The
mask preserves the official uint32 digest index type.
