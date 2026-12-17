# MA5026: exact ready-first retirement ordering cuts setup allocations

Tested an extracted Go sort/selection harness on valid synthetic
SHA-256 tier/ID keys, with 252 exact ordinary/race controls covering
the ready slice and first-error accounting prefixes. Neither probe
modified physical unlink, pinning or directory sync code.

| Shape | Stock median | Tuple comparator only | Ready filter + tuple | Allocation stock → both |
|---|---:|---:|---:|---:|
| 8 entries, all ready | 3.02 µs | 0.76 µs | 0.54 µs | 3,685 → 480 B |
| 256, about half ready | 192.5 µs | 50.8 µs | 18.8 µs | 353,466 → 9,312 B |
| 4,096, all ready | 6.88 ms | 1.30 ms | 1.08 ms | 8.59 → 0.42 MB |
| 4,096, none ready | 7.82 ms | 1.21 ms | 0.039 ms | 8.63 MB → 0 B |

Five samples per cell. Standard tiers have no prefix relationship,
so tuple comparison preserves the old concatenated-string order.
The native candidate should preserve generic correctness even if
a future tier name is a prefix, and must prove real ordered unlink,
failures, crash cuts and old-reader lifetime. No physical GC speed
claim from this setup benchmark. One failed compile at zero free
space was not counted; exact ordinary reused during race recovery.
