# MA1113: six-root Parquet + SST serving matrix

**Do not enable both at all cache sizes based on isolated wins.** Compared disabled, Parquet-only, SST-only, and both on two wide Parquet, a real Brotli V2 Parquet, two wide SST, and a RocksDB LZ4HC SST. Same six authority roots, authenticated 4 KiB ranges, source byte receipt, insertion-order FIFO budget and general-cache policy in one instrumented binary (not unmodified upstream). Runs used three rotations and duplicate disabled controls (median across all matching trials). 2,160 exact signed ranges in each of focused and race. No web-service latency claim.

| Shared cap | Parquet CPU / alloc | SST CPU / alloc | Both CPU / alloc | Final charged both |
|---|---:|---:|---:|---:|
| 4 MiB | 1.16× / 1.14× | 0.95× / 1.01× | 1.15× / 1.15× | 3,919,616 B |
| 8 MiB | 0.86× / 0.74× | 0.95× / 0.66× | 0.65× / 0.43× | 8,215,084 B |
| 12 MiB | 0.81× / 0.74× | 0.80× / 0.67× | 0.60× / 0.41× | 8,215,084 B |

At 4 MiB only the narrow typed SST remained. The measured four typed entries did not prove a useful hit rate: both typed paths regressed vs disabled at that budget. At 8/12 MiB all six typed entries fit and combined CPU and allocation improved. No candidate exceeded its charged budget. Results here support the separate clean MA1106 and MA1112 code for review, not a blanket lower-cap default. Compact projected rows and accurate wrapper accounting are separate follow-ups.
