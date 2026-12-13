# MA2505: measure the two independent snapshot-sweep memory changes together

The no-retention MA2499 prototype reduced live heap but increased total churn. The separate MA2500 portable-hash stream avoided an extra full-size frame. Apply both only in the experimental candidate and measure against the same two stock arms, after confirming each flag actually fires. Preserve exact unions, candidates, physical cleanup in the disposable fixture and no-removal failure rules. A useful result would save both live heap and cumulative allocation; no additive timing prediction or upstream change.
