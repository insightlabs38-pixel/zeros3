# MA2107: reuse budget-checked cuts in two publication paths

Native DF81 decodes the blob layout once to check free disk reserve and
again when publishing. Test retaining that exact cut list through the
same write fault boundary instead. No change to reserve accounting,
fault gates, piece bytes, or record proof.

* Zstandard window projection: two actual stores per pair, five pairs
  at each of two frame spans. Cut-list calls 2→1. Exact published
  basis and piece digests, reopened deep verification, all 60 signed
  ranges exact. Allocations were approximately unchanged (less than
  0.005% median savings on either span). Mixed wall time.
* Detached numeric model: exercise the existing detached authority
  publication through reclaim/reopen, hit the actual new-anchor path,
  and verify output with both arms. Cut-list calls 4→2.

The Zstandard result only has one target piece per probe, so it does
not rule out a benefit on wide detached members. The duplicated work is
real, but no end-to-end gain here merits a default or bundled patch.
The generic optimizer rescanning candidate cuts is not changed:
its encoder can recode the program after checking the earlier digest.
