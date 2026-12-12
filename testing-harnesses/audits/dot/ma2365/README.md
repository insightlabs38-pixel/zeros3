# MA2365: determine which read path actually needs a sidecar

Instrument planning, genuinely partial serving and native dictionary lookup separately. Keep signed byte/status checks, explicit cold index reset, native LZRC and restartable DEFLATE controls. Record calls by site and occupied verified sidecar bytes. Counter-enabled runs are attribution tests, not throughput comparisons. The candidate changes only the use of the plan result for fully covered records. Never suppress dictionary or partial proofs. Pending native results.

## Result

All 6,912 signed responses were byte-exact with blocked DEFLATE and native LZRC. On cold whole waves the original planner made 112–152 partial-table lookups per 48 requests even though it always used the whole-record fetch. The candidate made zero and preserved the same GETs/payload bytes on these whole lanes. Cold whole DEFLATE no longer populated four indexes (62,104 or 65,976 charged bytes); native still kept all four (45,687 or 64,947 bytes) because genuine dictionary reads continued to use them. Rotating and repeated partial controls remained exact. Do not use instrumented CPU as throughput. MA2370 prepares the branch-order-only patch; no native dictionary bypass included.
