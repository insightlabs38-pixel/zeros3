# LR579: existing remote span behavior under an impossible cache admission

Pinned DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Test-only cache-fit guard replay against the stock remote LZRC implementation with its native verified read index. A ZeroS3 server and its network simulator run locally (2 ms/100 Mbit/s), disk cache off, normal remote memory page cache on, fresh read caches per arm. No external backend was touched.

All 640 signed 4 KiB responses exact across four alternating pairs, two budgets, and four bursts. Selected medians per 10-request burst:

| Cache/burst | GETs stock → guard | GET bytes | Handler ms |
|---|---:|---:|---:|
| 1 MiB cold | 10 → 10 | 311,296 → 311,296 | 76.13 → 87.84 |
| 1 MiB first repeat | 3 → 0 | 65,536 → 0 | 24.74 → 6.98 |
| 1 MiB final repeat | 0 → 0 | 0 → 0 | 8.46 → 7.30 |
| 8 MiB first repeat | 3 → 3 | 65,536 → 65,536 | 25.21 → 25.41 |
| 8 MiB final repeat | 0 → 0 | 0 → 0 | 0.073 → 0.133 |

The tight-cache first-repeat GET/byte difference held in all four pairs. Both arms read the same remote data up front, when no content has a repeat sighting; timings then were noisier. The roomy decoded cache still warms normally. This does not establish real cloud latency or make a claim for all remote codecs or WAN links. It supports keeping the guard in the existing authenticated remote path rather than treating doubled local file calls as doubled remote requests.

Apply `test-only.patch`, copy the test to the root of the pinned package, and run `go test -short -v -count=1 -run '^TestLR579RemoteCapacityGuard$'` on Linux. Standard upstream fixture support is used.
