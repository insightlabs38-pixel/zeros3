# MA1351: ordinary repack and explicit placement carry different populations

All three native cold source packs had 100 live records, with 20
also stored hot. Two cloned stores per lane used ordinary repack
carry or explicit cold destination, then deep verify, reopen,
and exact current-object reads. Ordinary repack carried 80 and
explicit cold carried all 100. This matches the code's verified
alternate-copy check: ordinary repack accepts another tier;
explicit placement requires a copy at its chosen tier.

| Fixture | Normal carry bytes / reclaim | Explicit cold carry bytes / reclaim |
|---|---:|---:|
| Compressible hot copies | 333,200 / 83,280 | 373,006 / 43,474 |
| Incompressible | 333,200 / 83,280 | 416,480 staged / 0 |
| Compressible owned | 124,121 / 292,359 | 207,401 / 209,079 |

In explicit cold placement the incompressible staged pack was
byte-identical and the existing pack was retained. Neither the
ordinary primary-aligned estimate nor the original heuristic
should be assumed to price explicit destinations. The clean
candidate affects ordinary offline raw-benefit selection only;
the online/placement and general recompression samplers stay
unchanged. No tier policy changed here.
