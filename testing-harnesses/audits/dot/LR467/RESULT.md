# LR467: 32 KiB blocks do not transfer as a signed-read default

The independent holdout uses real curl and jq release source
bytes, three existing pack encodings, and authorized local
loopback HTTP with test-only signing credentials. With engine
caches reset between rounds but OS cache left warm, all 6,912
HTTP responses had the expected status and exact bytes. Deep
verification and actual encoded record counts passed on each mode.

| Range-heavy case | DEFLATE → 32 KiB p50 | DEFLATE → 32 KiB p95 | Pack bytes premium |
|---|---:|---:|---:|
| curl | 201.9 → 181.2 µs | 563.6 → 599.1 µs | +6.4% |
| jq | 184.2 → 188.0 µs | 623.0 → 640.4 µs | +8.0% |

Curl's median improvement did not carry to its tail; jq gained
neither. 32 KiB won only two of six tail pairs in each lane.
Whole GET controls were mixed, rather than showing the clear
full-span regression seen in the isolated engine test. Both
results are useful: the frame option saves work inside some
4 KiB engine reads, but that alone does not justify changing
codec choice for signed workloads. No default or format change.
