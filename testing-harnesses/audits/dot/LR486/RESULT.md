# LR486: direct aligned point reads on real tiles

Three actual on-disk layouts, same single-chunk 4 KiB holdout and independent validation. Linux O_DIRECT read a page-aligned manifest window first; only after verifying/decoding it did the test locate its body. If the entire body record was already in that first read, it reused it; otherwise it issued a second aligned read. All 2,016 timed bodies matched and all stores verified. The data reads bypass the Linux file page cache; this is not the signed GET engine, and device-side caching and dictionary reads can still affect elapsed times.

| Layout | Median direct calls per 96 GET pairs | Bytes returned | Typical first-window reuses |
|---|---:|---:|---:|
| Ordinary | 129 | 671,744 | 63 |
| Full manifest-first | 192 | 929,792 | 0 |
| 4 KiB-budgeted tiles | 127 | 659,456 | 65 |

Full manifest-first raised aligned data I/O about 38%; tiles stayed near stock (about 2% less returned data). Median per-round p95s also differed but were noisy and do not justify a cold service latency claim. The colocating theme predates ZeroS3 ([C-FFS](https://www.usenix.org/conference/usenix-1997-annual-technical-conference/embedded-inodes-and-explicit-grouping-exploiting)); [CoFS, FAST ’26](https://www.usenix.org/conference/fast26/presentation/wang-li) uses a different read-only container layout and does not validate this S3 serving strategy. Next cost the writer's buffer ownership and parallelism rather than changing the default.
