# MA1873: Independent A/B of combined Verify and sealed scrub

Stock DF79 versus exact [MA1870](../MA1870/) binary in separate
fresh processes, three rotated pairs each on four layouts. Each arm
performs ordinary deep Verify and actual sealed-pack scrub. The A/B
agreed on the complete JSON digest of each report; all 72 signed
post-check ranges were exact.

| Layout | Verify allocation, stock→combined | Sealed scrub, stock→combined |
|---|---:|---:|
| Many 1 KiB raw records | 23.02→4.06 MB | 20.01→3.29 MB |
| 64 KiB raw | 80.07→0.66 MB | 21.15→18.00 MB |
| 64 KiB DEFLATE | 82.46→2.20 MB | 13.74→6.72 MB |
| Small 4 KiB DEFLATE | 24.70→2.49 MB | 12.22→1.85 MB |

Median Verify CPU fell 84.0→68.8 ms for 64 KiB raw and
142.7→129.6 ms for 64 KiB DEFLATE. Some scrub CPU deltas were
small; allocation improvements do not imply equivalent wall-time,
I/O or peak-RSS savings. Both original verification scopes retain
their separate checks.

Reproduce from pinned DF79 and MA1870 with the adjacent Go test
and launcher. The launcher requires exact report digests before
accepting the A/B.
