# MA2820: no-copy batches preserve the plan but can retain spare capacity

Capacity-clipped views preserved exact batch boundaries, deferred-row
decisions and order across all small-case geometry and dense tests.
Eight focused tests passed, covering ordinary compaction, locality/tier
behavior and repack. In the archive-derived applied fixture, 12 compactions
wrote eight byte-identical packs, and 96 signed responses matched after
reopen. Deep verification passed and journal bytes stayed unchanged in
every run.

The 65,536-row kernel allocated ~0.5% of the copied planner and used
2.5–4.2% of its CPU. In 126-row applied compaction, allocations were
effectively unchanged (0.999×). CPU was 0.917× and wall 0.950× in six pairs,
without a placebo or a wide applied fixture; do not attribute that
difference to dropping a tiny allocation.

**Hold the unguarded view.** Once the original list would otherwise die,
the backed views retained 7% more row slots with ordinary spare capacity
in the stand-alone planner, and 91% more in the high-spare holdout. These
are row-slot estimates, not RSS. Test exact clipping/copy only when the
backing array would retain substantial unused capacity, on wider native
carry workloads, before selecting a default. Do not combine with MA2821
merely because both move less data in a kernel.
[Summary](raw/summary.json) · [native applied log](raw/applied.log.gz).
