# LR795: sparse exact matches for verification alignment

[Hunt and Szymanski](https://repository.gatech.edu/server/api/core/bitstreams/2f0748da-274f-427a-b627-d0c0740fecd1/content#page=85)
index matching positions instead of filling an LCS table.
[Bringmann and Chaudhury](https://drops.dagstuhl.de/storage/00lipics/lipics-vol122-fsttcs2018/LIPIcs.FSTTCS.2018.40/LIPIcs.FSTTCS.2018.40.pdf)
formulate the per-symbol weighted objective. This prototype combines
that match enumeration with a max-prefix tree and predecessor records.
It processes candidate right positions in descending order so one
left occurrence cannot match itself twice.

| Controlled shape | Dense DP cells | Matches considered | Kept predecessor records | Prefix-index cells |
|---|---:|---:|---:|---:|
| Two rotated halves | 2,253,001 | 1,500 | 1,501 | 1,501 |
| Displaced, mostly identical | 2,658,271 | 1,500 | 1,501 | 1,771 |
| Few symbols, many repeats | 640,001 | 70,933 | 66,368 | 841 |

The maximum weight matched dense exact DP in all 131 attempted cases,
and every reconstructed pair is identical and increasing in both
streams. An all-equal 1,600×1,600 control hit the explicit 65,536-match
cutoff and was skipped, not treated as an improvement. Counts are
structures of different sizes, not measured Go heap bytes or timing.

This is an exact alignment solver under its budget, not an optimal
verification cache scheduler. Equal-weight paths can differ in later
cache residency. Next test both real schedules and Go allocations
rather than assuming the dense result transfers unchanged.

