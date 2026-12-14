# MA3281: Direct ready channel for one pending page

The existing page's ready channel is already the correct event
when a hedge waits on exactly one pending page. Use it directly
in the trial; leave the relay and ready order unchanged for
multiple pending pages. Request budgeting, retry and cache
publication are unchanged.

In the no-network, slots-already-held benchmark, the one-page
call allocated 168 B and 3 allocs versus about 440 B and 6 allocs
for both stock arms. Medians were 251 ns vs 698 and 661 ns.
The empty and multi-page allocations stayed on their original paths.
This isolates local call overhead, not remote speed or savings.

Normal and race matched held-origin, failure, disjoint budget,
owner-wins and shutdown tests. No default or format change.
[MA3290](../ma3290/PLAN.md) tests borrowing the one remaining
pending pointer from the caller without mutating its page list.
