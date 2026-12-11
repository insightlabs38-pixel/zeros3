# MA1538: native delivery visibility with the existing fill callback

Actual Go ranged GET client under a locally paced signed-request mock.
One 32 MiB bulk transfer and 60 small requests share the endpoint;
a separate 60-small-only trace is control. Identical successful
payloads and total bytes in every accounting mode. Captured client
events use the existing verified fill callbacks with 64 KiB slices.
Server writes grouped into 250 ms bins are the local reference,
not independent WAN wire measurements.

| Mixed accounting mode | Pulses | Median absolute window error | p95 |
|---|---:|---:|---:|
| Request completion only | 61 | 100% | 100% |
| 256 KiB then nonempty request tail | 188 | 1.3% | 2.6% |
| 1 MiB then nonempty request tail | 92 | 2.6% | 12.0% |

All modes account for exactly 35,471,360 B mixed and 1,916,928 B
small-only. Small-only windows agree in this run. Measure the
wire-body reader next, since production can use a single output
slice for wide ranges. Neither this nor the paired scheduler results
justify changing prefetch or bandwidth policy.
