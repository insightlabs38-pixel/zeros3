# MA3446: CMake backfill narrows the score-map claim
SHA-pinned 4.3.5/4.3.6 source bodies are the resident catalog and
4.2.3 supplies 61 distinct held-out older bodies. Both base-member
orders produced exact same candidate lists between modes; the
existing bounded rank guard covered 9 of 61, not curl's 88 of 93.

Max-posting reserve reduced per-query allocation 831→739 B
in all 14 pairs. Timing was 7/14 favorable: median 1.87→1.72 µs
in one order and 1.68→1.71 µs in the other. The 8-score control
allocated the same 360 B; 32/64-score controls lowered allocation
and elapsed in every pair (2.42→1.12 and 5.25→2.10 µs).
Independent ordinary/race confirmed all exact results.
This transfers the memory benefit, not curl's broad timing gain.
MA3449 qualifies the combined exact shortlist and score reserve.
