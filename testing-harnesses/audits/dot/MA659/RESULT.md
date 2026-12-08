# MA659: repeat hits expose the cost of a tighter real budget

13,824 exact signed ranged reads across three identical-code modes (stock A/A and serialized physical reference), four nominal budgets and two repeats; batches of six concurrent reads and the same offsets repeated three times. The 256 KiB memory cache was deliberately held below the working set. Physical measurements on ext4 after ahead work settled.

At nominal 4 MiB the control holds 3.67–3.92 MB, 287 remote GETs and 8.96 MB transfer. Receipt control holds 2.64–3.24 MB, 297–306 GETs and 9.33–9.53 MB transfer at exactly matching charge; it removed the excess tail but evicted earlier. At 3 MiB the occupancy ranges overlap (2.74–3.02 MB control, 2.67–3.07 reference), but A/A range 9.25–9.66 MB and reference 9.56–9.86 MB overlaps; the final occupancy is not proof earlier evictions matched. Small caps were noisy across agents, and no consistent wall penalty can be claimed.

The cold single-pass result in MA658 did not expose repeat-hit costs. Same-nominal comparison is confounded by the effective cache budget; serialized reference isn't the proposed fix. [MA660](../MA660/PLAN.md) tests an explicitly reserved, per-file write path, not a global telemetry scan, with close/forget and signed concurrency controls.
