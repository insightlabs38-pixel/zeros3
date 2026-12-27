# Accepted independent native patch 443: scoped SQLite verified direct range page borrow

Original exact independently qualified candidate unchanged: Git blob 45479c2cc4b1524b3a8da68d4e6b57a56776ad10, SHA256 e0c67c886de921b39d51561ffa6f933417599aad3b8deb33aea1098879b7eb9f. All normal/race/producer/replay0. Extended 2060 same exact source, both genuine SQLite3.55 producer databases, native complete and generic/fault controls, 12 alternating pairs of 512 exact original ranges in each of four lanes (49,152 timed range calls total). Extended normal exit0. Initial adverse 4KiB CPU panel retained.

| Page/shape | Median CPU ms stock→borrow | Median alloc B stock→borrow | Paired CPU median ratio | Wins/12 | Aggregate CPU ratio including all samples |
|---|---:|---:|---:|---:|---:|
|4096 cold|13.967→13.742|19,999,712→16,272,128|0.960|7|1.043|
|4096 warm|8.755→8.527|16,219,736→12,521,048|0.941|8|0.937|
|16384 cold|25.467→19.000|28,639,376→18,523,008|0.709|11|3.492|
|16384 warm|16.830→14.222|22,942,528→14,537,536|0.833|8|1.376|

Repeatable allocation savings 18.6–36.6%; 34/48 paired CPU wins, paired median direction improved in every lane. The initial strongly adverse 4KiB median did not recur. 16KiB cold and warm aggregate ratios are dominated by the same candidate pair 2 (1,021.634 ms cold against 23.393, 144.921 ms warm against 13.039). These measurements are not removed. Their cause is unproved; the other 11 paired aggregate CPU ratios for 16KiB were 0.676 cold / 0.751 warm, a sensitivity observation only. Do not claim an across-the-board speed or tail improvement. Accept this narrow memory benefit with exact correctness and no consistent per-lane median CPU regression, and retain future isolated GC/process-tail instrumentation as an open follow-up if production profiling shows spikes. Direct verified private store component lifetime only; generic/virtual/memory/repair sources remain on owned read, full decode unchanged. No wire or cumulative change.
