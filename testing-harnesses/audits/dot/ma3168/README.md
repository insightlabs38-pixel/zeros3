# MA3168 · Two existing GETs did not make a useful grouping gate

75 signed shaped-delay scrub passes matched the verified pack and record
counts without extra probes. The candidate samples the first two required
reads, then allows 4 MiB groups on a 15 ms response-header estimate. It
waits for both physical proofs, so the apparent threshold and startup
barrier cannot be separated in the selection result.

| Injected delay | Grouped trials | Candidate / stock | Same path / stock |
|---|---:|---:|---:|
| Stable 2 ms | 0/5 | 1.110× | 0.986× |
| Stable 12 ms | 0/5 | 1.033× | 0.933× |
| Stable 40 ms | 5/5 | 1.119× | 0.998× |
| 2→40 ms | 1/5 | 1.118× | 0.998× |
| 40→2 ms | 5/5 | 1.554× | 1.007× |

Grouping took 9 instead of 12 GETs (+3,308 bytes), not the no-pilot
12→7 opportunity. It was slower even at stable 40 ms on these paired
runs. The fast→slow trial enabled grouping once despite the injected
first-two delay being only 2 ms; the observed header time is a service
measurement, not an independent network RTT. In the reverse shift it
stayed grouped despite the regime changing. Reject this gate; a future
candidate must avoid the barrier and preserve the real proof and
foreground constraints. No default or provider claim. [Raw pairs](raw/paired.json).
