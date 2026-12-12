# MA2057: exact rolling scores for dictionary windows
Pinned DF80–81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
The stock scorer reevaluates up to two 32-block windows at every occupied
1 KiB block. This probe sorts occupied blocks once and advances two monotone
windows per base, keeping the same legal starts, sum, tie order and truncation.

Direct comparison matched stock on 240 seeded sparse/dense multi-base score
tables. Independently, all 54 archive-file encoder configurations produced the
same exact output and ordered layout. Whole encode median wall ratios: 0.869
(window-only), 0.933 (three dictionaries), 0.950 (full coders); wins 6/9, 9/9,
8/9 respectively. Allocation was flat to 1% higher. The results justify separate
qualification and an end-to-end test with MA2056, not a change to dictionary policy.
