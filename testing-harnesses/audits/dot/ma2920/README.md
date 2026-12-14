# MA2920 · Bounded reclaim deferral helps sparse churn, not busy spread

Twelve native ext4 cells varied update rate and locality, with a
real mid-workload reopen, six idle calls and true retirement.
The two-call deferral preserved final allocated blocks, tomb
count and all 288,000 deciding outcomes, plus 576 exact signed
ranges. The static floor sometimes retained 4–8 KiB more.

The two-call policy cut active copying 51% on stable-sparse
and 58% on rotating-sparse. Including idle calls, savings
were ~51% and ~29%. Busy spread was unchanged, and rotating
busy's 12% reduction during writes was entirely paid back
during later idle cleanup. This validates workload dependence
and does not support a broad default. Preserve the experiment
for workloads with measured long sparse intervals. Keep the
already qualified zero-dead-record guard independent.
Reproduce with `bash ma2920/run.sh`.
