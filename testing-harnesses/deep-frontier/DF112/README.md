# DF112: database page/block representations (SQLite, SST)

Baseline research/next aad58753 (DF110/DF111 integrated). Recovered after the first owner stopped on a usage limit
(ac723dad); the recovery restored its unpushed arm-L output and finished the native component question (C).
Labels: **measured** (engine, exact reads + verify -deep), **simulated** (lab encoder), **modelled** (planner).

## Engine changes (all measured, dev d-* / held-out h-*, generated edit schedules on authentic values; code/gen112.py)
- **F38 race fix**: predefined zstd FSE tables are published with their dense inverse built at init; concurrent
  SST/Parquet replays raced on the lazy initInv (race-baseline.txt reproduces it at the baseline).
- **Parsed SST recipe in the read cache** (`repDerivedOf`, `repSCsstParsed`): the recipe was parsed and validated
  twice per range read (~1 ms, 56% of a 4 KiB read of a 6 MB table). It is now parsed, validated and indexed once
  per representation digest (immutable; retained bytes charged; failures never cached), with binary-search
  block/group positioning; members are fetched by recipe index (`sstMember`), still length- and sha256-checked
  by `repReadObject` on every read. SST rep 4 KiB warm p50 0.19-0.30x, 64 KiB 0.54-0.61x, whole 0.93-0.96x
  (ab-sst-*-dev.tsv, interleaved); SQLite and delta paths unchanged within noise (sparse-ab-dev-sq.tsv).
- **Served-stream pieces sized by the request** (`startRepStream` size): a 4 KiB range no longer allocates and
  clears a 256 KiB piece (~10% of its CPU).
- **Revisited delta frames stay compiled** in a served read (`keepCompiled`, same 8 MiB per-body budget): a delta
  over two delta bases (SST compaction history) decoded base frames 2-8 times; v0 501->191 frame decodes,
  1.30->0.55 CPU-s (delta-probe-sst-full.tsv).
- **SST read repricing** (`rgReplaySST`, `rgSSTMemberWholeUS`): cold whole reads of a 6 MB rep measure 108-134 ms
  (cold-sst.tsv) where the model charged ~690 ms (2,000 members at the B6 per-record cost). Default plan d-sst-full
  13.55 -> 12.03 MB with rep-sst selected; SQLite dev/held-out default plans unchanged (costmap.tsv).

## Component layer (C): arm L versus the native architecture (native-*.tsv, heldout-rep9-forced.tsv)
Arm L (F38 lab: verified long-range copies between components, long-arm-l.tsv) is **simulated** payload only:
d-sst-full 0.861 (depth 1) / 0.725 (depth 4, 7.6 transitive bases), d-sst-ckpt .948/.910, d-sq-upd .545/.383.
The native counterpart already exists: kind-16 deep canonical splice stores an SST's blocks over one decoded body D,
and D is an ordinary XD-delta body against earlier versions (depth-bounded, existing closure, retirement, proof).
Measured end to end (s3 compacted / s2 online, alloc without plan cache):
| family | incumbent default | strong (splice over delta) | arm L bound (modelled) |
|---|---|---|---|
| d-sst-full (snappy) | 12.04 MB, 4K 175 us, whole 93 ms | 8.79 / 8.79 MB, 4K 762 us, whole 86 ms | ~9.9 MB at depth 4 |
| d-sst-ckpt (snappy) | 11.17 MB, 4K 20 us | 8.41 / 17.97 MB, 4K 294 us | ~10.3 MB at depth 4 |
| h-sst-univ (lz4, held-out) | 9.44 MB, 4K 10 us | 7.81 / 17.15 MB, 4K 696 us | - |
| d-sq-upd (SQLite) | 8.15 MB delta (archive 7.61) | - | depth 1: 8.26 MB payload alone |
Splice-over-delta beats arm L's best storage bound with no new dependency class, so no component-copy layer was
built: arm L at depth 1 loses to object delta on SQLite, and its depth-4 gain needs ~9.4 random component fetches
per component (whole read of a 27 MB db ~0.27-1.4 s at the measured 27 us/member vs 85-91 ms delta). The limits
that remain are the splice path's read cost (4K 0.3-0.8 ms vs 0.01-0.2 ms) and construction (optimize 3-7x CPU,
20-30x writes), which is why it stays an opt-in policy, and an online gap: under strong, pinned originals stay as
loose uncompressed chunks until offline compact (s2 17-18 MB vs s3 8 MB; physical tier policy, not SST).
- **zstd SST**: recipes are 1.6-1.8 MB per 4.4 MB table (zstd replay ~800 B/block) and the Z4 A3 admission bound
  (512 frames, 4 MiB) refuses every real RocksDB zstd table, so the default stores object deltas (22.26 MB,
  d-sst-zfull). With the bound raised (lab build) rep-sst is chosen: 16.22 MB but whole reads 1.19 s (10.8 ms),
  4 KiB 1.4 ms (26 us), optimize CPU 10x; the model priced that whole read at 122 ms. Bound kept and annotated.
- **Held-out rep9**: no held-out family selects rep9. Forced (deltas withheld, hard codecs) on h-sst-univ it saves
  1.5% (8.37 vs 8.50 MB) at ~7x the modelled 4 KiB cost: universal-compaction outputs share no records across
  versions, so the planner is right. h-sst-zckpt (partitioned filters) is unsupported by the SST parser.

## Interface for DF113 and integration
- `repDerivedOf[T](c, build) (T, error)`: one immutable value per representation digest in the store read cache;
  `build` returns (value, retained bytes, error); errors are not cached; a different cached type rebuilds; values
  larger than a quarter of the cache are not kept. Parquet parsed recipes should use it, not another cache.
- `startRepStream(src, size, produce)` gained the request size. `rgReplayCost` index 8 is `rgReplaySST`; new
  replay kinds append after it. The read table key binds `rgSSTMemberWholeUS`; regenerate `rgProducerSource`
  and the source/test maps after merging.

Tests: zeros3_df112_test.go (race fix, indexed recipe ranges and cache charge/eviction, piece sizing, revisited
frames, pricing). Prior owner on ac723dad: focused set 230 s, targeted race 14.5 s, lifecycle selection 17.2 s,
all pass. Lab code (build tag df112lab, outside discovery): code/*.go.txt; corpora: code/gen112.py, fetch112.py.
