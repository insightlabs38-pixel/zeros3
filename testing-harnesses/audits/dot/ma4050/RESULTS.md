# MA4050: carry and destination savings compose in signed reads

Four signed range geometries plus independent concurrent
requests agreed byte-for-byte without fallback, ordinary and
race. Cache-matched arms did the same decode/read work.
Neither allocation reduction requires a container-format change.

| Range | Stock | Carry | Destination | Both |
|---|---:|---:|---:|---:|
| 1 MiB allocated | 12.03 MB | 9.93 MB | 10.95 MB | 8.88 MB |
| Wide allocated | 23.14 MB | 18.25 MB | 21.10 MB | 16.21 MB |
| Wide median elapsed | 24.66 ms | 16.32 ms | 22.69 ms | 17.43 ms |

Five rotated rounds; the combined arm won all five wide and
1 MiB pairs versus stock. It was slower than carry-only in the
wide elapsed median, so timing is not additive. The wide arm
still decodes 16 windows instead of 23 and retains 256 KiB
between pieces; short one-piece reads carry nothing.
MA4064 qualifies the one-stamp clean bundle; both standalone
patches remain available.
