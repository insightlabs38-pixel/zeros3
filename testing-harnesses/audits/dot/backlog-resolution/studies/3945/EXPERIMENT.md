# Native equal-compression cross-writer Parquet economics
Exact current DF235 ordinary FileTree import, no patch or explicit page extent mapping. Actual 120 externally generated, independently verified Parquet files: 48 PyArrow25.0.1 plain/selective token, 48 DataFusion56 Rust plain/all dictionary, 24 DataFusion selective token. Original same four Go source versions and fixed row groups8192/32768, fixed vs CDC0/2. 30 independent storage arms (four version files each), exact ordinary source hashes, raw compaction then full matched recompression/repack, allocated/native payload counts and verified reopen. Token-only and plain matched across writers; all-column dictionary explicit extra Rust control. Regenerate exact producer receipts before every native run. Native reference completed with all 30 arms passing; no format/default changes.


| Producer | Rows/group | Dictionary | Fixed allocated B | CDC0 B | CDC2 B | CDC2 vs fixed |
|---|---:|---|---:|---:|---:|---:|
| 3912 | 32768 | false | 1363968 | 1019904 | 987136 | -27.6% |
| 3912 | 32768 | true | 1429504 | 1101824 | 1052672 | -26.4% |
| 3912 | 8192 | false | 1511424 | 1208320 | 1421312 | -6.0% |
| 3912 | 8192 | true | 1589248 | 1249280 | 1503232 | -5.4% |
| 3943 | 8192 | false | 1634304 | 1175552 | 1069056 | -34.6% |
| 3943 | 8192 | true | 1617920 | 1757184 | 1748992 | +8.1% |
| 3943 | 32768 | false | 1622016 | 1060864 | 966656 | -40.4% |
| 3943 | 32768 | true | 1470464 | 1630208 | 1626112 | +10.6% |
| 3944 | 8192 | "token" | 1613824 | 1200128 | 1093632 | -32.2% |
| 3944 | 32768 | "token" | 1609728 | 1093632 | 1003520 | -37.7% |

Selective token dictionary and plain both preserve the benefit at 32K across both writers; all-column Rust dictionary reverses it. At 8K C++ CDC0 beats CDC2; there is no universal boundary policy. This is allocated local native storage after matching compression, not an extrapolation from page-byte union.
