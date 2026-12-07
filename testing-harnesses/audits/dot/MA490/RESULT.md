# MA490: ordinary GC exposes a wide benefit and a narrow tradeoff
**Hold MA488 rather than promote on a single synthetic fixture shape.** Same exact native store and read offsets as MA483, 256 byte-checked 4 KiB operations per batch. GOGC72, GOMAXPROCS2, one or four concurrent clients, two mirrored processes per source. 18,432 byte-checked reads. Data caches unchanged. Force a collection before each batch, not inside it; CPU is summed across process threads.

| Cols / clients | CPU ms, canonical → pointer | Wall ms | Allocated MiB per batch | GCs |
|---|---:|---:|---:|---:|
| 16 / 1 | 61.5 → 74.0 | 41.5 → 50.5 | 77.36 → 76.86 | 54.5 → 55.0 |
| 16 / 4 | 64.0 → 65.0 | 33.5 → 35.0 | 78.90 → 78.02 | 36.5 → 34.5 |
| 128 / 1 | 91.0 → 100.5 | 60.5 → 67.5 | 100.94 → 96.07 | 66.5 → 65.0 |
| 128 / 4 | 81.5 → 73.5 | 42.0 → 39.5 | 98.35 → 94.74 | 41.5 → 40.5 |
| 1,024 / 1 | 266.0 → 225.5 | 186.5 → 162.5 | 272.91 → 232.32 | 100.5 → 87.5 |
| 1,024 / 4 | 288.5 → 257.0 | 151.0 → 135.5 | 263.75 → 229.24 | 60.0 → 53.5 |

At 1,024, CPU −15.2%/−10.9% with materially fewer collections. At 16/128, the one-client screen moves in the wrong direction and no-GC results differ. Process-level reversal is not a reason to hide either condition. These are synthetic width-controlled objects, not a deployment claim; verify on independently produced native Parquet and explain narrow CPU before selection. [Code](ma490_parquet_gc_linux_test.go.txt) · [Raw](raw).

Long receipts in `raw/` use `base64 -d file.gz.b64 | gzip -dc`.
