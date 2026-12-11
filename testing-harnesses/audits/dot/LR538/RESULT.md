# LR538: apply a rewrite-budget alternative on real stock-cutoff stores

Current DF77/78, default 64 KiB inline cutoff, compact manifests.
Two retained histories with eight groups each. After expiry, compare
density-greedy with the better of that plan, a best single pack, or one
exchange. Both plans are constrained by whole source bytes and a 640 KiB
staging limit. Run the real offline repacker on matched scratch copies,
then measure regular-file filesystem allocation after close.

At 24% and 47% source budgets both histories chose effectively the same
plans. At 60%, lane 0 was unchanged; lane 1 reclaimed 1,277,952 B vs
1,167,360 B allocated (+9.5%) with 308,732 vs 270,572 B of replacement
pack writes (+14.1%). All 96 signed survivor reads matched after reopen.
No change to selection defaults. The improvement occurred in one of
six pairs and consumed more write budget; it is a tradeoff, not a win
under both objectives.

This follows [LR535](../LR535/RESULT.md), which was a planner estimate
under a test-only larger inline cutoff. This run used real staging and
measured actual allocated blocks on the copies, not device-level bytes
written or a simulation of the online free-space arbiter.
