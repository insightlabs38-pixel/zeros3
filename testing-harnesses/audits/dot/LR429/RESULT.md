# LR429: shrinking the window share is not monotonic at 4 MiB

11,808 exact signed native ranges, four counterbalanced rotations, no fallback, deep Verify; ordinary CPU only. Same three recurring archive mixtures and generated fixtures as LR426. Table compares median paired CPU/allocated bytes to complete metadata budget and no decoded windows.

| Reserve | Metadata-heavy | Window-heavy | Mid-trace switch |
|---:|---:|---:|---:|
| 256 KiB | 0.965× / 1.193× | 1.041× / 1.068× | 1.013× / 1.096× |
| 512 KiB | 0.562× / 0.989× | 0.790× / 0.855× | 0.740× / 0.889× |
| 768 KiB | 0.656× / 0.994× | 0.489× / 0.555× | 0.676× / 0.808× |

256 KiB yielded zero retained windows and zero hits despite 30/180/90 decode misses per cohort; the per-shard admit bound is **half** the shard budget and a full window is 16 KiB. Paying for work that cannot persist is a poor option. 512 and 768 KiB admitted windows but the companion metadata cap (3.5 or 3.25 MiB) lost every Parquet/SST/root hit in these traces. 768 KiB delivered 112 hits in the window-heavy lane, versus 144 at 1 MiB in LR426. The larger **1 MiB** reserve from the independent LR426 run actually preserved more metadata hits than the 512/768 KiB reserves here. LR431 tests whether scaled entry admission, not simply FIFO capacity, causes this reversal.

No smaller reserve replaces the 1 MiB benchmark choice globally. No default. A subfloor bypass could avoid wasted decode in programmatic tiny budgets, but would need to preserve any useful same-window concurrency sharing; current operator MiB configuration is already above the full-window floor. Keep as a future idea rather than changing semantics now.
