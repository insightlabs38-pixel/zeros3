# MA2004: warm signed GETs in separately compiled stock and patched processes

Six paired fresh processes per arm, 1,248 measured exact signed
4 KiB requests per lane. The clean MA1998 engine patch and stock
DF79 are compiled separately. Both receive the same call counter;
there is no cache implementation selector in the timed path.
Backend pages were warmed and decoded-chunk reuse cleared to
exercise the index. Each timed lane made 2,608 index calls and
zero backend GETs, and returned all expected logical bytes.

| Warm parsed aliases | Process CPU stock → patch | Wall stock → patch |
| --- | ---: | ---: |
| 32 | 227.73 → 224.70 ms | 187.63 → 185.35 ms |
| 4,096 | 265.38 → 253.48 ms | 221.67 → 207.69 ms |

The earlier short small-cache slowdown did not persist in these
medians. Paired results are noisy, with outliers in both directions.
Four of six wide CPU pairs favored the patch, two did not.
This does not establish a universal whole-GET speedup. The strong
claim remains constant-time recency and the isolated lookup win.
This is signed loopback with warm data, not WAN or cold storage.

Use reproduce-df79-remote-index-a-b.sh at the audit directory root.
