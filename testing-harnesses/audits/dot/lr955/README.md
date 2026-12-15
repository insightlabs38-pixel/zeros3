# LR955: the free-space filter can reverse a subset win

The engine selects a rewrite list, then independently applies
`maintFitSpace` in that list's order. MA3908's prefilter guarantee
(estimated bytes to stage do not increase) does not imply its
postfilter reclaim is at least stock under a smaller real cap.

Match modeled no-pressure source/stage/gain accounting to all
16 arms in MA3918's real 1× receipt. Then sweep 25 rewrite budgets
and 24 modeled stage caps on each geometry (1,200 cells). Applying
the unchanged space filter after exact selection yielded 88
wins and **32 losses**. At fixture 1, 152 KiB source cap and 24 KiB
stage cap, stock's filtered gain was 57,820 B while the exact
selection's filtered gain was 24,780 B. A reference that starts
with the already filtered stock plan and caps at its actual
staging retained 84 wins and zero losses in this model.

These are selector arithmetic results, not an ext4 reproduction.
They identify a promotion gate, not a stock bug. Native MA3950
tests the real space gate with controlled headroom, actual pack
writes and deep reopen. Do not change default scheduling from
the unconstrained-subset result.
