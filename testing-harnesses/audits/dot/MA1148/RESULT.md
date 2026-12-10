# MA1148: compact uniform SST trailer rows remove the tested admission cliff

7,200 exact signed ranges in ordinary native replay on the six structured fixtures plus 12 persisted roots; byte-exact width-boundary checks, no fallback, deep Verify. Cache-only projection keeps the format and digest encoding unchanged. The first parse still temporarily creates full-width trailers. The two large Rocksdict SstFileWriter inputs represent a favorable uniform case; nonuniform actual DB flush holdout is MA1149.

| Metadata cap | Stock Parquet/SST/root hits | Packed trailers | Median allocated bytes, paired |
|---:|---:|---:|---:|
| 3 MiB | 51 / 17 / 60 | 51 / 51 / 60 | 0.550× |
| 3.25 MiB | 0 / 0 / 0 | 51 / 51 / 60 | 0.375× |
| 3.5 MiB | 0 / 0 / 0 | 51 / 51 / 60 | 0.376× |
| 3.75 MiB | 36 / 36 / 0 | 51 / 51 / 60 | 0.672× |
| 4 MiB | 51 / 51 / 60 | 51 / 51 / 60 | 0.997× |

At 4 MiB, where both fully fit, equal-role charged bytes fell 3,983,032→2,932,056, almost exactly the two expanded trailer vectors. At 3.25 MiB paired CPU ratios were 0.361–0.475; other CPU lanes varied more. This is charged typed metadata (not measured RSS), and the result does not generalize to varied trailer spans. Use MA1149 to decide whether to qualify a clean typed-cache patch.
