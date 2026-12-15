# MA3484: bucket-list sort unnecessarily holds the namespace lock
Both native normal and race matched complete signed LIST XML before
and after real durable create/delete/reopen. The synthetic load
separately prices 12 capture/sort operations against local HEAD
callers, with no mutation to the synthetic roster.

At 4,096 buckets, median cumulative held-lock time was 10.54 ms
stock, 1.42 ms with the original sort detached and 1.34 ms with a
typed detached sort. At 16,384 buckets: 52.80, 11.30 and 10.63 ms
respectively; the typed arm reduced hold time in 6/6 pairs at both
scales. Detached listings themselves took longer at 16,384 entries
while allowing many more HEAD calls to execute in the same window.

The HEAD latency samples are not like-for-like because their counts
differ by orders of magnitude in some arms. Do not claim a
production tail-latency improvement from this control. MA3494
tests equal-count signed LIST, HEAD and verified durable PUTs.
No cache, generation counter or persistence change is selected.
