# MA2958 · Test when bounded legacy regroup pays under Go heap pressure

MA2957 did not make the second read pass free. Test the actual
operating point where bounded memory might be worth it: 16,384
valid many-piece legacy records on a native ext4 store. Compare the
retained-vector and direct-stream prototypes in five interleaved
pairs under a 64 MiB Go soft memory limit and a 3 GiB reference.
Apply the budget only during regroup. Separate forced-GC retained
samples from timed runs. Keep exact group files, full native reports
and signed content in every arm.

A Go memory limit is not a process RSS or filesystem capacity
guarantee. The input is deliberately wide, not a claim about
ordinary stores. Only consider a scoped option if constrained
timing and memory improve without hidden file/sync changes.
