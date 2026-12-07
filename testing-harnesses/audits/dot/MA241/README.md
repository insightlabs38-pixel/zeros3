# MA241 complete: validate slab placement and sparse overhead on ext4

**A physical win for the wide fixture, not a default.** Seal actual ZMP1 page bytes in 256 KiB slabs using global digest, birth-walk, sharedness, and independent global A/A. Replay all verified roots at every prefix expiry, punch only fully dead aligned spans, and unlink empty slabs. Compare exact decoded objects, original visit sequence, and bytes. Full expiry leaves no slabs. This is an isolated harness, not a format or GC deployment.

| 256 KiB measure | Digest global | Birth-walk | Sharedness |
|---|---:|---:|---:|
| Git final allocated bytes | 565,248 | 528,384 | 507,904 |
| Wide initial allocated bytes | 6,529,024 | 6,537,216 | 6,529,024 |
| Wide final allocated bytes | 3,084,288 | 1,921,024 | 1,925,120 |
| Wide initial FIFO-8 file opens | 1,433 | 62 | 52 |
| Wide final FIFO-8 file opens | 204 | 9 | 9 |

All tested read counts, raw byte counts and open predictions matched [LR153](../LR153/README.md) with and without FIFO. After expiry both layouts retained over 1.15 MB less allocated space than digest order on wide. Unexpectedly, the real wide global baseline was 102,400 B **above** the model in the last phase: 2,981,888 B of SEEK_DATA-mapped regions across 211 extents in 26 files, but 3,084,288 B in st_blocks. Birth-walk had ten mapped extents at that point and no difference. This is consistent with extra extent metadata; we did not attribute every allocated block to a kernel structure. Neither metric counts full filesystem or device overhead.

Wide initial warm medians were 57.7 ms / 55.1 ms / 53.5 ms, with three paired repeats and an independent A/A of 57.8 ms; the 23–28× drop in opens is nowhere near a 23× speedup. One uncached-descriptor observation was a large timing outlier. By the last wide phase, 10.4 ms digest / 9.1 ms A/A vs 6.6 ms birth-walk or sharedness. Test and race passed. No cold-device latency or write-amplification claim. Next: budget small cohort fragmentation without throwing away the real reclaim benefit.
