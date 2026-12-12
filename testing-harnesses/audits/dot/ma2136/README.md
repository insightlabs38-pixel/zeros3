# MA2136: Intermittent appends during signed requests

On DF81 `4074ce8`, compare unchanged grouped-log refresh with the bounded-tail mode, in alternating order across seven pairs. Each arm sends 200 signed range requests to the same real curl source object. A separate store appends between requests at 0%, 1%, or 10% frequency. Instrumentation verifies 0, 2, or 20 actual dirty refreshes in the receiving store per arm, and the bounded path does not fall back. All 8,400 responses match.

| Dirty reads | Paired allocation | Paired process CPU | Paired wall | CPU wins |
|---:|---:|---:|---:|---:|
| 0% | 1.000× | 0.994× | 1.007× | 4/7 |
| 1% | 0.730× | 0.655× | 0.700× | 6/7 |
| 10% | 0.211× | 0.441× | 0.453× | 7/7 |

Ratios are medians of candidate divided by stock per pair; CPU and wall cover the test's signed request loop including its writer activity, not isolated server or client latency. No-append timings are noisy and do not establish a speedup. Use `generate.py` on a fresh pinned engine for the mode-switching test; the production change is MA2135, not this instrumentation.
