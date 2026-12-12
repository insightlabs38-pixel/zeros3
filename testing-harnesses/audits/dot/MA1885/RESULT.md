# MA1885: Cooperative Verify scheduling helps the shared-runtime probe

Against the same MA1863 candidate, yield locally after 512 KiB or 2 MiB
of processed data per worker, during both deep chunk and whole-object
passes. The harness retained three scheduled verification starts.
Four interleaved triples per layout; all 5,376 signed results and 72
Verify reports matched. Medians, in ms:

| Layout | Yield interval | Verify work | Scheduled p95 | Release lag p95 |
|---|---:|---:|---:|---:|
| Raw | none / 512 KiB / 2 MiB | 140 / 135 / 145 | 13.69 / 1.29 / 4.03 | 13.47 / 1.08 / 3.07 |
| DEFLATE | none / 512 KiB / 2 MiB | 250 / 265 / 303 | 17.42 / 3.63 / 6.44 | 16.77 / 2.38 / 5.59 |

Foreground starting delay, not successful signed result integrity, drove
the shared-runtime effect. DEFLATE service p95 increased from 0.75 to
1.10 ms at 512 KiB even though scheduled p95 improved. The ordinary CLI
runs Verify separately from the server, so a shared-Go-scheduler result
does not justify changing the default. Keep the probe separate.
