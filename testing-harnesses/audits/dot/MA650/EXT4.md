# MA650 independently confirmed on ext4

Same native binaries, two reversed CPU affinities, exact eligibility and a new ext4 scratch directory. Fifty-four paired size/arm/pin repeats. All sizes removed the exact same names in order, kept CRC returns exact and preserved both independent physical and engine-accounting receipts. Warm metadata only, separate from the initial tmpfs timings.

| Files | Stock / A/A first pressured write | Cursor | Directory reads |
|---:|---:|---:|---:|
| 128 | 0.77–1.71 ms | 0.23–0.53 ms | 14 → 1 |
| 1,024 | 39.68–46.10 ms | 1.22–1.57 ms | 104 → 1 |
| 4,096 | 733–928 ms | 4.73–5.34 ms | 411 → 1 |

Largest row, baseline allocations ~227 MB vs 0.86 MB. Incumbent/candidate each left 75,489,280 physically allocated bytes and engine charge 75,485,192 bytes, matching the tmpfs exactness receipts; still no general physical accounting claim. The result is an individual write at actual eviction pressure, not a request, deployment or WAN latency claim. See [combined qualified patch](SELECTED.md).
