# LR-SQLITE-FANOUT: smaller nodes help warm metadata but can hurt fresh roots

Pinned integrated DF65/DF66; 40 exact native SQLite replays across two page sizes and four actual history states. The decoder already accepts each prescribed fanout. Native encoded page records are unchanged; root and node record prices are charged once per digest. Compare the same sparse and fixed 64-page-boundary byte intervals across candidates. “Fresh” adds the serialized representation root's modeled read price to touched node record costs; it does not measure device or protocol I/O.

| SQLite page | Pages/node | Newest price change | Four-state price change | Sparse 4 KiB p95: warm root / fresh root | Fixed crossing 4 KiB p95: warm / fresh root |
|---|---:|---:|---:|---:|---:|
| 512 | 16 | +1.231% | -0.085% | 1,248 / 22,719 | 1,248 / 22,719 |
| 512 | 32 | +0.409% | -0.187% | 2,304 / 13,100 | 2,304 / 13,100 |
| 512 | 64 | +0.000% | +0.000% | 4,416 / 9,892 | 4,416 / 9,892 |
| 512 | 128 | -0.205% | -0.138% | 8,640 / 11,456 | 8,640 / 11,456 |
| 512 | 256 | -0.307% | -0.200% | 8,544 / 10,030 | 17,088 / 18,574 |
| 4096 | 16 | +0.173% | -0.146% | 1,254 / 4,944 | 1,257 / 4,947 |
| 4096 | 32 | +0.057% | -0.065% | 1,161 / 3,066 | 2,320 / 4,225 |
| 4096 | 64 | +0.000% | +0.000% | 2,225 / 3,255 | 4,447 / 5,477 |
| 4096 | 128 | -0.030% | -0.024% | 4,353 / 4,929 | 8,696 / 9,272 |
| 4096 | 256 | -0.043% | -0.052% | 8,602 / 8,968 | 17,198 / 17,564 |

At 64→32 fanout, modeled sparse warm metadata is ~48% smaller on both page sizes, but the fresh-root cost grows on the 512-byte fixture and is slightly smaller on 4 KiB pages. At 16 the fresh-root cost clearly grows on both. Retention price barely moves, so storage is not a rationale by itself. Keep production at 64 pending actual signed packed reads with fresh/warm representation root controls; do not infer end-to-end p95 or change the writer now.
