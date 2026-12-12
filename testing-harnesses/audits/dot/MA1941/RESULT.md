# MA1941: Rounded summaries skipped no reads on the measured probes

Derive an exact coarse maximum and fine occupancy bits during the
same verified posting scan. Keep format unchanged. Six rotated
repeats on 40 real files and four wide runs per lane, 720–768 probes
per repeat. Maxima only, occupancy only, and both return all the
same ordered answers including retirement and duplicate controls.

| Lane | Baseline and each candidate: calls | Returned bytes |
|---|---:|---:|
| Native Go compiler SSA sketches | 157,851 | 24,614,441 |
| Uniform mixed | 40,448 | 7,200,000 |
| Deep repeated | 27,911 | 3,491,114 |
| Sparse feature matches | 26,929 | 3,580,019 |

Queries were often misses *within occupied buckets*; a prefix
summary cannot help with that. Whole-run maxima already cover
much of the full-window case. The combined summaries would hold
36,864 extra payload bytes and produced no I/O win in these lanes.
No default or new format. A more disjoint prefix workload is a
separate positive control, not proof this trace had empty buckets.
