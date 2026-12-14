# LR889: Exact-range hedge sharing helps concentrated overlap, not spread demand

[The Tail at Scale](https://research.google/pubs/the-tail-at-scale/)
motivates redundant work for tail latency, and
[FAST 2026 distributed task scheduling](https://www.usenix.org/system/files/fast26-ren.pdf)
separates request and background contention. This small event
model prices a different issue: several already hedge-worthy
readers awaiting the *same* page in an owning GET.

Use 16 readers per burst, DF98's two hedge slots and 16 KiB
pages, 800 seeded bursts per case, synthetic RTT/owner delay,
and no retention of a completed hedge. Request exact same,
four clustered, or disjoint pages, with simultaneous and
staggered arrivals. Count attempted page bytes, including failed
or losing attempts; latency here is solely the model clock.

| No-failure shape | Attempted bytes per burst, stock → grouped | Simulated p95 |
| --- | ---: | ---: |
| Same page, dense arrivals | 32 → 16 KiB | 249 → 116 ms |
| Same page, staggered | 64 → about 32 KiB | 224 → 113 ms |
| Disjoint pages | 32 → 32 KiB | 270 → 270 ms |

Sharing one failure also correlates the waiters' fallbacks. In
the dense case with 5% independent failures plus 2.5% burst
failures, modeled grouped p95 was 242 ms rather than 116 ms.
The same bytes reduction did not promise the same tail reduction.

No production throughput or latency inference. The model starts
after pricing decides a hedge is worthy; it does not simulate
socket contention, pricing estimates, TTL, or the cumulative
byte budget. A live implementation still needs exact-key
ownership, failure and close controls, and real same/disjoint
page witnesses. Reproduce with `python3 lr889/hedge.py`.
