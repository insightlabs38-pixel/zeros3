# DF32 ideas and handoffs

## Measured and set aside
- H5a exact frame memo (share frame payloads between the locality variants of one candidate, keyed by position,
  program and base list): exact, but only 366 frames reused on the dev panel and no measurable CPU or wall change
  (c2 vs c1 rows in `raw/runs-dev.jsonl`). Removed; the encoder is unchanged from the incumbent.
- F18-002 one locality instead of three: cuts about a third of trial encodes but costs bytes (+0.53% on the F18
  holdout); a Q-lane rule that needs its own holdout. Not adopted.
- GOGC=100 for offline passes: 7% less CPU than the adopted policy, but 1.6 GiB RSS; kept GOGC=25.

## Remaining first-pass cost (dev panel, close engine, 1 core: ~77 CPU-s)
- Trial encodes (507, ~28 s at 1 core): frame-payload trials (DEFLATE of the program, residual and demoted
  variants) dominate. Next exact lever: cheaper rejection of a variant whose program is already larger than the
  best envelope (needs a proof that the bound is exact).
- Shortlist verification (~13 s at 1 core): base index builds are cached per base (`authIdxCache`); the matches
  themselves are the cost.
- repOpts (~10 s) and solve (~5 s) are serial; repOpts iterates a map (order is pre-existing and must be pinned
  before it can be parallelized deterministically).
- Parallel overhead: 4 workers spend ~30 CPU-s more than 1 (GC with more concurrent live buffers, memory
  bandwidth). A per-worker buffer pool could recover part of it.

## Dispositions for later batches
- DF33 (F15/F17 dictionary trial economics): dictionary trials stay off by default. Each would add a dictionary
  index build per encode and more frame-payload trials per frame, the part that is already ~60% of encode CPU. Any
  dictionary rule should be priced per trial against the DF32 1-core lane, not the 4-core one.
- DF34 (nested reconstruction pricing): `packPriceLen` / `authStagedChunkPrice` cost ~8-10 CPU-s and run serially
  in repOpts; a deterministic parallel price warm-up (H6, not attempted) is the exact lever.
- DF35 (F16 per-object metadata and caches; publication and recovery): metadata is not on the first-pass hot path
  (profile). Apply is now dominated by serial publication (fsync per record, ~5 s on the dev panel); prepared
  encodes are memory-bounded (256 MiB) and discarded on cancel. Recovery code is unchanged by DF32.
- Audit F18-006 (store-copy identity, HIGH) remains an owner decision; DF32 does not touch remote or collect code.
