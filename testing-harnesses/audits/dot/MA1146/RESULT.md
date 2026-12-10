# MA1146: keep the sized read; hold the fused descriptor parser

Four modes in one instrumented binary: stock, sized file read, fused descriptor parser and both. Eight counterbalanced rotations of 24 exact signed 4 KiB responses per mode and shape; 2,304 timed signed responses in each ordinary/race build, plus limit checks and deep Verify. Engine metadata caches purged between requests; no cold-device claim, no fallback.

Ordinary paired median ratios vs **stock**:

| Refs | Sized only: CPU / allocated | Fused only | Both |
|---:|---:|---:|---:|
| 128 | 1.020× / 0.984× | 0.892× / 1.000× | 0.927× / 0.984× |
| 2,048 | 1.004× / 0.887× | 0.951× / 1.000× | 0.939× / 0.887× |
| 8,192 | 0.857× / 0.762× | 1.013× / 0.999× | 0.840× / 0.762× |

Comparing **both directly with sized only**, the ordinary incremental paired CPU medians are 0.964/0.993/0.972×, with all three ranges crossing parity; allocation medians are exactly 1.000×. The 8,192-ref race lane does show incremental improvement (0.799× CPU, 0.883× allocation) but that does not justify added parser logic for uninstrumented serving. Keep qualified MA1145 and retain experimental decoder code for later parse-dominated lanes. Do not add it to MA1147's serving bundle.
