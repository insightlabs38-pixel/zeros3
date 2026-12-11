# MA1285: attribute synchronous snapshot speed without overlap

Compare the MA1257 one-pass baseline and MA1281 fused digest plus
same-snapshot late index, instrumented in the same binary. Six
interleaved pairs across five lanes; all 60 offload cells passed,
with exact signed ranges, equal logical upload-source counts, origin
request counts, and full verified object bytes in each pair. Bundles
and multipart exercise unchanged branches.

| Lane | Median complete, baseline → candidate | Median publication phase |
|---|---:|---:|
| Small single pack | 9.55 → 8.26 ms | 2.63 → 1.66 ms |
| 15 MiB single pack | 104.93 → 100.65 ms | 35.14 → 21.56 ms |
| 15 MiB, +3 ms/request | 113.60 → 97.94 ms | 41.22 → 23.74 ms |
| Bundle control | 22.62 → 19.95 ms | 6.98 → 6.85 ms |
| Multipart control | 169.63 → 167.73 ms | 45.92 → 44.41 ms |

Publication was faster in 16/18 eligible pairs; median allocations
declined by about 1.11 MB for both wide lanes. Complete time was
faster in 14/18 eligible pairs; one delayed pair was 3.986× slower,
and unchanged controls also had large excursions. Keep the supported
lower allocated bytes and smaller late phase, not a blanket end-to-end
speedup. The publication bucket includes sidecar and existing stub
work, not fsync alone. Live heap during readback is a different metric.
