# MA2803: foreground gate fast path does not pass the contention control

A source extraction replaces the waiter count with an atomic hint so
the last active request need not touch the condition mutex when there
is no waiter. The wait path still registers before rechecking the
active count under the mutex. If an exit wins before registration,
the waiter observes idle and need not be signaled.

Both extracted gates passed race checks with 3,000 parked notifications
in total, plus idle, cancellation, stop and timeout controls. Eight
rotated synthetic timing pairs:

| Workers | Stock → hint per enter/exit pair | Result |
|---|---:|---|
| 1 | 11.4 → 6.9 ns | eight wins |
| 2 | 21.8 → 25.6 ns | eight losses |
| 8 | 29.4 → 19.3 ns | eight wins |

Absolute saving is small; even this isolated test reverses at two workers.
Do not change the production gate or infer request latency.
[HATS (FAST 2026)](https://www.usenix.org/system/files/fast26-ren.pdf)
is useful for separating foreground latency from delayed background
progress, not for porting replica scheduling to this single store.
