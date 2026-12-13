# MA2569: distinguish reservation accounting from allocated window bytes

Read-only DF88 companion model, not a competing repair. The engine's
add-then-refund reservation can transiently publish more than capacity.
It can also temporarily reject eligible work after an actual lease is
released while another request still owes its refund. No extra
allocation is implied by these counter states. The original failed
timing test is consistent with that mechanism, not proof that it
hit exactly this schedule.

Enumerate the admission, compare-and-swap retries, release and
refund interleavings under three shapes, including unequal caller
limits. The guarded model visited 721 states / 1,721 transitions
without exceeding the maximum applicable limit or counting any
unowned reservation. Each accepted actor independently satisfies
its own limit at its compare-and-swap, not every unrelated caller's
smaller limit. All terminal paths conserve accounting. The guarded
numeric bound rejects an addition that would overflow int64.
No claim about throughput, actual byte allocation, HTTP, file
handles, cancel/drain behavior, or the warm-restart failure.
