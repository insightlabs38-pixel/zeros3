# MA3178 · Vue holdout does not reproduce the large optimizer heap gain

Ten verified Vue 2.6 releases provided 120 path-version rows from 12
files (23.97 MB selected). No package code ran. All six cold processes
produced identical plans and reopened output, with 105 applied
changes and 181,977 written bytes. Both trim arms dropped 432 programs
(268,368 raw capacity slots) so this was not an inert comparison.

| Go target | Stock A / B sampled live heap | Candidate sampled live heap |
|---|---:|---:|
| 384 MiB | 194.24 / 199.24 MB | 199.83 MB |
| 640 MiB | 195.67 / 199.53 MB | 192.55 MB |

The candidate sampled less Go-managed memory at both targets, but did
not consistently lower sampled live object heap. Cumulative allocation
was essentially unchanged; 384 MiB candidate timing was slower than
both stock arms, and 640 MiB was between them. These are limited
single-fixture comparisons, not RSS or cross-workload CPU claims.

Hold the default despite the Three.js signal in MA3174. Preserve the
candidate generator, exact [acquisition proof](raw/acquisition-proof.json)
and [native measurements](raw/measurements.txt) for narrower follow-ups.
