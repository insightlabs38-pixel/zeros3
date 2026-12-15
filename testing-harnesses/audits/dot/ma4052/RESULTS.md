# MA4052: remove CLR token-membership allocation calls

Exhaustive set/table and boundary-row parity passed ordinary
and race. The real Roslyn sample encoded the same 2,472
canonical components in both arms. Rebuild bytes and shared
work accounting were exact.

Five paired ordinary runs: median allocated bytes were
266,131,576 → 260,461,696 (-5.67 MB, 2.13%), and median
allocation calls were 1,059,925 → 799,843 (-24.54%).
The new arm won three timing pairs but had the slower median
(1.37 s vs 1.08 s), with substantial run-to-run variation.
Do not enable it on a throughput claim. MA4066 qualifies the
isolated low-churn patch and its inverse; larger index-copy
and construction changes are still in MA4048.
