# 197: native partial sparse volume reads

**Accepted independent patch.** Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, original engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Candidate/replay f771b4dbe3d3b3db2405782a3630fe2e95c86b90.

Only the existing committed single-block lookup path is changed: after successful native lookup of a hole or explicit zero, clear the requested bytes and advance. No payload path, overlay/writer path, format, proof or range validation is changed. This avoids allocating a whole 4096-byte temporary merely to copy zeroes.

Actual native comparison: four read sizes, three distributions, two repetitions and two interleaved invocations each for stock/candidate. Every lane prefilled destination buffers and verified all 16,384 reads exactly, including reopened/deep native verification. Median observed wall and allocated bytes:

| Size | Distribution | Stock ms | Candidate ms | Stock bytes | Candidate bytes |
|---|---|---:|---:|---:|---:|
| 64 | Hole | 25.42 | 5.57 | 73,319,024 | 442,984 |
| 64 | Zero | 19.18 | 4.57 | 73,269,248 | 393,216 |
| 64 | Mixed | 21.83 | 8.97 | 74,297,144 | 7,025,444 |
| 512 | Hole | 21.59 | 7.35 | 73,269,248 | 393,216 |
| 512 | Zero | 28.78 | 7.98 | ~73,269,248 | ~393,216 |
| 512 | Mixed | 29.73 | 11.57 | 73,622,064 | 6,350,496 |
| 1024 | Hole | 25.29 | 10.90 | 73,269,248 | 393,224 |
| 1024 | Zero | 26.55 | 11.55 | ~73,269,248 | ~393,216 |
| 1024 | Mixed | 31.44 | 14.36 | 73,622,064 | 6,350,496 |
| 4096 | Hole | 34.56 | 30.52 | 6,160,384 | 393,216 |
| 4096 | Zero | 38.80 | 37.43 | ~6,160,384 | ~393,216 |

4096 mixed initially contained two candidate host outliers (~220/240ms); independently repeated three alternating stock/candidate pairs gave medians 38.26→34.37ms, with consistent allocation savings and a stock 333ms outlier. No universal latency claim.

Reproduction: apply native.patch to exact owner engine; use the accompanying ordinary tests with the stock owner Go toolchain and run TestBacklogVolume197Partial with verbose output (stock and candidate independently). Focused race runs were 512/zero/0 and TestBacklogVolume189Readers/mixed/8/0. Producer identity and generated source map passed. The standalone focused binaries do not establish full-suite or strict retire-all qualification. Raw logs and exit receipts retained; replay byte-identical.
