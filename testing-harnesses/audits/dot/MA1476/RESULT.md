# MA1476: repeat native cache pressure at the real 64-context limit

Use 160 distinct lookup paths to two native pack images, with the unchanged 64-entry capacity. Each dictionary returned exactly its independently verified value. File-layer miss bytes include full native index validation and dictionary payload. Hard-linked fixture copies keep the test compact; no physical-device latency is inferred.

Full-only second-touch LRU reduced median read bytes vs FIFO by **24%** in scan pressure, **89%** in the cyclic 65-context stress, **8%** in the shifted stream, and **23%** with reuse beyond the ghost budget. Fitting startup was exactly 32 misses in every arm. SIEVE-shaped eviction was worse in the shifted stream (about 51% more bytes), reinforcing the need for workload controls rather than a blanket policy.

The follow-up question is whether hit-path recency work is needed for these gains. Preserve the bounded full-only admission experiment, and do not use its synthetic schedules as a production traffic claim.
