# MA977: the qualified ZIP bundle has measurable composed behavior

Four interleaved fresh-process pairs of pristine DF64 and the exact MA973 build. Actual signed mixed-method and all-STORED peer loops used the same independent release fixtures and all 1,152 timed responses returned exact content. Pack-file reads are measured separately from process allocation and signed loopback wall. Ratios are candidate/baseline; omitted narrow lanes are in receipts.

| Fixture width | Lane | Local pack bytes | Local pack calls | Allocated bytes | Wall |
|---|---|---:|---:|---:|---:|
| 12582912 | stored-early | 0.025 | 0.016 | 0.054 | 0.079 |
| 12582912 | stored-middle | 0.139 | 0.111 | 0.228 | 0.280 |
| 12582912 | header-to-stored | 0.025 | 0.016 | 0.054 | 0.077 |
| 12582912 | deflate | 1.000 | 1.000 | 1.016 | 1.066 |
| 12582912 | stored-tail-many | 0.083 | 0.227 | 0.933 | 0.885 |
| 12582912 | deflate-first-many | 1.000 | 1.000 | 1.000 | 0.939 |
| 12582912 | raw-directory | n/a | n/a | 1.000 | 1.129 |
| 12582912 | tiny-stored | 1.000 | 1.000 | 1.000 | 1.060 |
| 0 | stored-full | 1.000 | 1.000 | 0.845 | 0.940 |
| 0 | stored-fragment | n/a | n/a | 0.847 | 0.887 |

Composed gains are lane-specific: wide early/crossing reduces returned pack bytes about 97.5%, and the front-tail lane about 92%. The raw-directory and DEFLATE control timings vary despite equal file counters. The warm all-STORED whole peer sees allocation benefit, not a general CPU promise. This experiment uses pack-file reads and live signed local requests; not physical cold-device or WAN evidence. It is the only timing for the composed stack: don't add constituent gains.
