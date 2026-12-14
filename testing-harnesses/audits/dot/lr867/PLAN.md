# LR867 · Scrub range-partition frontier, not just fewer GETs

WaRP (October 2026 preprint) separates summed service and largest
request under bounded parallelism. AITurbo (FAST 2026) exposes grouped
intent for more than just per-call coalescing. Declarative IO (OSDI 2026)
keeps maintenance coverage and deadlines explicit. None tests ZeroS3 or
certifies suppressing physical proof. Carry forward the MA3165 crossover:
an extra byte can be cheap at high request latency, but a long grouped
request can worsen makespan by serializing useful service.

First replay exact range costs on bundle layouts; compare plain reads,
MA3147's existing greedy trial and a partition frontier. Require complete
coverage, never merge across object/generation, keep the 4 MiB span cap
and existing 16 KiB individual gap / 1% overfetch limits. Consider stable
and shifting service, separate initial local fixture from synthetic
layout families. Model only until actual signed native validation.
Include a model with shared bandwidth, not just independent two-worker
streams. Hold if the frontier has no clear improvement over fixed greedy
under the same constraints. Actual work, scheduling, transport
authentication, body checking and memory bounds remain separate gates.
