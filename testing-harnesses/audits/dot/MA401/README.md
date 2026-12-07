# MA401: compact optimizer publication's unfinished worklist

**Complete, reproducible but not selected.** Pass the known MA396 prep position and retain original indices for nodes deferred to another pass. Compaction preserves publication order, bridge/failure paths and the original changed list used for retirement. In an isolated 32,768-node fixture with a 256-node reverse tail, visits drop from 8,388,608 to 65,408 with the same order/rounds. That reverse tail is a stress model, not demonstrated native frequency.

In a side-by-side native comparator, the original scheduler and candidate planned and published exactly the same records and reports; readback verified. Actual work was only 20 visits on one apply round, followed by two no-change passes. Both same-setting bridge lanes had **zero bridges**, so that comparison does not claim bridge coverage. Native parallel-apply, cancellation, plan-cache equivalence and producer identity also passed. A dense one-wave apply gains no scheduling savings and pays for a transient index array; retain as a candidate until a real multiwave/deferred workload qualifies it.

Reproduce on the selected MA395 target: apply candidate.patch and copy the worklist test to the root. For the direct comparator also add trace.patch and two additional test files. The trace patch is not an engine patch and is not in the selected chain.
