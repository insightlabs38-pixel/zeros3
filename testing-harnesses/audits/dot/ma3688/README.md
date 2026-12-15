# MA3688: 65,536 actual retained versions under cache pressure

Separate native compile/seed/run markers; 512 keys × 128
persisted versions in 256 pages (6,220,170 encoded bytes).
Fresh namespace page cache for each paired arm. Two stocks
are the same projected planner without exact reservation.
All five rounds per cache matched full ordered plans and no
journal writes. A 6,144-row sibling matched under race.

| Cache | Stock → reserved plan allocation | Stock → reserved page reads | Elapsed medians |
|---|---:|---:|---:|
| Disabled | 51.71 → 24.69 MB | 256 → 510 | 19.81–28.96 → 14.92 ms |
| 1 MiB | 51.74 → 24.72 MB | 256 → 509 | 19.51–23.64 → 17.44 ms |
| 16 MiB | 51.75 → 18.48 MB | 256 → 256 | 21.89–31.56 → 10.79 ms |

The candidate beat both stocks 5/5, 4/5, 5/5 respectively.
These are generation page read calls, not device bytes.
The extra checked reads were real with a tight namespace
cache even though elapsed still fell on this host. No
unconditional cold-device or remote I/O claim; measure an
observed evicted page-cache control before making one.
