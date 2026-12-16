# MA4496: signed paced loopback reverses the coalescing decision
Pristine DF117/118, actual Vortex intervals, exact selected bytes every time. Experimental signed S3 loopback gives each request 4 or 25 ms delay and each body write a serialized 80 MiB/s byte clock. Time only the leaf phase after common exact footer, with five rotated repetitions. One, four or six leaf requests serve 4,896,372 / 1,994,720 / 68,760 bytes.

| Injected delay and worker bound | Fused / four / six ordinary medians | Fused / four / six race medians |
|---|---|---|
| 4 ms, 1 worker | 120 / 65 / 35 ms | 126 / 73 / 39 ms |
| 4 ms, 4 workers | 113 / 50 / 14 ms | 135 / 56 / 13 ms |
| 25 ms, 1 worker | 140 / 151 / 162 ms | 156 / 168 / 166 ms |
| 25 ms, 4 workers | 133 / 71 / 55 ms | 154 / 77 / 55 ms |

Fusion wins under serialized higher-latency requests even while transferring about 71× more leaf bytes. With four workers six requests win in both delay regimes. The middleware has timer rounding, Go CPU and queue costs; this is a deliberately controlled emulator, not WAN, S3 latency, backend prices, p95 or a policy recommendation.
