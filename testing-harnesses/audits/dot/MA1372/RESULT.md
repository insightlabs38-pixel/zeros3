# MA1372: parallel short-root raw retention, test only

DF71/DF72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`, with the MA1366 raw LIST fast path. In two-worker maintenance, ordinary repack was compared with leaving only verified live manifest records up to 128 B raw. Original stores cloned before repack. Seven counterbalanced signed LIST pairs per cohort matched XML byte-for-byte.

| Case | Pack bytes ordinary / short raw | Raw roots | Median wall | Median allocation |
|---|---:|---:|---:|---:|
| 1 KiB objects | 734,935 / 744,641 | 0 / 1,200 | 2.75 / 1.28 ms (7/7 faster) | 1.35 / 0.86 MB |
| 4 KiB objects | 1,999,973 / 1,999,973 | 1,200 / 1,200 | 1.64 / 1.51 ms (3/7) | 0.859 / 0.859 MB |
| Repeated rich metadata | 743,628 / 743,628 | 0 / 0 | 4.19 / 4.14 ms (2/7) | 1.98 / 1.98 MB |

The 1 KiB result repeats MA1369's serial direction at +1.32% pack-file bytes. Timing shifts in unchanged controls are noise, not a speedup. Test-only toggle; no policy proposed yet. First target the same compressed reads with bounded input/output scratch, retaining ordinary packs and their byte savings. These timings are warm local tests, not network or tail-latency claims.
