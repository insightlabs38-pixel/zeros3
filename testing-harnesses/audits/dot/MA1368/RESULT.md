# MA1368: LIST grouping and raw scratch can stay out of each other's path

Four native signed variants on the same stores: original, grouping,
scratch, and both. Both chooses pack grouping when the descriptor
churn guard passes, otherwise uses scratch if raw geometry qualifies.
This is not stacking two changes on each row. All 72 exact XML
responses were identical.

| Case | Original | Grouping | Scratch | Both |
|---|---:|---:|---:|---:|
| Default cache, scattered | 3.08 ms | 2.90 ms | 2.30 ms | 2.20 ms |
| Limit 16, clustered | 2.76 ms | 2.66 ms | 2.63 ms | 2.49 ms |
| Limit 16, scattered | 4.42 ms | 2.64 ms | 3.93 ms | 2.79 ms |

With the normal descriptor cache, both uses scratch and
allocated 1.20 → 0.88 MB without changing the 40 opens.
On the saturated lane both uses grouping, preserving the
1,000 → 40 reduction, and does not allocate a scratch buffer
that would be unused. This validates the compositional choice,
not additive speedups or a guarantee on other hardware.
