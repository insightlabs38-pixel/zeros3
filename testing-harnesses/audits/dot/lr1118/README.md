# LR1118: moving fallbacks off a batch worker is not always faster

[ParaSync (FAST '26)](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)
uses streaming matching and separates work that need not stall behind
an all-or-nothing exchange. For the ZeroS3 laboratory batch, an absent
or oversized row still needs a point lookup. One design lets a batch
worker own the fallbacks; another releases that worker and queues
fallbacks separately. Neither can publish a row without its digest,
UUID and later durability checks.

With 384 model jobs, four fixed workers, 32 per batch, one authentic
large-row size modeled after MA4572 and varying absence layouts, both
scheduling policies preserve every outcome. At 30 ms fixed per-request
cost and clustered misses, modeled terminal time is 990 ms holding
the worker vs 780 ms releasing it. At 1 ms, the same geometry reverses:
99 ms held vs 114 ms released because the large fallback starts later.
This is a finite-worker service model with independent per-worker
bandwidth, not measured WAN or shared bottleneck throughput. The next
native question is whether queue release helps only when fallback
pressure and request latency dominate; MA4584 first calibrates a fair
equal-worker baseline. Do not infer a queue default from the model.
