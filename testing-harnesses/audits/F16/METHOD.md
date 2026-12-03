# F16 method

## Stages actually completed
1. **Gap analysis** (RECONCILIATION.md): engine cost map by layer at the pin, small-object stores after
   gc + repack-compress + compact + gc, then the production cold move (`tier rebalance`).
2. **Prototype** OT-1 (ARCHITECTURES.md §2): persisted formats, WAL, runs, blobs, manifest/CURRENT, flush,
   full-merge compaction with retention and exact reclaim, reopen, verify. Tests: reference model (8 seeds x 900
   random operations with flush/compact/reopen/cut), process cuts at 6 publication/compaction boundaries
   (72 cases), damage refusal (value block, direct record, meta block without older-version fallback, run tail,
   missing run, blob record, manifest, missing CURRENT, WAL tail and mid-log damage).
3. **Matched comparison** on the dev panel (F15 pins: npmA 2,489 files, jsonA 567, ts-js 4 versions, rnd 4 MiB)
   at the same codec and read granularity: OT-1 `flate-perobj` produces exactly the engine's DEFLATE payload bytes
   (jsonA 1,056,593 = engine chunk bytes), so the store difference is metadata alone.
4. **Decomposition matrix**: codec (raw, DEFLATE, LZRC), value block (per object, 4/16/64 KiB), run dictionary.
5. **Scale**: synthetic 200,000 objects (~1 KB text-like, `f16Synth` seed 16) for metadata, open and heap.
6. **Frozen holdout** (HOLDOUT.md, committed before the fetch): H-npm, H-json, H-ver; supplementary H-json2
   added before any holdout measurement (deviation D1). Acceptance C1-C5 evaluated by `code/sumholdout.py`.
7. **Churn and concurrency**: 20,000 objects, overwrite half, delete a quarter, maintenance keeping history,
   then prune to the newest version and reclaim; 1 and 16 writers; engine and OT-1.
8. **Post-holdout** (disclosed; no frozen result changes): OT-1b direct records, history archive (KeepLog)
   cost, SQLite control, churn with history kept.
9. **Record**: the engine's own CDC and delta (def-archive) lanes on H-ver with F15's unchanged harness.
10. **10^6 synthetic objects** (`code/run_scale1m.sh`): engine v1 with maintenance vs OT-1b DEFLATE direct records
    and OT-1 16 KiB blocks. It exposed a reconciliation error (the engine's paged namespace, RECONCILIATION.md).

Not done: remote placement (A3 screened only), a signed-HTTP path (all timings are substrate level, Go API
calls in one process), power-loss testing (process cuts only), incremental compaction, delta in the blob layer,
an engine patch for the compatible step (modeled only), a 10^6-object run on real data, open-time profiling.

## Workloads and metrics
- Stores are built through the engine's Go API (`PutObject`, test helpers) and OT-1's API in the same process
  and order: one key per file, versioned families oldest first under one key.
- Engine maintenance: `gcCollect`, `repackStore` (compress + recompress, target pack size), `compactStore`,
  `gcCollect`; cold: `code/cold_rebalance.sh` (production `tier init/policy set/rebalance`, plan cache removed
  before measuring because it is disposable; F15/DF28 report it separately).
- OT-1 maintenance: `Compact` (full merge; retention all versions unless stated).
- Allocation: sum of `st_blocks*512` over the store directory (apparent size also recorded).
- Reads after maintenance in a fresh open: open time, heap delta after GC, HEAD of every key, 2,000 absent HEADs,
  GET of every key with SHA-256 check, LIST in pages of 1,000, Verify. Engine cold stores: `TestF16Measure`.
- PUT write bytes: `/proc/self/io` write_bytes (page-granular device writes of this process); fsyncs counted
  by OT-1; the engine's are not instrumented.
- `ZEROS3_CHUNK_CACHE_MIB=0` for engine reads; OT-1 value cache 0 unless stated.

## Host and noise
4 vCPU Xeon 2.3 GHz, 15 GiB, shared cloud container, overlay disk; Go 1.27.0 (repository pin). Timings are
single samples. Runs were sequential, with one disclosed exception: the 200K `lzrc-perobj-dict` OT-1 run
(raw/ot-scale.jsonl) overlapped one test-binary build and a 2,000-object churn trial, so its put/maintenance
times are perturbed (its bytes are not). Latency differences below ~1.5x are within the host's noise for this
report; byte counts are deterministic for a given input and code.

## Fairness rules applied
- Same input bytes, keys and order; same codec implementations (OT-1 calls the engine's DEFLATE settings,
  LZRC encoder/decoder and pack-dictionary trainer, so a payload difference is a layout difference).
- The engine's journal keeps every mutation forever; OT-1 deletes flushed WALs by default. The history archive
  (`KeepLog`) cost is measured separately and charged where the comparison needs it (F16-004).
- The engine's optional binary lane (J2, binary journal, binary manifests) and the cold tier are compared, not
  only the default lane.
- Missing contracts of OT-1 are listed (ARCHITECTURES.md, DECISIONS.md maturity matrix); no claim of
  deployable superiority is made.
