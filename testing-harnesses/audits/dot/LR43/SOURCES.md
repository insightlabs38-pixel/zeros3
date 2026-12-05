# LR43 primary sources and transfer decisions

All eleven full texts were accessible in the cloud browser (nine PDFs and two
HTML articles, receipt in raw/browser-access.tsv). Methods below distinguish
direct experiments, analogies, and directions deliberately not imported.

- [HARE, FAST 2026](https://www.usenix.org/system/files/fast26-ye.pdf), §§3–4:
  resource demand depends jointly on allocation and whether a request hits;
  balance contributing resources rather than optimizing hit ratio in isolation.
  Native tests separately collect body bytes, calls, wall ns, resident bytes
  and full output decoded. No claim that an end-to-end allocator was reproduced.
- [Understanding cache cost, HotNets 2025](https://conferences.sigcomm.org/hotnets/2025/papers/hotnets25-final80.pdf),
  §4: count the resources spent *serving* from a cache, not only miss savings.
  Calibrate hit checksum and copy time as nonzero, and don't price hit time as IO.
- [S4-FIFO, OSDI 2026](https://www.usenix.org/system/files/osdi26-xia.pdf), §§4–5:
  frequency thresholds and separation of quickly evicted versus protected
  entries are tunable; burst-correlated hit count is not necessarily long-run
  reuse. We vary admission only and test two-touch bursts; no replacement-policy
  transplant, nor does counting four accesses solve burst classification.
- [Linear Elastic Caching via Ski Rental, CIDR 2025](https://www.vldb.org/cidrdb/papers/2025/p22-kumar.pdf),
  §§4–7: estimate breakeven online; capacity couples decisions. Their rent is
  the cost of *keeping* an entry, unlike our cumulative savings on direct reads
  relative to hits. We test the reversed amortization analogy, not the theorem.
- [CacheSack, ATC 2022](https://www.usenix.org/system/files/atc22-yang-tzu-wei.pdf),
  design and admission experiments: traffic categories select different admission
  rules under a resource budget. Large-capacity and small-capacity admission
  winners differ. Our classes are authenticated decoder geometry, not keys' owners.
- [Caching for Dollars, arXiv 2026](https://arxiv.org/pdf/2606.20539), §§2–4
  (LR38 control, preprint): exact offline bounds are useful when costs diverge.
  Our finite-state reference has an optional bypass with a separate fill premium;
  it does not use monetary prices, flow relaxation or reproduce the cost crossover.
- [Cost-aware caching with delayed hits, NSDI 2026](https://www.usenix.org/system/files/nsdi26-keren.pdf),
  §§2–4 (LR41 control): joining an outstanding fill saves a second load but waits
  for completion. We verify loss of real joins separately from resident hit ratio
  when skip-fit removes a transient benefit. No optimal asynchronous reference.
- [Bidaw, FAST 2026](https://www.usenix.org/system/files/fast26-hu-shipeng.pdf),
  abstraction and §3: explicitly trade retrieval tiers, recomputation and
  footprint, using compute-side information. Analogous to a codec range hint,
  unlike classifying requests by generated responses or introducing a disk tier.
- [CacheCatalyst, NSDI 2026](https://www.usenix.org/system/files/nsdi26-hosseini.pdf),
  §§2–3: client cache metadata and server validation enable earlier decisions
  without extra request round trips. Negative transfer: our authenticated recipes
  are immutable, so we do not prototype web freshness or speculative prefetch.
- [CacheLink, Electronics 2026](https://www.mdpi.com/2079-9292/15/13/2751),
  §§3–5: controlled device, size and replacement lanes separated system geometry
  from policy. The transferable part is fixing capacity and read geometry between
  policies. A tiered secondary cache is out of scope.
- [Value-density-aware policy, 2026](https://link.springer.com/article/10.1007/s11265-026-02027-3),
  §2 / Eq. 4: rank with benefit and footprint rather than frequency alone.
  Its combined compression and graph score cannot be inferred from our traces;
  measure scalar units independently before considering any combined score.

Summary: focus on a cheap semantic fit test and weighted-fill regret before
considering policy complexity. Search led back to native request geometry and
separation of resident reuse from in-flight sharing, not a generic ML policy.
