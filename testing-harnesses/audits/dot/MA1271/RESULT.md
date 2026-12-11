# MA1271: test the narrow short-slab policy in different burst orders

**Outcome: qualify a separate conservative candidate, no default.**
Reuse an existing full slab first and clip only eligible <=512 KiB
payloads otherwise. Normal GC, same original charge, 3,264 exact pack
scans across three crossed layout series and four policies. Each
workload kept origin GETs and returned bytes exact across policies.

| Workload, client median | Stock | Short-only clipping with full reuse |
|---|---:|---:|
| Short-only peak active slabs | 64.0 MiB | 8.0 MiB |
| Short-only heap after first idle GC | 64.2 MiB | 8.2 MiB |
| Short-only allocated bytes | 71.2 MiB | 15.1 MiB |
| Short-first mixed heap after first idle GC | 68.2 MiB | 68.2 MiB |
| Short-first mixed allocated bytes | 74.8 MiB | 82.9 MiB |
| Wide-first mixed allocated bytes | 74.8 MiB | 74.8 MiB |

The narrow compromise avoids the measured mixed idle inflation but
gives up the original mixed peak slab cut and still has roughly 11%
startup allocation cost in the short-first sequence. Full-first with
all classes lowered mixed idle heap to ~60 MiB but was more
order-sensitive in allocated bytes and had worse wide-first elapsed
timing. The narrow choice is for attaining the short-only footprint
without claiming a mixed win; use MA1273 to check the independent
small change. No origin or on-disk policy change.
