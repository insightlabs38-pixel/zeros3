# DF69/70 remote I/O and planning study

Exact read-only baseline `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
All actual remote experiments used a local loopback fixture; no public
bucket actions or default policy changes.

- **Pure planning:** [MA1183](../MA1183/RESULT.md) and independently
  qualified [MA1184](../MA1184/RESULT.md) remove legacy binary/hex/binary
  round-trip. [MA1185](../MA1185/RESULT.md) separately removes the same
  conversion inside an observer, with ordered exact root-scope checks.
  [MA1191](../MA1191/RESULT.md) passed native signed/read/reopen and race checks, standalone and incremental.
- **Sparse cache versus recall:** [LR444](../LR444/RESULT.md) prices
  verified placement traffic under changing hot objects. [LR446](../LR446/RESULT.md)
  finds essentially equal full-stream bytes when both stable bodies fit;
  sparse cache remains cheaper on partial reads.
- **Admission:** [LR447](../LR447/RESULT.md) reproduces persisted peer
  loss after oversize scans. [MA1189](../MA1189/RESULT.md) attributes it to
  speculative inserts and preserves those peers under a test threshold.
  [MA1192](../MA1192/RESULT.md) shows that rejecting all oversized prefetch trades a protected peer for 442,368 extra prefix bytes.
  [MA1194](../MA1194/RESULT.md) keeps split head/tail revisits warm but can still evict the peer.
  [MA1196](../MA1196/RESULT.md) isolates the next-slot eviction trigger and passes the serial headroom trial.
  [MA1198](../MA1198/RESULT.md) establishes that headroom alone fails with concurrent scans; the locked experimental guard avoids active-scan evictions but has nondeterministic reuse allocation. No default change.
- **Literature transfer:** [LR448](../LR448/RESULT.md) measures GETs, wire bytes and persistent slot writes separately and distinguishes admission from prediction.

- **Persistent disk frame:** [MA1197](../MA1197/RESULT.md) removes nearly all isolated slot writer allocations; [MA1203](../MA1203/RESULT.md) confirms about 20% paired-median allocation savings in cold signed fills, unchanged origin/writes. [MA1204](../MA1204/RESULT.md) separately reuses failed disk-probe scratch without borrowing successful data. Both are independent of admission policy.
- **Concurrent admission:** [MA1201](../MA1201/RESULT.md) half-spare slot choice improves tails, but neither locked head/tail version passes held-out interiors. No default.
- **Bundle scheduling:** [MA1199](../MA1199/RESULT.md) observes independent planner groups on one physical remote object. [MA1202](../MA1202/RESULT.md) coalesces only matching aligned page ranges with exact wire bytes; [LR449](../LR449/RESULT.md) finds little further headroom for adding gap bytes. [MA1205](../MA1205/RESULT.md) proves a fixed-delay width-2 completion gain but does not generalize to width 8 or partial reads. Exact cold whole-only budget guard still under test.

- **Qualified independently:** [MA1208](../MA1208/RESULT.md) fixed frame and [MA1213](../MA1213/RESULT.md) whole-only same-object page union, exact reapplication plus scoped normal/race and both Linux builds; [MA1210](../MA1210/RESULT.md) explains low-memory fallback. No cache admission changes.
- **Remote stub index depth:** [MA1211](../MA1211/RESULT.md) blocked table/dictionary direct output (17–20% allocation); [MA1217](../MA1217/RESULT.md) exact raw scratch (48% on 3 official archives); preserve separate candidates. [MA1212](../MA1212/RESULT.md) compact immutable index rows, and [MA1214](../MA1214/RESULT.md) allocation-free blocked span offsets, both isolated gains still separate from signed mixed-cache impact.
- **Hold non-default:** [MA1206](../MA1206/RESULT.md) actual versus preemptive check, [MA1207](../MA1207/RESULT.md) repeated striped vs head/tail admission restores some interior reuse at prefix/tail expense. No storage or priority behavior shipped.

- **Qualified read-index pieces:** [MA1215](../MA1215/RESULT.md) compressed table and dictionary direct output; [MA1222](../MA1222/RESULT.md) exact-sized raw scratch. Each verified separately and rebuilt for both Linux targets. [MA1216](../MA1216/RESULT.md) reuses failed persisted-page read storage independently of the write frame. [MA1219](../MA1219/RESULT.md) exercises overlapping reads on the exact whole-object scheduling patch.
- **Cache and planner economics:** [MA1218](../MA1218/RESULT.md) and [LR450](../LR450/RESULT.md) show wide-row fuller charging can cause cache churn and compact offsets can restore hits without format changes; keep charging separate. [MA1220](../MA1220/RESULT.md) last-two LRU kernel needs signed locality attribution. [MA1221](../MA1221/RESULT.md) holds pure blocked-span projection: its isolated allocations did not meaningfully carry to mixed signed work.
- **Recall and future upload:** [MA1223](../MA1223/RESULT.md) tests serial raw recall proof memory, with exact packs and no origin-byte change. [LR451](../LR451/RESULT.md) proves immutable reader-at partition geometry with bounded scratch; no shared transport implementation or default change.
