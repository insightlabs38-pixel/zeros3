# MA961: compact ZIP unit metadata misses the materiality gate on ordinary entries

Two release-derived ZIPs with ordinary 16–36 KiB entries. The compact offset/length index (1) and sequential varint cursor (2) keep wire bytes and validation unchanged. Six whole native reconstructions and 360 signed raw/DEFLATE ranges passed. Typed caches were freshly initialized per lane, then hot reads repeated. The cache was roomy, so this is not a capacity-pressure result. The A/B laboratory layout holds both experimental alternatives in the common segment struct, conservatively understating the best compact-only footprint.

| Family | Lane | Mode | Derived charge (bytes) | First latency | Warm latency | First allocated bytes | First allocs |
|---|---|---:|---:|---:|---:|---:|---:|
| git | deflate-first | 1 | 42232 → 41808 | 1.131 | 0.993 | 1.000 | 0.985 |
| git | deflate-first | 2 | 42232 → 41632 | 0.775 | 1.029 | 1.000 | 0.969 |
| git | deflate-last | 1 | 42232 → 41808 | 0.906 | 1.147 | 1.000 | 0.983 |
| git | deflate-last | 2 | 42232 → 41632 | 1.231 | 1.032 | 1.000 | 0.970 |
| git | raw-directory | 1 | 42232 → 41808 | 1.219 | 1.001 | 0.997 | 0.976 |
| git | raw-directory | 2 | 42232 → 41632 | 1.028 | 1.082 | 1.000 | 0.986 |
| libarchive | deflate-first | 1 | 39992 → 39720 | 0.873 | 1.163 | 1.000 | 0.982 |
| libarchive | deflate-first | 2 | 39992 → 39584 | 1.025 | 1.065 | 1.000 | 0.975 |
| libarchive | deflate-last | 1 | 39992 → 39720 | 1.100 | 0.956 | 1.000 | 1.003 |
| libarchive | deflate-last | 2 | 39992 → 39584 | 0.992 | 1.005 | 0.994 | 0.973 |
| libarchive | raw-directory | 1 | 39992 → 39720 | 0.944 | 1.346 | 0.997 | 0.986 |
| libarchive | raw-directory | 2 | 39992 → 39584 | 0.920 | 1.259 | 1.001 | 0.973 |

Typical savings were only 0.7–1.4% of derived charge. Warm DEFLATE and raw peer timings were noisy, with examples slower; first-request allocations barely changed. Do not select either design for ordinary small entries. MA963 gives the same mechanisms a separate large-entry stress, where the theoretical index difference is much larger.
