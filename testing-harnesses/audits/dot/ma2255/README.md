# MA2255: Split sorted comparison from per-singleton allocation
Synthetic treatment of 4,096 plausible pack metadata rows per shape, not a
full store. Compare the original to short-circuit comparison, a detached
exact-size singleton arena, and both. Exact order, cohort boundaries and
group membership were preserved in all 112 receipts including the no-large
control. The arena does not retain the sortable input behind returned slices.

| Shape | Compare-only CPU | Arena-only CPU | Combined CPU | Arena-only malloc count |
|--|--:|--:|--:|--:|
| all distinct, singleton | 0.660× | 0.663× | 0.799× | 0.004× |
| mixed cohorts | 0.803× | 1.114× | 0.984× | 0.607× |
| one dense cohort | 1.073× | 0.914× | 1.040× | 0.876× |
| all small group candidates | 0.746× | 0.981× | 0.743× | 1.000× |

Paired medians, seven rounds per shape. Allocated bytes stayed essentially
flat; arena improves count but adds a pass and can lose CPU. Do not select
a policy from isolated sort timing. MA2260 checks end-to-end dry planning
with real closed cold packs, metadata traversal and durable timestamps.
