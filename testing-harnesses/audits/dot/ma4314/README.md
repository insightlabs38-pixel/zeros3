# MA4314: narrower LIST locality probe leaves a blind spot

Three arms: scratch-only, full-window batching, and first two
windows plus a last-window probe if neither had a verified run.
Signed XML, modification times, cached manifest non-admission
and descriptor release were exact in 288 ordinary and 48 race
cells, including explicit late/middle-band and no-hit controls.

| Cold manifest cache | Scratch only | Full probe | Guard |
|---|---:|---:|---:|
| Dense | 3.111 ms | 2.050 | 1.992 |
| Spread | 3.450 ms | 2.659 | 2.236 |
| Gappy | 3.551 ms | 3.914 | 3.629 |
| Late band | 3.700 ms | 3.732 | 3.511 |
| Middle band | 3.884 ms | 3.695 | 3.556 |

Medians of six rotated four-page process-CPU arms, not device-cold
or network latency. The guard sees half the late-band batched
objects (256 vs 512) and none of the middle-band ones. Warm spread
takes 3.032 ms guarded vs 2.270 ms full, even with equal read
coverage; do not assume the CPU discrepancy is reading fewer
objects. Gappy cold remains worse than scratch-only, with no run
or allocation win. No broad default. MA4318 tests actual public
source tree file bytes/order before considering any promotion.
