# LR271: subprocess pinning reduces local alias noise, but outliers remain

Identical binary, three real files, three range sizes, all six execution orders, two processes per condition per order. **93,312 byte-exact native range reads**. Both requested masks were observed in their subprocesses. No CPU quota/frequency/global setting changes or new engine code.

| Scope | Median absolute log CPU ratio (null = 0) | >8% alias displacements out of 54 |
| --- | ---: | ---: |
| Inherited affinity | 0.0994 | 31 |
| Single logical CPU, lowest ID | 0.0645 | 23 |
| Single logical CPU, highest ID | 0.0465 | 21 |

Median dispersion lowered **35.1% and 53.3%**, satisfying the two-ID calibration. Median allocation discrepancies were effectively zero. The high-ID HAR16 Zstd case could still have an absolute log displacement of 0.670 in one cell; pinning alone is not enough to call a 5–10% time improvement. These are correlated workload cells, not independent statistical tests. Use the two pin IDs as separate sensitivity runs for contested follow-ups, retain mirrored unchanged-binary aliases, and keep default and pinned results separate. Scope is this test host/local runtime, not physical CPU isolation or general benchmark policy.
