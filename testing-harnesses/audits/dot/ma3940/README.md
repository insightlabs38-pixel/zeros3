# MA3940 / MA3966: skip-fit does not overcome the shared extent cap

Corrected fixtures stay within the four-declared-base grammar
and switch frame offsets to exercise up to five actual distinct
extent digests. The unchanged-miss observer was repaired before
the successful run. All eight geometries passed ordinary/race
with exact full and clipped signed bytes and no fallback.

| Four-frame geometry | Distinct extent capacity | Per-base fetched | Four shared, stop or skip |
|---|---:|---:|---:|
| Three disjoint extents | 90,915 B | 90,912 B | 90,912 B |
| Four fitting extents | 212,448 B | 212,444 B | 212,444 B |
| Four pressured extents | 451,302 B | 451,298 B | 1,805,192 B |
| Five pressured extents | 480,540 B | 552,602 B | 1,778,006 B |

There was no native fetch difference between stop and skip in
these eight actual recipes, despite the frozen-stream LR952
opportunity. The largest retained shared slice was 242,928 B,
within 256 KiB, not comparable to the per-base memory bill.
Do not default-admit based on the earlier same-size results.
MA3978 tests a distinct selective-bypass hypothesis against
large-only repeats and capacity pressure. No latency claim.
