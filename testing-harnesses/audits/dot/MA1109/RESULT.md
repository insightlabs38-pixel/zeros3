# MA1109: conservative wrapper charging admits both verified layers under 2 MiB

With MA1107's projected typed plans and the same shared limits, use explicit parsed capacity plus cushion only for Parquet's generic wrappers. Each wide wrapper becomes **188,451 B charged** rather than ~649 KB. Both typed plans and both wrappers fit: **957,568 B typed, 1,334,470 B total**. No global eligibility change, and other kinds retain their existing policy.

Alternating two wide objects kept 30/32 typed hits and raised wrapper hits from 0/32 to 30/32. Allocation went from ~47% of uncached baseline with projected plans alone to ~29% with wrapper charging, an additional ~38% relative reduction. CPU direction favored the explicit charge in all three pairs, but one unchanged sample was noisy. The four-object mix raised wrapper hits 14→28 with matching typed hits. Exact signed data and independent Verify passed normally and under race. Experimental charge policy; not production integration.
