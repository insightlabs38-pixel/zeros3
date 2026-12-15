# MA3500: conservative 2,048-bucket crossover
Durably populate 256, 1,024 and 2,048 real buckets. Apply equal
signed LIST, HEAD and durable PUT cohorts and verify full LIST XML
plus all writes in normal/race. Eight normal position-balanced
rounds compare both stock copies against detached original-sort
and detached typed-sort. Race establishes exactness, not latency.

At 2,048 entries, original-sort unlock cut median held lock time
from 13.93/13.23 ms for the two stock arms to 1.59 ms. Median HEAD
p95 changed 4.48/4.00 to 3.33 ms and PUT 5.08/5.24 to 2.88 ms,
each lower than both stock controls in 7/8 rounds. Whole cohort
22.72 vs 25.24/25.06 ms (6/8), LIST p95 still mixed. No typed
sort promotion: it was not clearly faster than the same-sort move.

At 1,024 the original-sort HEAD/PUT beat both stock copies 4/8,
and at 256 results were mixed (HEAD 2/8, PUT 6/8). Guard at 2,048
with smaller rosters unchanged; MA3506 qualifies exact threshold
crossings, same-key bucket churn and restart before sharing a patch.
