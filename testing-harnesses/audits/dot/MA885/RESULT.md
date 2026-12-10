# MA885: hold SST restart reread bypass after real early/delayed controls
Five new native inputs, 90 rotated construction receipts, unchanged exact root and digest order, exact ranges and full source. The held-out source-derived 16 KiB tables all found the first restart pair in the first block. Two separately generated real RocksDB tables forced a first-block decision and a delayed decision after 86 of 444 blocks; both controls were confirmed by the live route.

| Held-out input | Blocks reused | Candidate CPU / allocated bytes | CPU wins |
|---|---:|---:|---:|
| curl 16 KiB | 1 | .991 / 1.000 | 5/9 |
| jq 16 KiB | 1 | 1.036 / 1.000 | 3/9 |
| nginx 16 KiB | 1 | .955 / 1.000 | 7/9 |
| dense early | 1 | 1.056 / 1.000 | 0/9 |
| dense delayed | 86 | 1.084 / .972 | 3/9 |

The prior full-scan improvements remain measured, but moving the inference earlier is not neutral across supported shapes. Do not install the broad variant. A future size/codec gate would need a genuinely wide delayed holdout; a producer-declared interval is not equivalent to the actual first restart framing. Retain the dual test and source without deployment.
