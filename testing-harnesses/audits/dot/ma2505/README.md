# MA2505: measure the two independent snapshot-sweep memory changes together

The no-retention MA2499 prototype reduced live heap but increased total churn. The separate MA2500 portable-hash stream avoided an extra full-size frame. Apply both only in the experimental candidate and measure against the same two stock arms, after confirming each flag actually fires. Preserve exact unions, candidates, physical cleanup in the disposable fixture and no-removal failure rules. A useful result would save both live heap and cumulative allocation; no additive timing prediction or upstream change.

## Result
Both candidate routes activated; all 12 dry-runs still reported 334 live and 169 removable pages (823,903 bytes), fail-closed behavior matched and the disposable apply matched the accepted set. Post-GC scanner-return heap was 19.81→6.57 MB. Whole allocated bytes were 130.19 MB versus A/A medians 131.58 and 142.13 MB, much less churn than MA2499 alone on its separate fixture but not the unconditional reduction of the standalone hash-only stage. Medians were 162 ms versus 138/156 ms. Keep the bundle for memory pressure only, not general throughput; qualify independently in MA2507.
