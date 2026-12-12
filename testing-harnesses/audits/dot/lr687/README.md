# LR687: Why reordering compaction output does not move the 1 MiB result

Under LR686's same 27 trace/target cells, estimate whether an entire batch of existing winners fits in the remaining space of the current single output group. If it fits, sorting the batch cannot move any member across a group boundary in this model. No filesystem or engine write is performed.

| Target | Nonempty relocation batches | Would cross a segment | Largest batch |
| --- | ---: | ---: | ---: |
| 64 KiB | 216 | 212 | 269,506 B |
| 256 KiB | 216 | 38 | 279,614 B |
| 1 MiB | 216 | 0 | 279,614 B |

This explains why every LR686 ordering has the same ordinary-target space and copied bytes on these traces. It also provides a cheap eligibility rule for any later *offline* study: look for batches that cross a boundary, not merely groups with high invalidation variance. Larger real batches and retained tomb dependencies remain outside this model.
