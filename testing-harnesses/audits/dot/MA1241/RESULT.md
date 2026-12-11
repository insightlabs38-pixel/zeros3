# MA1241: sized-only foreground-tail signal did not repeat

**Outcome: preserve MA1236 as a memory port candidate, not a latency or default claim.** Replayed MA1238's exact physical mix, foreground archive, and delay with the qualified MA1236 implementation instrumented to choose clipped slabs or stock-equivalent slabs. Two identical stock-equivalent arms (A/A) and one clipped arm per triple. Seven interleaved triples at each delay, 1,470 exact pack scans and 1,344 exact signed range replies, no charge/admission change. Idle pool retention was not measured.

| Delay | Stock median peak live slabs | Clipped median peak live slabs | Clipped/stock paired peer-p95 median (range) | Stock A/A paired median (range) |
|---|---:|---:|---:|---:|
| None | 64 MiB | 25.5 MiB | 1.014× (0.622–1.383×) | 0.771× (0.690–1.713×) |
| 3 ms | 64 MiB | 20.5 MiB | 0.908× (0.104–1.093×) | 0.982× (0.114–1.195×) |

The clipped patch reduced peak measured slab capacity in every pair. The 3 ms foreground penalty seen in the smaller MA1238 sized-only screening did not reproduce; neither p95 nor scan elapsed established a speed gain relative to A/A noise. One stock delay sample had a large host-side timing outlier, retained in both pair comparisons. Total returned origin bytes varied slightly with prefetch scheduling, signed output stayed exact. Actual-size charging is a different candidate and was not enabled in these trials.
