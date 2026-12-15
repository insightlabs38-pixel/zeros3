# MA3866: reconcile native archive pack record intervals

The same 1,026 trace records were emitted in ordinary and race on
compacted native CAR1, CAR2 and TAR, with authentic verified bytes
and exact packed offset/length accounting. Cold and already decoded
warm runs covered small slices, dense sequential reads, and scattered
128-byte reads. Warm controls touched no pack bytes. The observed
intervals correspond to verified physical record ranges; their
count alone is not the number of pack reads or remote GETs.

The [LR946 report](../lr946/README.md) projects only theoretically
legal grouping within each captured call and pack. It rejects
a general sparse-coalescing change on these witnesses. Existing
physical read counts on the dense groups are still a separate
control, staged in MA3886. The production pack reader was not changed.
