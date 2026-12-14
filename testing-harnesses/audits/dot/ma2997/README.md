# MA2997 · Weighting adds too little after direct counting

Compared native MA2996 direct counting with scoring manifest
hit lists of at least eight positions once, weighted by root
count. Exact signed 108, explicit repeated identities and the
independent damage/multipart/concurrent oracles passed.

For dense 47-digest queries, weighted CPU was 0.902× direct on
clustered (4/6), versus A/A 0.997×; on fragmented CPU was 1.013×
(3/6), versus A/A 1.025×. Wall ratios were 0.910 and 1.003.
Allocation rose ~1.1–1.2%. Wide rare results tracked the placebo;
narrow results varied. The model reduced hit-score iterations,
but native manifest reads, identity bookkeeping and weights
limit transfer. Hold weighting. Keep the direct-count version.
