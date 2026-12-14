# DF96 reading notes (what was used, and why it did or did not change the design)

- **TinyLFU** (Einziger, Friedman, Manes, arXiv 1512.00727; full text read). Admission is separate from replacement: a
  newcomer enters only if its estimated frequency beats the victim's. Freshness comes from a reset (halve all counters after
  W samples, W about 10x the cache size). A Bloom-filter doorkeeper absorbs one-hit items. W-TinyLFU puts a small LRU window
  (about 1%) in front of an SLRU main space so bursts can build frequency. Item size and miss cost are not part of the
  policy. ZeroS3's chunk cache already has the essential parts: a direct-mapped doorkeeper (admit on the 2nd sighting), CLOCK
  replacement, and an adaptive admission throttle driven by hits per admission. The measured problem was not admission
  quality. It was *who* is admitted: background readers' sightings count as demand. TinyLFU's frequency sketch cannot tell a
  re-read by the optimizer from a re-read by a client, so a better generic estimator would not fix it. The fix is
  classifying requests at the source (a demand/speculative split, as in the brief).
- **ARC** (Megiddo and Modha; FAST'03 paper read, IEEE Computer 2004 summary). T1/T2 recency/frequency lists with B1/B2
  ghost lists of evicted keys, and a target p adapted by ghost hits; scan resistance because one-time pages never leave T1.
  Uniform page size is assumed. The B9 window cache and xd program cache already use SLRU plus ghost FIFOs. No trace here
  showed a recency/frequency phase shift that ghost adaptation would win: the foreground working set fit in the cache (hit
  rate 0.90 alone). The interference was a one-pass stream from the optimizer, which a 2nd-sighting door does *not* resist,
  because the optimizer genuinely re-reads (planning-source misses re-load whole objects).
- **perf-book** ch. 8 (dynamic memory allocation: demand paging, arenas and pools, "recompute instead of cache" under
  bandwidth pressure) and ch. 13 (memory contention). These motivated (a) counting allocation churn, not only retained
  bytes, under GOMEMLIMIT, where the GC cycle count is set by allocation rate times live heap, which led to C2; and (b) the
  DF84 re-fault observation (pool memory returned at pass end is paid again as minor faults).
- **Go memory limit** (runtime/debug.SetMemoryLimit doc, GC guide): a soft limit. When live heap exceeds it, the GC runs
  near-continuously, capped by the 50% GC CPU limiter. The measured 384 MiB cases (gccpu 46-63 s of 129-165 s) are exactly
  that regime. Shrinking caches cannot help once the pass's non-cache working set exceeds the limit.
- **cgroup v1/v2 memory.stat** (kernel docs): v1 `rss`/`cache` and v2 `anon`/`file` split anonymous memory from page cache.
  PSI counts reclaim stalls of both, so F31's PSI-driven shrink reacted to page-cache reclaim. DF96 adds no PSI or cgroup
  signal. Its only pressure-related change removes duplicate anonymous bytes, so nothing new needs a cross-kernel study.
