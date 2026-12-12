# MA2169: Attribute whole-planner time before optimizing summaries

Add test-only phase timing to the MA2165 native optimizer holdout. Count state reconstruction for CDC, current, local and chosen global reports, candidate work, search and the forced heap telemetry collection. Compare reports with instrumentation disabled and enabled. No solve, format or reporting behavior changes.

| Fixture | Candidate phase | All state summaries | Current + local summaries individually | Forced heap GC |
| --- | ---: | ---: | ---: | ---: |
| Curl, no cache | 93.5% | 1.1% | 0.3% + 0.2% | 2.8% |
| Curl, warm cache | 65.7% | 4.0% | 1.0% + 0.8% | 11.7% |
| Zstd, no cache | 82.9% | 11.8% | 6.7% + 4.5% | 2.5% |
| Zstd, warm cache | 45.3% | 34.3% | 12.4% + 19.6% | 10.3% |

Wall shares are medians from instrumented runs, may overlap other report phases, and need not sum exactly. Every observed current/local pair has identical selected vector and objective, while the chosen global selection differs in the tested workload. Preserve the exact state report when testing reuse; the incidence in this small corpus does not establish it across other plans. Do not remove heap-size telemetry or change plan choices on this measurement.
