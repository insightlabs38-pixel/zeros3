# MA889: exact SST Snappy predictors can use less construction memory
Four native DF64 files, nine interleaved 2×2 rounds, 144 constructions, same root SHA and ordered group digests for all arms. Exact native ranges and full replay matched. The separate short-to-64 KiB direct predictor test passed with changing scratch widths/content; no prefix-only acceptance. Mode I avoids cloning/padding verified input in the Go translation, and S uses the private clear-and-reuse table/output path.

| Fixture | I CPU / alloc bytes | S CPU / alloc bytes | I+S CPU / alloc bytes |
|---|---:|---:|---:|
| generated wide Snappy | .960 / .949 | .925 / .905 | .935 / .854 |
| source curl | .975 / .894 | .998 / .764 | 1.010 / .660 |
| source jq | .935 / .879 | .844 / .744 | .907 / .623 |
| source nginx | .984 / .869 | 1.002 / .724 | .930 / .593 |

Combined allocated bytes fell 15–41% without altering normal recipe encoding; CPU is a smaller/mixed claim (curl +1%). Advance a clean combined candidate **only inside the request-owned SST constructor predictor calls** in [MA892](../MA892/PLAN.md). Keep standalone/replay predictor wrappers on the old padding path and do not introduce any new storage setting. The construction scratch arrays are request-owned, cleared where required, and output is immediately compared rather than retained between calls.
