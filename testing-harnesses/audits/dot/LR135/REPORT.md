# LR135: Smaller grouped replay windows reduce heap, not read bytes

**TESTED PREVIEW**: 256 KiB is the conservative memory candidate; 64 KiB
remains an alternate. No default changes. Four full primary papers informed
the distinction between kernel cache, userspace accumulation and reducing
work through shorter replay tails. See [source receipts](SOURCES.md).

| Whole native StoreOpen | 1 MiB heap / median | 256 KiB heap / median | 64 KiB heap / median |
|---|---:|---:|---:|
| 1,024 objects, 0.46 MB journal | 3.51 MB / 2.79 ms | 3.30 MB / 2.84 ms | 3.11 MB / 2.92 ms |
| 4,096 objects, 1.85 MB journal | 9.09 MB / 10.24 ms | 8.30 MB / 10.31 ms | 8.10 MB / 10.17 ms |
| 16,384 objects, 7.39 MB journal | 30.20 MB / 53.05 ms | 29.41 MB / 51.40 ms | 29.21 MB / 52.59 ms |
| Adopted V4, 0.23 MB tail | 5.65 MB / 4.97 ms | 5.65 MB / 4.96 ms | 5.48 MB / 5.15 ms |

For a 7 KiB checkpoint tail all windows had the same effective capacity
and essentially the same whole-open heap. Validation included 24,480
exact reads after full opens and 12,864 after checkpoint opens.
The 1,152 scanner episodes covered full range, last ten and last
group, solo warm/advised-cold and four concurrent warm scans. Cursors and
all sequence counters agreed. On the 7.39 MB native journal, 256 KiB
used 30 ReaderAt calls vs 9 at 1 MiB, both returned the same 7,389,448 B;
warm solo 7.51 vs 7.72 ms, advised-cold 8.25 vs 8.71 ms. The 53.8 MB mixed
log was different: 256 KiB needed 170 calls versus 53, cold 41.85 vs
46.06 ms, and warm similar at ~40.6 ms. Calls are not disk IOPS.

Remaining length is already the right default for short resume. Before
selecting either preview, qualify exact standalone binaries on a
different host/device class and one large authentic workload with grouped
batch sizes unlike this native fixture. No extra persistent state, format
change, kernel advice default or prefetch concurrency is justified.
