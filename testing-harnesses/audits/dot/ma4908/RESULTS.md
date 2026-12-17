# MA4908: independent signed sizing holdout

All three cases passed normal and race. The original encoding path stayed in place at 933 and 7,309 bytes; the 162,197-byte mixed window exercised the 1,024-reference guard. Both rotating controls and the candidate built byte-identical envelopes, followed by actual signed commit acceptance and signed range reads from both peers. Mixed median allocation fell 6.760→6.010 MB ordinary and 6.891→6.755 MB under race (4/5 paired wins in both lanes). Mixed CPU and wall were not stable. Both tiny cases activated the original marshaler and had no systematic sizing-path savings.

Keep the benefit scoped to allocation; the 4.3 MB original probe's ~26 MB reduction is not typical of this mixed fixture. Advance a standalone pristine exact patch to normal/race/original tests, but do not combine producer stamps or modify owner branches.
