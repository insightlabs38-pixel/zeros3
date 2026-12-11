# MA1511: batch adjacent raw records into bounded proof windows

Test only: aggregate multiple validated raw records into each increasing local read, feeding the same whole-pack SHA and each independent record/block digest. Compare the incumbent, one-record co-read, and 256 KiB / 512 KiB / 1 MiB grouping across five rotated brackets on each MA1510 archive. All 50 sidecars were byte-identical. The common guard stays at 4 MiB/95% and the holdouts here are reused for diagnosis, not an independent confirm set.

| File, at 1 MiB target | Stock → one-record → grouped calls | Stock → grouped local bytes | Median paired CPU vs stock |
|---|---:|---:|---:|
| Git | 316 → 76 → 12 | 15.75→7.88 MB | 0.904× |
| FFmpeg | 445 → 106 → 16 | 22.22→11.12 MB | 0.950× |

The grouped buffers reach about 1.0 MB. Smaller groups were not uniformly better for CPU: 256 KiB won all five Git pairs but only three FFmpeg pairs; 1 MiB won four Git and five FFmpeg pairs. On FFmpeg the median one-record ratio was slightly better than 1 MiB, despite more calls. The larger read window therefore buys much lower syscall counts but not consistent extra CPU improvement over the simpler co-read. Keep it as a measured option, not a default. No verification weakening or cold-device timing claim.

Reproduce with the MA1510 artifact set and supplied additional Go test. The timing fixture warms local file pages before each measured arm.
