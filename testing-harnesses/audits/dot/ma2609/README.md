# MA2609: bound the Verify keep-heap to retained digests

The DF88/87 scheduler kept obsolete priority entries on each
reference and removed them only when physically evicting bytes.
An oversized sharing group with one live digest could therefore
have a heap that tracks most historical references instead.
Use an indexed heap with one priority per kept digest. The change
must preserve every planned member, read, use and peak byte value.
Compare exact extracted DF88 code on 262,144-reference identical,
skewed, and no-repeat groups at three reuse budgets. Treat results
as planner-only; native health and timing are a separate gate.

All 59,046 finite plans and 108 stress arms matched baseline
reads, member order, use counts and retention bytes. For
262,144 heavily repeated refs at 64 MiB, identical histories
allocated 16.93 -> 4.30 MB and took 42.5/42.7 -> 14.2 ms; skew
allocated 17.01 -> 4.44 MB with a smaller wall advantage.
At 256 KiB skew the selected read schedule is unchanged,
allocation fell 18.80 -> 14.65 MB, and wall improved ~14–18%.
Zero-budget and no-repeat allocations matched; their CPU changes
were small relative to controls. A larger native test remains
necessary before a full-Verify memory or throughput claim.
