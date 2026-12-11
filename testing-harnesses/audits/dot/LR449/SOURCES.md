# LR449 reading notes, before the ZeroS3 test result

- [WaRP, October 2026 manuscript](https://arxiv.org/html/2610.29689v1),
  §3–4 plan after index probe, with a bound on request count and a latency
  surrogate that models overlapping requests; §6.2 separates cost from
  QPS, including cross-region byte cost; §7 compares fixed gap/size rules
  and charges planning time. ZeroS3's warm/shared state is different:
  manifest read-ahead competes with demand and a stalled active GET can
  cause other work to take ownership. The sorted bundle page spans let
  us bound added bytes offline without importing the runtime planner.
  Their fully parallel limit minimizes the largest request, not total
  transferred bytes; an offline minimum-byte frontier cannot predict p95.
- [RemoteANN, October 2026 manuscript](https://arxiv.org/html/2610.25172v1),
  §3.2.2–3.2.3: physical layout improves what can be merged before read
  time. Their fixed maximum-span DP minimizes request count and then
  bytes; the read stage also trims unneeded vectors. A ZeroS3
  addition should not increase bundle cross-root ownership or rely on
  approximate skipping. First exploit existing immutable byte identity.
- [AITurbo, FAST 2026](https://www.usenix.org/system/files/fast26-hao.pdf),
  §3–4: a grouped API exposes cross-worker duplicate I/O for dedup.
  ZeroS3's pending-page ownership already combines simultaneous requests
  for the same page. Treat group scheduling as a possible GET-count
  improvement, not another identical-byte dedup layer.
- [Polars engineering account](https://pola.rs/posts/fast-object-store-reads/):
  fragmented Parquet reads motivated adaptive splitting and concurrency.
  This supports an independent head-of-line and fixed-request-delay
  replay; a GET-count reduction alone cannot establish first-byte wins.
