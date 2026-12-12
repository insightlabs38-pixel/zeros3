# F29: storage and computation frontier research

Verdict: F29_COMPLETE (research). One exact compute patch ran through `AuthorityOptimize` (research-only, not production-ready); three
representation levers ran through real engine options; the rest is modeled and labeled so. Gaps are listed at the end.

Pin: research/next 4074ce8cc838 (zeros3.go 151,478 lines), go1.27.5, one 4-core host. Branch audit/f29-storage-frontier from
audit/df-f7-f14. Predecessor F28 (07e4b7d70). perf-book c880e397 (ch. 2, 8-11, 13). Papers read for method: MFDedup (FAST'21),
MeGA (ATC'22), LoopDelta (TOS'25), XLL (NSDI'26), ZipLLM/BitX (NSDI'26). Frozen rules: `code/FROZEN.md`, commit effc12aa0, before
any confirmation family existed. Labels: MEASURED = engine run; MODELED = exact byte counts from external codecs, no engine code.

## 1. Where bytes go (MEASURED, 15 dev families x default/deep x unsealed/sealed, `raw/sum-all*.txt`)
- Physical vs solid xz after optimize+maint: jquery 4.35x, coll 2.42x, wheelbin 1.62x, esbuild 1.37x, u-sqlite 4.25x, u-ext4
  2.54x, u-blk 11.6x (generator duplicates pool files inside one image). Roots (pins + CDC records) are the largest part:
  jquery 776K vs 153K solid, coll 2064K vs 1127K, u-sqlite 2633K vs 685K.
- Codec is a small part (`raw/codec-dev.txt`, `raw/ctx-dev.txt`): hot records are per-record DEFLATE; per-record xz is only
  1.14x smaller on u-sqlite. Cold-tier LZRC already halves pins (u-sqlite 2.62 -> 1.22 MB + 177K dictionary).
- Small-store tail: a store whose active segment never reaches segMinSealBytes (8 MiB) stays raw and never reclaims:
  lodash 34.8x solid, pyreq 19.3x, cratesrc 16.1x, gomod 13.2x. Seal floor 64 KiB (lab knob): 4.4x, 5.2x, 3.8x, 4.2x.
- Dead after prune/delete under MaxLivePercent 50: jquery 38%, wheelbin 24%, coll 23% of physical stay unreclaimed.
  MaxLivePercent 90 (public option): s4 -38% jquery, -22% coll, -24% wheelbin, -33% u-blk, -23% u-repeat, at +0.9 to
  +12.3 MB maintenance writes (1.9-3.1x the bytes freed): the copy cost lifetime-aware placement would avoid.
- Metadata per version: journal 130-270 B, ZMF4 manifest 150-230 B. Authority bodies: one 4 KiB file per record (jquery 15K
  data in 288K). Delta envelopes stay loose files (337K in 479K). Plan-cache 0.8-11.8 MB, often larger than the store.
- Search regret (MEASURED, `OptimizePolicy.Oracle`, `raw/oracle-dev.txt`): planned objective within 0.1% of exhaustive on 6 small
  stores. The gap is discovery and representation, not the solver.

## 2. Work (MEASURED, pprof `raw/pprof-top.txt`)
- Optimize CPU: d-esbuild 53 s for 66 MB (trial encodes 30%, matching 25%, LZRC trials 11%); u-blk 40 s, 3.2 GB read for 503 MB:
  SHA-256 19% and windowed index builds 31%, both from rebuilding the same base per pair.
- Single-base index reuse already exists (authIdxCache); warmPass and trial passes both match (DF83's area, not touched).
- Patch `patches/f29-reuse.patch`: memoize windowed indexes by (base SHA-256, size, params) and decoded sources within one
  optimize. Same binary, env toggle, A/A + ABABAB (`raw/ab-*.txt`). Authority digest identical in all 77 runs, verify -deep ok.
  - u-blk: CPU median 42.4 -> 25.6 s (ratio 0.604, A/A 0.42 s), wall 28.3 -> 16.8 s, RSS 1750 -> 4071 MiB.
  - c-blk (untouched): CPU 29.1 -> 16.5 s (ratio 0.567, A/A 0.19 s), wall 18.4 -> 10.6 s, RSS 1777 -> 2373 MiB.
  - Bounded (2 indexes, 2 runs each): u-blk ratio about 0.73 at 2.78 GB RSS; with a 96 MiB source cap about 0.76 at 2.1 GB.
  - No change on 9 other families (objects <= 32 MiB never take the windowed path).
  - Focused tests (5 windowed tests) pass with the patch off, on and bounded. No other lanes ran, so it stays research-only.

## 3. Representations
- Record context (MODELED, H3 REJECTED): per-80K-record vs whole-object zstd is 3-14x on generated images but 1.0-1.19x on
  real files (fastglob, picomatch, anyhow, oxlint): 4 of 9 confirmation cases reach 1.5x, the rule needed 5.
- Granularity (MODELED, `raw/gran-dev.txt`, CDC + DEFLATE + 92 B/chunk + 8 B/ref): 4K vs 64K average cuts u-ext4 8.6 -> 5.5 MB,
  u-sqlite 26.5 -> 18.0, u-blk 36.5 -> 11.0; flat on real files (coll best at 16K, esbuild flat). Metadata at 4K: 1.1-1.2 MB per
  500 MB.
- Extent-local update (MODELED, H5 PARTLY REJECTED): changed 4K extents per version are 0.8% (blk), 1.3-1.9% (ext4), 25-29% (sqlite), 96%
  (ins). A plain zstd patch of changed extents (the frozen H5 form) vs engine delta: c-blk 399K vs 591K, c-sqlite 2163K vs
  1010K (2.1x, fails the 1.5x rule), c-ins 1428K vs 76K. Matched against the previous version (variant added after the freeze): c-blk 16K vs 591K, c-sqlite 353K vs
  1010K, c-ext4 54K vs 33K, c-ins 359K vs 76K (shifting edits need CDC). The codec differs (zstd-19 long vs engine), so the
  byte win is an upper bound. The structural win is work: match 1-25% of bytes instead of whole objects.
- Cross-object priming (MODELED, `raw/prime-*.txt`): coll objects >= 4 KiB compress 2.53 -> 1.41 MB with the most similar other
  file as prefix (solid 1.21 for all). The engine applied 16 deltas: MinObject 4096 drops 812 of 1168 objects, and roundMeta
  prices each delta at a 4 KiB block unless record groups are on.
- Record groups (MEASURED, ZEROS3_RECORD_GROUPS=1, sealed, `raw/sum-rg.txt`): s2 -15% cratesrc, -16% gomod, -14% lodash, -12%
  pyreq, -17% jquery, -5% coll; s4 lodash 655 -> 389K. Warm read p99 no worse (jquery 56 -> 31 us).

## 4. Confirmation (untouched families, frozen rules)
- Gap to solid xz after optimize+maint (`raw/sum-c.txt`): oxlint 1.84x, ext4 3.61x, sqlite 5.34x, repeat 2.82x, ins 16.6x,
  blk 64.5x (generated duplicates); unsealed fastglob 16.4x, picomatch 21.2x, anyhow 25.5x (sealed: 6.6x, 7.3x, 7.4x).
- H1 reuse: HELD on c-blk; identical digests on c-ext4, c-sqlite, c-oxlint with no speedup (path not taken), as on dev.
- H2 seal floor: HELD. s4 fastglob 393 -> 163K, picomatch 512 -> 73K, anyhow 1302 -> 163K; p99 20/32/42 us vs 26/61/38.
- H5 extent: frozen form holds on c-blk and c-ins, fails on c-sqlite; only the post-freeze base-matched variant beats the engine.
- H3 record context: REJECTED (above). H4 dead >= 15% in two stores under strict defaults: REJECTED (c-repeat 25% only;
  fastglob 30% only once sealed).

## 5. Ranked outcomes
Reusable general algorithms (object, file and block):
1. Lifetime-aware placement plus a policy live threshold. Space -22 to -38% after removal is shown; zero-copy segregation is not built.
2. Extent-local update for file and block writes (positional patch of written extents, CDC delta for object PUTs and shifts).
3. Exact windowed index and source reuse for objects > 32 MiB: -40% CPU, identical output, memory must be bounded.
4. Small-store seal on age as well as size: 2.4-8x on stores below 8 MiB.
Narrower but worthwhile: record groups for small-file stores (5-17%); cross-object pairing below and across keys; hot LZRC for
rarely read roots; 4-16K chunking for disk and file images only.
Rejected: bigger records or chained record context as a general lever (H3); fixed-block-only representation (shifts 4.7x worse);
global 4K CDC for all data (metadata, no gain on real files); more solver work (oracle gap < 0.1%).

## 6. Inputs to F28 policy and choices for F30
- Policy inputs: object size class (windowed > 32 MiB), store size (< 8 MiB means seal floor), write interface (extent vs whole
  PUT), removal pattern (prune/delete rate drives MaxLivePercent and placement), share of objects < 4 KiB (record groups).
- F30: one physical layer of CDC records + delta/extent patch records + grouped bodies. Choices: (a) block/file writes carry extent
  lists into the planner; (b) image-class objects use 16K average chunking; (c) packs segregated by expected lifetime; (d) seal by
  age; (e) memoize base indexes per optimize under a memory budget. Complexity: (a) is the largest (read overlay, chain bound).

## Gaps
- Extent update, lifetime placement, cross-object pairing and the XLL-style journal/manifest merge are modeled or measured via
  knobs only; none is implemented in the engine. No deep-policy confirmation. A/B is 3 pairs on one host.
- Deviations from the freeze: extent.py's base-matched variant, prime.py's size bands and the bounded cache mode were added
  after it; confirmation A/B used a rebuild that also carries the bounded mode (mode 3 code unchanged).
- The patch was tested with 5 focused windowed tests only; fast, combined regression and authority lanes were not run.

Layout: `code/` lab harness (`zeros3_f29lab_test.go.txt`, build tag f29lab), generators, fetchers, models; `raw/` summaries, A/B,
receipts.tar.xz; `patches/` the research patch against the pin.
