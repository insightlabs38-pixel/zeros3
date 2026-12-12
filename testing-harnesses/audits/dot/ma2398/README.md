# MA2398: price the retained anchor layout at the admission transition

MA2394 tests stock and exact compact resident slots at 24 and 96 MiB. Those endpoints can miss a cliff. Reuse the same pinned tested engine, deterministic workload histories and worker without changing format, sampling, index order or compression policy. Sweep 28/32/36/40/44 MiB on both histories, alternate A/B order, and independently repeat cells where index/plan decisions change. Authority hash, applied count, readback and deep verification must agree. If no cells change, body CPU is descriptive only: do not select a more complex layout on charged bytes alone.


## Result

Forty-four fresh optimize runs passed with exact authority hashes, all three applies, surviving reads and deep verification. Compaction changed deterministic index retention at 28 and 36 MiB for generated history and 28/36/40/44 MiB for zstd-source. Repeat those cells three times; the other cells are single pairs and their timings are descriptive only.

At 36 MiB zstd-source, index builds fell 6→4, paired process CPU fell 21.7%, and total Go allocation fell 18.8%. Paired sampled peak RSS rose 3.1%; the cache could keep additional usable indexes within the configured cap. At 28 MiB zstd-source, builds fell 7→6, CPU fell 17.0%, and RSS rose 2.2%. The generated 36 MiB lane also cut two builds (5→3) but CPU improved only 1.0%, a reminder that not all re-indexing dominates the pass. At 40/44 MiB only zstd-source changed, 4→3 builds with 12–13% less total allocation and modest sampled CPU gains.

Keep stock layout as the current default. An adaptive candidate should not force narrower loads under unconstrained budgets (MA2394 observed a 3–6% paired CPU penalty at 96 MiB); test using the compact layout only when it changes admission or a useful eviction. No durability or storage-format change is needed.
