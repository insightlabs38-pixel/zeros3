# MA2256: Wider singleton offload under a soft Go memory limit
Separate real ZeroS3 origin process, original zstd and curl release histories.
Compare the same 2 and 4 MiB single-PUT thresholds with unchanged bundle
policy at 24 and 256 MiB soft Go limits. Four full order rotations at
each limit; one forced GC before, not inside, the timed call.
All 32 applies verified the same origin contents, native artifacts, and
current/history after reopening.

| Lane | Soft limit | Paired CPU | Paired wall | Paired allocation | Median GC count, stock → wider |
|--|--:|--:|--:|--:|--:|
| zstd | 24 MiB | 0.904× | 0.897× | 0.989× | 3 → 3 |
| curl | 24 MiB | 0.936× | 0.936× | 0.995× | 5 → 5 |
| zstd | 256 MiB | 0.960× | 0.979× | 0.984× | 3 → 3 |
| curl | 256 MiB | 1.000× | 0.887× | 0.995× | 4 → 3.5 |

The 24 MiB lanes favored 4 MiB in three of four CPU pairs each and repeated
the logical local read savings of 75% and 56%. No higher median GC count in
the narrow tested process. Soft Go limit is neither RSS nor an amp guarantee,
and the 256 MiB curl wall evidence is mixed (two of four pairs). Keep MA2252
available as a bounded candidate where medium singletons are common; don't
infer benefit for bulk pending groups, multipart, or unrelated process loads.
