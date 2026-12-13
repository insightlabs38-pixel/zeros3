# MA2689: cold projection builds on actual stored CMake files

Test-only comparisons on the MA2680 sparse/dense engine. Scratch changes
MA2684's digest buffer; typed capture avoids hex encoding the namespace
digest only to decode it again; metadata-only mode reuses bounded pack handles
and does not materialize binary chunk refs. Combined uses all three.

| Lane | Stock | Scratch | Typed | Metadata-only | Combined |
|---|---:|---:|---:|---:|---:|
| Sparse, 144 files | 1.01 ms | 1.01 | 1.13 | 0.85 | 0.71 |
| Sparse, 1,401 mixed | 10.19 | 9.56 | 9.85 | 6.82 | 6.71 |
| Dense, 4,251 mixed | 37.65 | 29.10 | 30.90 | 20.89 | 17.96 |

Combined allocated 375 KB / 3.67 MB / 11.48 MB versus stock 564 KB /
5.45 MB / 16.57 MB, five-run medians. Mixed lanes add long metadata on
one in 20 real files and an 8 MiB controlled object. These are cold
projection-cache builds on populated local stores, not cold OS page cache,
remote performance or sync-speed measurements. Exact leaf rows, guards,
roots and missing-bucket responses matched. Race-tested exact cold builds;
incumbent signed path checked separately. MA2695 qualifies the engine patch.
