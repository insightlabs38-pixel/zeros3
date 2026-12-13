# LR792: how wide should the first digest partition be?

[Arman and Loguinov, ICDE 2026](https://irl.cse.tamu.edu/people/arif/papers/icde2026.pdf)
separate bucket width, skipping uniform prefixes, and small-sort costs
in an in-place MSD design. [Typhoon, BigData 2025](https://irl.cse.tamu.edu/people/zelun/papers/bigdata2025.pdf)
and [Clausecker and Schintke, July 2026](https://arxiv.org/html/2607.05302v1)
address locality and scratch costs of LSD sorting differently.
[Shlyk's May 2026 study](https://arxiv.org/abs/2605.25040) motivates a
separate repeated-key lane rather than assuming random distinct digests.

Here the transfer is only bucket width: 4, 6, 8, 10 or 12 bits, one
in-place partition, stock exact full-digest compare within each bucket.
Every candidate falls back to stock if one bucket would contain more
than three quarters of the rows. This is pure Go; no SIMD/network,
stability or virtual-memory design from those papers is assumed.

Use authentic CMake member hashes (natural archive order), three
increasing uniform SHA-256 descriptor traces, a repeated-CMake mix,
and a shared-prefix control. Each mode receives the same cloned
descriptors; arrays are sized per width, with no full-size scratch
copy beyond the equal input clone. Native focus, race and benchmark
receipts are needed before choosing a width.

| Workload | Stock | 4 bits | 6 bits | 8 bits | 10 bits | 12 bits |
|---|---:|---:|---:|---:|---:|---:|
| Real CMake | 1.97 ms | 1.52 | 1.41 | 0.92 | 0.67 | 0.39 |
| Uniform 65,536 | 19.44 | 29.22 | 13.65 | 12.64 | 9.29 | 6.89 |
| Uniform 262,144 | 81.74 | 72.05 | 70.28 | 52.83 | 48.52 | 43.42 |
| Uniform 524,288 | 192.78 | 165.90 | 138.86 | 121.49 | 101.60 | 139.02 |
| Repeated CMake | 68.02 | 49.89 | 46.35 | 35.60 | 47.94 | 26.31 |
| Shared prefix | 69.99 | 67.31 | 69.69 | 69.95 | 63.13 | 86.20 |

Four-run medians. Exact digests and lengths and the race check all
passed. Allocated B/op tied within each row (same input clone); the
12-bit arm's two fixed arrays are nevertheless 64 KiB on amd64.
No universal width: 12 bits beats 8 in four timing lanes, but it loses
at the largest scale and incurs a shared-prefix penalty. Keep MA2706's
8-bit choice until paired authentic measurements establish a threshold.
