# MA3872: numeric scratch cuts wide reconstruction-planner sort work

Three ordinary and race groups preserve exact ranking, mixed probe
counts, repeated production pin/delta plan/window estimates, and
the existing real reconstruction relayout with surviving bytes.
The wide controls deliberately exercise both pin modes, unprobed
anchors and repeat observations. They are generated planner shapes,
not a claim of how common wide families are.

In 32,768-piece pins-apart isolated order + co-access, key sorting
only reduced 38.35→14.42 ms and 12.17→6.18 MB allocated, all five
paired timing wins. At 4,096 it reduced 3.62→1.50 ms and
1.63→0.89 MB, also five wins. For 64 pieces the width-only median
was effectively unchanged in pins-apart and worse in interleave.
Cross scratch only reduced 64-piece allocation from 155 to
22 KB but wide timing did not consistently improve. The two costs
remain separate; MA3894 stages only numeric sorting at 4,096+.
No whole-maintenance latency, layout change or new persisted memo.
