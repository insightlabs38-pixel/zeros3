# MA2211: Hold out the native LZRC range decoder

Same selected-row table prototype as MA2205, but actual cold LZRC offload created by normal rebalance. Use the embedded history read path; every returned byte of 252 timed history responses was checked, all warm origin pages (zero remote bytes in timed runs). The whole-read control does not invoke the narrow table path.

Across six reads per batch, expected rows 14 and six confirmed native span entries for each partial lane. Materialized rows 14→6 for 4 KiB and 14→11 for wide. Paired allocation ratios 0.999× for both, wall 1.016× and 0.961×, with mixed wins. Narrow metadata remains an experimental optimization for DEFLATE layouts with many small blocks, not a shared decoder change.
