# MA4016: tight carry matches decode coverage

All five tests (four signed geometries and four concurrent
requests per stock/full/256 KiB arm) passed ordinary and race,
with exact signed bytes and no fallback. Measurements use the
authenticated local engine, not remote-device traffic.

| Scope | Stock windows | All retained | 128 KiB | 256 KiB | 512 KiB |
|---|---:|---:|---:|---:|---:|
| 4 KiB | 1 | 1 | 1 | 1 | 1 |
| Edge | 2 | 2 | 2 | 2 | 2 |
| 1 MiB | 12 | 9 | 9 | 9 | 9 |
| Wide | 23 | 16 | 16 | 16 | 16 |

A 256 KiB carry retained 262,144 bytes after each trim vs
2,097,152 on the wide request, with identical payload and logical
base read counts. Peak observed at the end of a piece before trim
was 524,288 B on that arm. That is not an RSS or whole-process
cap. Wide medians: 26.02 ms stock, 19.02 ms full, 20.06 ms with
256 KiB (four of five paired wins versus stock); 1 MiB: 12.97,
10.23 and 10.53 ms (five of five for the bounded arm).
Small requests remove no decodes. MA4032 qualifies the clean
256 KiB policy only for requests crossing a piece boundary.
