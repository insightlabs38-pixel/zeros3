# MA989: SQLite node fanout has a real packed warm/fresh crossover

Pinned DF65/DF66. Wrote and reopened actual compacted SQLite stores at 16, 32, and 64 pages per node. All 1,728 timed signed ranges followed the native method with exact body and range headers, and six exact direct whole proofs passed. Shared verified-chunk caches were purged before each measured range; the representation root was either retained or reset. Local-file counters are bytes returned to the process, not device reads. Ratios are relative to fanout 64.

| Page size | Fresh root | Signed lane | Fanout | Pack p95 bytes | Pack p95 calls | Local signed p95 | Allocated bytes |
|---|---|---|---:|---:|---:|---:|---:|
| 4096 | false | cross-4k | 16 | 0.745 | 1.000 | 1.153 | 0.986 |
| 4096 | false | cross-4k | 32 | 0.830 | 1.000 | 0.615 | 0.985 |
| 4096 | false | sparse-4k | 16 | 0.847 | 1.000 | 0.801 | 1.075 |
| 4096 | false | sparse-4k | 32 | 0.898 | 1.000 | 0.762 | 1.069 |
| 4096 | false | wide-64k | 16 | 0.984 | 1.000 | 0.941 | 1.000 |
| 4096 | false | wide-64k | 32 | 1.000 | 1.000 | 0.844 | 0.997 |
| 4096 | true | cross-4k | 16 | 0.961 | 1.000 | 0.994 | 1.050 |
| 4096 | true | cross-4k | 32 | 0.907 | 1.000 | 0.911 | 1.006 |
| 4096 | true | sparse-4k | 16 | 1.095 | 1.000 | 0.846 | 1.147 |
| 4096 | true | sparse-4k | 32 | 0.984 | 1.000 | 0.495 | 1.014 |
| 4096 | true | wide-64k | 16 | 1.025 | 1.000 | 1.151 | 1.038 |
| 4096 | true | wide-64k | 32 | 1.014 | 1.000 | 0.970 | 1.010 |
| 512 | false | cross-4k | 16 | 0.648 | 1.000 | 0.770 | 1.121 |
| 512 | false | cross-4k | 32 | 0.766 | 1.000 | 0.810 | 1.023 |
| 512 | false | sparse-4k | 16 | 0.613 | 1.000 | 0.612 | 1.139 |
| 512 | false | sparse-4k | 32 | 0.741 | 1.000 | 0.724 | 1.035 |
| 512 | false | wide-64k | 16 | 0.976 | 2.571 | 1.001 | 1.046 |
| 512 | false | wide-64k | 32 | 0.984 | 1.571 | 1.487 | 0.994 |
| 512 | true | cross-4k | 16 | 1.891 | 1.000 | 1.955 | 1.628 |
| 512 | true | cross-4k | 32 | 1.223 | 1.000 | 1.400 | 1.393 |
| 512 | true | sparse-4k | 16 | 1.950 | 1.000 | 1.701 | 1.518 |
| 512 | true | sparse-4k | 32 | 1.237 | 1.000 | 1.103 | 1.167 |
| 512 | true | wide-64k | 16 | 1.214 | 2.375 | 0.957 | 1.210 |
| 512 | true | wide-64k | 32 | 1.063 | 1.500 | 0.799 | 1.085 |

The real 512-byte database confirms lower pack-byte p95 on warm sparse ranges yet substantially higher fresh-root cost. Its wide read also needs more calls under smaller fanouts. Do not reduce fanout there. For 4 KiB pages, 32 gave an initial ~10–17% warmer short pack-byte reduction with near-equal fresh counts; timed samples are preliminary. A 4 KiB-only independent A/A test with actual allocated-store receipts is warranted, not a general writer default.
