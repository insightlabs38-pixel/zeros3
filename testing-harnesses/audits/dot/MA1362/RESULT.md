# MA1362: fused ZMF4 ref loops do not reproduce a large CPU gain

Repeated actual compact decode on one Go processor with GC disabled
only during each timed sample and the same allocated bytes. Tested
five manifest widths and kept the no-ref path as a control.
All matched decoded fields, rows and per-call allocation counts.

For the full materializer, 1,024 rows measured 41.47 → 39.74 µs,
8,192 rows 363.51 → 361.31 µs, and 32,768 rows 1.315 → 1.286 ms.
With no references materialized, even unchanged controls varied at
this scale. The 8,192-row gain seen in MA1361 was not robust to
controlling GC and changing the fixture metadata. There is no
strong throughput or allocation case for a patch.
