# MA1272: hold four signed pack bodies live and observe the client heap

Four exact 15 MiB bodies reach the ordinary transport simultaneously
and wait before being sent. Take a client-only heap snapshot after GC,
then release the barrier to the separate-process authenticated origin.
All twenty-four PUTs and full SHA readbacks across three crossed
pairs matched.

Buffered client heap grew by approximately 60 MiB in each measured
interval; the bounded-body arm's total live-heap delta was sub-MiB.
Its observed delta is smaller than the known 4 × 64 KiB of active
scratch because the initial one-GC baseline also contained unrelated
reusable heap that can disappear at the barrier GC. Do not treat that
raw delta as the body allocation or infer additional savings from it.
The exact-width work demonstrates a large order-of-magnitude
difference at the held-body interval, not process RSS or a production
throughput guarantee. MA1278 tightens the starting and held GC controls
and counts known scratch independently.
