# MA4850: cold decoded pages reuse, with fresh SHA before every hit

Physical signed catalog, 16 snapshots of 1,024 rows with shared or
disjoint pages. “Cold” means cleared decoded snapshot memos, not cold
disk. Identical bytes in every list and warm repeat. The hot memo path
never entered the cold decoder. A locally changed current page was
refused even after its decoded form had been admitted; restoring the
exact original then succeeded. Both ordinary and race passed.

| Shape / lane | Fresh page checks A / reuse / B | Decodes A / reuse / B | Allocation MB A / reuse / B | Elapsed ms A / reuse / B |
|---|---:|---:|---:|---:|
| Shared ordinary | 256 / 256 / 256 | 256 / 32 / 256 | 18.007 / 14.104 / 18.006 | 24.53 / 20.35 / 26.82 |
| Shared race | 256 / 256 / 256 | 256 / 60 / 256 | 17.985 / 14.788 / 17.985 | 117.46 / 97.02 / 113.18 |
| Disjoint ordinary | 243 / 243 / 243 | 243 / 243 / 243 | 17.967 / 17.967 / 17.967 | 31.36 / 32.88 / 30.76 |
| Disjoint race | 250 / 250 / 250 | 250 / 250 / 250 | 17.983 / 17.983 / 17.983 | 131.18 / 119.23 / 143.30 |

Both timing controls lost all three shared comparisons in each lane.
Disjoint timing was mixed, not a speedup. Physical page groupings can
vary across the independently initialized lanes. Retention is bounded
by nominal accounted decoded bytes, not a process-peak measurement.
No disk reads or validation were removed. Hold promotion until mixed
and late related histories, explicit retained-byte accounting, and
the exact read error are independently verified.
