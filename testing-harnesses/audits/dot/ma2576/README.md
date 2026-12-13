# MA2576: test transient COVER scratch in multiple actual packs

Keep the staging and pack selection unchanged. Give one serial
pack-building scope an optional reusable workspace, with no global
pool and no adoption for large tables or over-1-MiB samples. Compare
A/A/toggled reuse over the same changed CMake and curl records as
MA2572 at a fixed 2 MiB grouping limit, changing neither record order
nor automatic preset admission. Verify the native packs and require
identical complete packed bytes after every arm, not merely equal
sizes. Report staging time, total allocations and retained workspace
separately. No automatic enablement included in this candidate.

All 18 native arms verified byte-identical complete packs,
including codec admissions, file sizes and pack digests.
CMake (12 packs) cumulative allocation medians were 95.99/98.24
MB stock versus 45.09 MB with the optional workspace. Curl
(eight packs) was 61.84/60.96→26.73 MB. The workspace retained
5.16/5.21 MB while its serial builder stayed alive. CMake median
staging time was 1.17/0.89→0.79 s, but control variation was large;
curl stayed near 0.45 s. Prefer the allocation result. No process
peak, concurrent compactions, or automatic enablement claim.
