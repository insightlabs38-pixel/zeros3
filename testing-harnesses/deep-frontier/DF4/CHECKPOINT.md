# DF4 checkpoint

Status OPEN. The initial development arm tests short-lived reuse over the
existing DF3 native heterogeneous plan and the DF2 active-flight prototype.
The optimizer published three relative GF7 targets for the libevent fixture.
The confirmation families in the preregistration remain untouched.

## First development observations

At eight clients, all five arms completed the signed exact checks and final
verification. This arm has 112 requests per phase, including 56 whole reads
and 14 each for 4 KiB, 64 KiB, HEAD and PUT. Tail estimates are descriptive.

| Arm | Stable CPU (ms) | Distinct plus maintenance CPU (ms) | Stable whole p95 (ms) |
| --- | ---: | ---: | ---: |
| ordinary | 1389 | 1087 | 74.7 |
| active share | 520 | 1229 | 33.7 |
| LRU | 228 | 464 | 31.5 |
| two-hit | 207 | 519 | 30.7 |
| replay-price admission | 228 | 706 | 32.7 |

Maintenance returned successfully in each distinct phase. The replay-price arm
reused 52 of 56 whole reads in the stable phase. Its extra retention during
the burst came with more CPU than LRU. It needs a trace with enough evidence to
separate admission decisions from burst and maintenance timing.

## Continuation

- Exercise all four concurrency levels and track more per-class tail samples.
- Test pinning, revision retirement, producer cancellation and bypass accounting.
- Add a longer hot-to-cold trace with balanced keys across classes, and report
  each policy's whole-read and unrelated-request costs.
- Price native direct conversion and actual offline optimizer staging separately
  from runtime cache policy. Calibrate the sampled hindsight oracle.
- Commit the frozen confirmation procedure before running the pinned inputs.
- Keep the completion decision open until the preregistration gates are met.
