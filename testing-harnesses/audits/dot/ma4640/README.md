# MA4640: signed parity range coalescing under equal-worker pacing

All arms used eight helper workers, one shared aggregate transfer gate,
and a fixed nominal delay per request. Each reconstructs the same 12
native proof intervals and independently authenticates every output.
Ordinary and race agree on GETs, fetched bytes and outputs. Timing is
deliberately shaped signed loopback, not measured WAN performance.

Ordinary median of three paired rounds (milliseconds):

| Shape and 12 ms profile | Separate | Touching only | One broad window |
|---|---:|---:|---:|
| Cohort, 128 MiB/s | 164.8 | 47.5 | 24.9 |
| Cohort, 8 MiB/s | 203.9 | 169.6 | 169.7 |
| Scatter, 128 MiB/s | 165.3 | 167.6 | 77.9 |
| Scatter, 8 MiB/s | 202.8 | 201.2 | 1,020.3 |

On cohort, touching-only cuts 96→24 GETs at the same 1,310,208
helper bytes; the broad window needs 8 GETs and +256 bytes. The broad
scatter window also needs 8 GETs but reads 8,388,352 rather than
1,309,184 bytes. Its high-bandwidth win reversed in all three
low-bandwidth pairs, normal and race. Near-delayed results are in the
receipt; broad scatter loses even at 128 MiB/s with 1 ms nominal delay.

Keep a byte ceiling, not a GET-only rule. No blanket bridge default
or persistent repair is proposed. Reproduce the exact paired tables
with `python3 summarize.py`.
