# MA983: the guarded SQLite window helps actual file ReadAt, not memory ReadAt

One lean binary against pinned DF65/DF66; 108 independently started timed invocations, 8 exact constructor emission proofs per invocation. Six matched rounds per fixture/route include identical baseline A and B for timing calibration. The 4 KiB page guard is inert. File pages were warmed, so these results reflect ReaderAt/copying/CPU costs, not disk device traffic. No result on the production manifest route in this experiment.

| Page size | Route | Calls per timed group | CPU B/A | CPU window/A | Wall B/A | Wall window/A | Alloc B/A | Alloc window/A |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| 1024 | file | 41720 → 664 | 0.938 | 0.809 | 0.945 | 0.815 | 1.000 | 4.998 |
| 1024 | memory | 41720 → 664 | 0.938 | 1.004 | 0.937 | 1.004 | 1.000 | 4.998 |
| 4096 | file | 5008 → 5008 | 0.997 | 1.005 | 0.982 | 0.984 | 1.000 | 1.000 |
| 4096 | memory | 5008 → 5008 | 0.953 | 0.998 | 0.976 | 1.012 | 1.000 | 1.000 |
| 512 | file | 142264 → 1120 | 1.014 | 0.787 | 1.010 | 0.786 | 1.000 | 2.620 |
| 512 | memory | 142264 → 1120 | 1.075 | 1.026 | 1.073 | 1.026 | 1.000 | 2.620 |

Small-page file CPU falls about 19–21% against baseline A and beats both baseline labels in the aggregate. The in-memory ReaderAt gains nothing and allocates a ~64 KiB working window. Keep the guarded mechanism conditional on a real backed source; the normal ZeroS3 constructor creates a manifest reader, so file-only evidence does not justify a default. Next isolate exactly that route, without publication/packing time or A/A confounding.
