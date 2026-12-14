# MA3290: Borrowing the first pending pointer drops one allocation

The lab starts with MA3281's direct single-page readiness. Borrow
the first pending pointer from the caller's page slice with
capacity clamped to one, then copy on append if more are pending.
The original slice stayed exact in single, tucked, hole and all
pending controls. Both normal and race passed the existing real
same-range, failure, disjoint, owner-wins and close tests.

In the no-network denial benchmark, single and tucked allocate
168→160 B and three→two objects. Two-hole and all-pending paths
also drop one allocation, but tucked and all-pending medians
were worse than both matching controls. Only the single-page
median improved in this run (246 ns vs 279 and 284 ns).

[MA3292](../ma3292/PLAN.md) restricts borrowing to the one-input
fast path, where it need not change multi-page selection at all.
The existing one-pending-page readiness shortcut remains safe
even when one pending page lives inside a larger vector. No
remote latency inference or default change from this trial.
