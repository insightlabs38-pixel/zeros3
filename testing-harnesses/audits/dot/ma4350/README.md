# MA4350: count-only planned commit saves a full envelope copy

Planning currently Marshal-copies a buffer to check its limit,
then actual signed commit marshals again. Count the planning
Encoder output excluding its newline, or reuse the exact body
under 64 KiB. Over-cap edge accounting matches byte length exactly
at limit−1/limit/limit+1. Capture actual signed commit bodies and
verify each of 24 destination reads per arm. No request body,
proof, authorization or server behavior change. All ordinary/race.

Sixteen local encoding repetitions per cell, five rotated rounds:

| Commit window / encoded size | Stock alloc | Count plan | ≤64 KiB byte reuse |
|---|---:|---:|---:|
| Four / 24,335 B | 796,672 B | 403,584 | 398,336 |
| 32 / 194,519 B | 6,360,168 B | 3,213,992 | 6,360,168 |

All five count-only rounds reduce allocations. CPU at 32 shifted
16.46 → 15.18 ms (4/5); four-commit byte reuse 1.83 → 0.79 ms
(5/5). Reuse retains a buffer during payload transfer even if
bounded, and falls back at large sizes; count-only retains no
body. Prefer qualify count-only first (MA4360). These timings
exclude payload transfer and are not whole replication latency.
