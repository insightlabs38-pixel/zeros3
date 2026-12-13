# MA2698: remove stale heap work without changing verification policy

The existing scheduler pushes a later next-use record every time it
reuses a chunk. Older entries can remain until an eviction is needed,
even if only a small set of chunks is resident. This is planner
bookkeeping, separate from the simulated byte budget or the read policy.

Extracted actual planner: compare original to a typed heap with bounded
stale reaping, and to a fully indexed heap. Both preserved member order,
selected reads, use counts, and exact peak kept bytes across all five
budgets. Focus and race passed. Authentic cohort uses digest references
from small members of two CMake releases arranged as two streams; it
is not a measurement of whole tar objects or full verification time.

| Cohort at 1 MiB | Original | Reaped | Indexed |
|---|---:|---:|---:|
| CMake streams | 1.38 ms / 1.06 MB | 0.91 / 0.62 | 1.00 / 0.61 |
| Dominant reused chunk | 11.57 / 8.39 | 6.79 / 2.13 | 4.76 / 2.13 |
| Varied repeats | 29.27 / 9.32 | 15.62 / 6.04 | 27.04 / 6.04 |
| Mostly unique | 22.44 / 8.44 | 12.20 / 7.15 | 25.93 / 7.15 |

Four-run medians, allocated MB. For the CMake streams the queue peak
shrunk from 10,911 entries to 132 or 49 respectively, with exactly
9,089 reads. Indexed bookkeeping
slowed a mostly-unique/noisy holdout; take the simpler reaper into the
production qualification rather than changing the cache policy.
