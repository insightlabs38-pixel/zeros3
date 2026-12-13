# MA2677: write branch replies into a sized result

On the MA2674 occupancy-aware tree, initialize the response at its
known length and leave an absent bank's zero bytes untouched. Compare
to the exact full append-based dispatcher for occupied, spread and
mixed parent IDs, both widths, across authentic CMake keys.

All bytes matched. At 96 paths the spread workload fell from 5.67
to 2.16 microseconds for short replies and 10.93 to 6.82 for full
digests. At 2,048 paths, short spread and mixed replies ran 49% and
32% faster. The 4,096-path dense control had two regressions of about
7–8%, so do not choose this unconditional variant. MA2680 preserves
the append code for dense levels and retests sparse-only selection.

Three focused and three race groups passed, including the existing
signed replication lane. The external old-binary case was skipped.
These are isolated branch encodes, not socket or replication latency.

Base is the MA2674 experimental engine. Apply this patch only to
that candidate. The launcher, exact comparisons, and benchmark logs
are included. No reply or proof format changed.
