# MA1376: bounded reuse of the LIST XML response

Test-only, stacked on MA1375. Compare fresh allocation, the existing shared byte-class pool, and a separate nonblocking two-slot pool capped at 256 KiB per idle slot. Recycle only after the response write finishes; keep the existing serialize-before-headers behavior. All measured warm direct-handler replies match the reference full-response digest; signed samples and overlapping signed requests also match, with continuation controls.

| Warm direct handler | Fresh | Existing class pool | Bounded two-slot pool |
|---|---:|---:|---:|
| 1,000 keys / 209 KB XML, median elapsed | 868 µs | 482 µs (7/7) | 442 µs (6/7) |
| Same large page, allocated bytes | 309,391 | 80,028 | 80,012 |
| Escape-heavy URL page / 755 KB XML | 2.86 MB alloc | 2.86 MB | 2.86 MB |
| 32 keys / 6.9 KB XML | 10,860 B alloc | 10,860 B | 10,860 B |

Escape-heavy and small requests are outside the reuse window; their timing differences are measurement noise. Prefer the isolated pool if signed end-to-end tests at higher concurrency support it, to cap idle memory and avoid coupling LIST to the ingest pools. The large escape-heavy allocation is a separate sizing issue. No engine or pool policy proposed from this direct-handler test alone.
