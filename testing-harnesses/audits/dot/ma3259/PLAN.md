# MA3259: Verify the exact DF97/98 integration owner before ports

Read-only research/next moved from DF95/96 close to
`0fdbf475832f35958a30492e6ac991f73e5df0e1`. There are three changed
root files across the 28-commit compare. The connector delta is
preserved; reconstruct onto the previous exact engine with no fuzz
and require each resulting Git blob to match the new tree.

Keep prior DF95/96 patch artifacts immutable. Run the new owner's
12 DF97/98 tests, adjacent DF96 probe and producer controls, race,
and both Linux builds. Investigate whether independently qualified
candidate changes transfer before restamping anything. In particular,
audit whether concurrent readers of the same buried remote page
issue duplicate hedges; DF98's present correctness, deadline and
global bounds are distinct from per-page coalescing.
