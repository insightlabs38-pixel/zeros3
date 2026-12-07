# LR236: fixed-layout timing on held-out zlib releases

Use the same frozen LR234 native served-range harness on a third original release pair: zlib 1.3.2 to 1.4. Match the publisher's SHA-256 before compilation, use the exact modified authority roots in scratch stores, and reject any fallback. Three counterbalanced passes with 128 exact 4 KiB reads per cell. Cold applies to the specified process caches, not the OS page cache.

| Basis | Store B | Cold p50 / p95 ms | Warm p50 / p95 ms | Cold / warm B per read |
|---|---:|---:|---:|---:|
| CDC | 1,974,272 | 4.45 / 9.24 | 2.09 / 6.43 | 2,023,059 / 1,561,235 |
| 32 KiB | 1,978,368 | 3.68 / 8.08 | 1.75 / 6.20 | 1,946,400 / 1,473,677 |
| 8 KiB | 2,007,040 | 4.05 / 13.77 | 1.83 / 6.86 | 2,026,502 / 1,368,709 |

The 32 KiB shareable basis costs 4 KiB extra and maintains the best typical and tail numbers on this holdout. Its cold p95 ranged 8.00–8.42 ms, versus 8.26–12.66 for CDC. At 8 KiB, cold allocation did not improve, cold p95 worsened, and total store allocation rose by 32 KiB. The 8 KiB benefit on the original nginx family is not general. Start planning experiments with 32 KiB and price the write/repack; do not hard-code new behavior on three families.

Use the exact MA443 overlay, LR232 compiler helper, original files from [zlib fossils](https://www.zlib.net/fossils/) and [zlib release](https://www.zlib.net/), and the provided test: `LR236_INPUT=… go test -count=1 -run '^TestLR236ZlibAuthorityBasisRangeCost$' -v`. SHA fingerprints are in evidence; input archives are not included.
