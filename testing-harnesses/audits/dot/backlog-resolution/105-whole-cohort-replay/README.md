# DF134-I2: verify once for simultaneous canonical whole reads

Independent owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. The earlier unit 093 measured repeated signed whole reads and post-priming cache behavior. This follow-through uses three actual historical ZeroS3 source gzip bodies, native canonical optimizer placement, close/reopen, and exact deep verification. Every reader returns exact entire original bytes and SHA-256. The experiment compares native uncached readers, existing native span-cache readers using a fresh 64MiB cache per cohort, and a test-only bounded full-result cohort. The cohort shares only a single verified output per pinned manifest during the experiment, uses at most 2 MiB per root, and never publishes cache content to later requests.

## Native measurement

| Cold arriving readers | Uncached native CPU | Existing span-cache CPU | Verified cohort CPU | Cohort full-result wall |
|---|---:|---:|---:|---:|
| 1, same object | 553 ms | 500 ms | 516 ms | 284 ms |
| 2, same object | 1,940 ms | 1,126 ms | 508 ms | 286 ms |
| 4, same object | 2,194 ms | 2,102 ms | 865 ms | 630 ms |
| 2, different objects | 1,052 ms | 2,067 ms | 1,072 ms | 538 ms |
| 4, three different objects | 3,439 ms | 3,093 ms | 1,664 ms | 848 ms |

The raw receipt label physical_producers means actual calls into the native whole reader (not an independent counter of internal codec replays). In the cohort it is 1/1/1 for the same-root groups and 2/3 for different-root groups. Cold cache counters in these one-arrival groups show no retained span hits. Earlier repeated-query work remains the appropriate evidence for a warmed cache.

The full-result barrier delays the first available bytes substantially for one reader (native ~100 ms, cohort 284 ms), and four same-root readers have mean availability ~629 ms vs direct ~412 ms. Two simultaneously arriving same-root readers save considerable CPU, but first-result timing is delayed relative to an independently streamable prefix. Measurements are an owned, controlled direct-reader experiment, not signed HTTP throughput or a production demand trace. They include some shared host variation (note the differing mixed control); do not infer exact latency or throughput improvements universally.

An explicit cancellation barrier lets one waiter independently cancel before the producer runs, while a remaining waiter gets the identical complete verified output. The producer is independent of either waiter in that test. No native abandonment or server shutdown state is modified.

## Disposition

Held as an architectural research candidate, not a native patch. Sharing only a fully checked in-flight result reduces duplicate work without replacing content identity or promising a persistent stale-proof cache, but sacrifices streaming. An actual design needs admission driven by simultaneous observed demand, a global outstanding-byte budget, cancellation of the last waiter, safe per-request lifetime and immutable publication generation binding, and checked behavior under retirement or close. Streaming fan-out with bounded slow-consumer buffering needs a separate prototype with each existing proof boundary held unchanged. A fallback to ordinary reader must remain possible. The experiment is the next measured decision point rather than an automatic production policy.

Reproduce with Go 1.27 and earlier corpus acquisition from units 047/093, set ZEROS3_FAN105_ROOT to the corpus root and run TestBacklogFan105 with both test files. No engine, cumulative patch or public protocol change.
