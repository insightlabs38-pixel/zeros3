# MA534: compare front-coded namespace keys in place

Exact tested candidate `1dd220e0e33ee35e21eb3289e2358c3e1891a3bc21620ffddb24e11cbf7fd2ea` above MA519. Does not reconstruct each key into a scratch buffer on point lookup. The scanned previous key is known smaller than the target. Compare the non-inherited suffix only when necessary; a mismatch inherited from that previous row is already ordered. Keep the current restart binary search, wire, page validation, iteration and borrowed payload contract unchanged. Related in-block LCP work: [Ferragina et al., §3.1](https://iris.santannapisa.it/retrieve/edebb23f-7d04-4229-ac6f-65f9c7a0b8fc/Two-level%20massive%20string%20dictionaries.pdf).

26,103 exact native page-level lookups against old reconstruction and an independent map oracle: each key plus nearby prefixes and misses, and stress-only large common prefix. Current native namespace, checkpoint/history/multipart, laziness and signed LIST tests passed. Producer guard passed. The first test harness compile used a helper accepting only `*testing.T` from a benchmark using `testing.TB`; fixed in the harness only.

| Real/stress key set | Median old/candidate ns per cached-page lookup | Allocated B/op |
| --- | ---: | ---: |
| Lua 5.4.9 paths | 264.1 → 126.7 | 0 → 0 |
| curl 8.21 paths | 591.3 → 311.3 | 0 → 0 |
| Synthetic long prefix prepended to curl | 3,200 → 1,193 | 325 → 0 |

Same executable, five repetitions, true CRC-built pages; mixed hits/misses and order as in the harness. Those are isolated cached-page measurements, **not** end-to-end latency or cross-machine. Candidate faster than the fastest old replicate in these three panels; confirmation on reopened store with unchanged-binary alias is [MA538](../MA538/PLAN.md). Keep scope-only until then. Logs decode with `base64 -d FILE | gzip -d`.
