# MA984: chaining bigger reads does not help the default SQLite manifest source

Pinned integrated DF65/DF66. Sixty-four KiB windows versus identical A/A on the actual native manifest ReaderAt (not the explicit file substitute). Two seeded loose and compacted CAS stores, six separately started processes per arm/layout/fixture, both warmed and shared-chunk-cache-cleared phases. All 720 timed native constructor streams produced the same ordered component and recipe proof. OS caches were not flushed.

| Page size | Layout | Verified cache cleared | CPU B/A | CPU window | Wall B/A | Wall window | Alloc B/A | Alloc window |
|---|---|---|---:|---:|---:|---:|---:|---:|
| 1024 | loose | false | 1.096 | 0.973 | 1.088 | 0.963 | 1.000 | 1.012 |
| 1024 | loose | true | 1.086 | 0.944 | 1.086 | 0.934 | 1.000 | 1.011 |
| 1024 | packed | false | 0.990 | 0.991 | 0.993 | 0.995 | 0.525 | 1.582 |
| 1024 | packed | true | 1.073 | 1.017 | 1.071 | 1.008 | 0.523 | 0.630 |
| 512 | loose | false | 1.014 | 0.957 | 1.018 | 0.956 | 1.000 | 1.007 |
| 512 | loose | true | 0.941 | 0.863 | 0.941 | 0.867 | 1.000 | 1.007 |
| 512 | packed | false | 1.003 | 1.029 | 0.999 | 1.029 | 1.116 | 4.067 |
| 512 | packed | true | 0.925 | 1.534 | 0.922 | 1.532 | 0.543 | 1.136 |

The window still cuts API calls by 98–99%, but the manifest reader already caches/coalesces sequential lower-level work. The strongest loose result is selective; packed 512-byte pages after clearing verified entries took 1.53× median CPU, versus 0.93× for A/A. Do not transfer the file-only MA983 result to the normal ingest path. Before proposing a native window, isolate whether its first larger probe disturbs the manifest reader's sequential-run setup and trace pack-file calls directly.
