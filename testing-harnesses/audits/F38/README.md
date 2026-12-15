# F38: database and columnar representation architecture

Engine pin research/next fd67455d9 (DF103_COMPLETE). Spec frozen in FROZEN.md (commit deabd9dd8) before any held-out
corpus existed. Labels: **measured** (engine runs, exact-checked), **simulated** (lab encoder over the engine's own
components, sha256 oracle), **modelled** (arithmetic only). Every engine run passed verify-deep and byte-exact reads.

**Verdict.** The structured encoders already expose the right identity: decompressed SST and Parquet components
are far more compressible than the files (d-sst: new components under solid xz 2.1 MB vs whole-file solid xz 8.75 MB).
The bytes are lost after that, to per-component deflate with no long reach (solid xz of the same new components is
0.12-0.43x of what the engine stores for them, held-out; the gain needs 8-64 MiB of reach, raw/dev-novel-long-probe.tsv).
The common mechanism worth porting to DF112/113 is a store-wide long-range exact match layer below the format
(arm L): content-defined anchors, verified copies, depth cap 4, no all-pairs. A ready patch fixes reads and a real race.

## Results (held-out unless marked dev; MB = 10^6 bytes)
| family | default phys | strong phys | solid xz (ref) | new comps: per-comp deflate -> L | read fan-in (L) |
|---|---|---|---|---|---|
| h-sq-gen (SQLite, 8K pages, WITHOUT ROWID) | 10.44 | 5.90 | 2.20 | 23.06 -> 11.52 (0.50x) | 7.4 bases |
| h-sq-auth (mendeleev elements.db) | 1.52 | 1.52 | 0.87 | 2.27 -> 2.15 (0.94x) | 2.3 |
| h-sst (RocksDB zstd, restart 8) | 19.92 | 11.88 | 18.16 | 8.39 -> 5.05 (0.60x) + 16.1 recipes | 2.8 |
| h-pq-polars (polars, snappy) | 8.90 | 3.45 | 5.79 | 6.14 -> 3.35 (0.55x) | 4.0 |
| h-rand (control) | 12.64 | 12.64 | 12.58 | no components, no copies | - |

- H2 coder loss dominates: **pass 4/4** (simulated). H3 long-range identity at most 0.85x: **pass 3/4** (h-sq-auth 0.94x
  fails), oracle exact, fan-in at most 7.4, control untouched. H4 SQLite object delta beats every page arm: **pass**
  (h-sq-gen narrowly: 10.44 vs best page arm P2 10.62). H5 exactness: **pass**, every run of every arm.
- H1 read cache, **measured, dev only**: interleaved P C C P P C, pin A/A spread under 10%. SST representation reads
  0.31x p50 for 4 KiB, 0.25x for metadata ranges, 0.30x across 4 KiB boundaries, 0.64x for 64 KiB, 0.95x whole;
  physical bytes and selections unchanged (raw/ab-dev.tsv). Parquet and splice paths unchanged (ratio 0.93-1.05).
  **Not tested on held-out**: the engine applied only splice representations there, which the patch does not touch
  (h-sst and h-pq-polars ratios 0.92-0.97, about the size of the pin's A/A spread; raw/ab-held.tsv).
  The frozen digest gate proved run-specific (pin A/A differs) and was replaced post-freeze by counts and bytes.
- Real bug, measured: concurrent zstd SST replay races on the shared predefined FSE tables (lazy initInv in prev).
  TestF38PinZstdReplayRace reproduces it at the pin under -race; the patch publishes the tables complete at init.
- Selection and lifecycle, measured: under the mixed profile SST representations are built but not chosen (dev
  d-sst: archive profile picks them, 12.44 vs 13.85 MB); SQLite page representations are never chosen and lose to
  delta on bytes; offline compact leaves loose sets under 8 MiB raw (d-pq-auth strong 3.49 MB physical vs 0.86 MB
  planned). The read model prices a Parquet representation 4 KiB read at 0.74-0.78 ms; measured 16-28 ms, because a
  range read rebuilds and re-snappies whole pages (57% of CPU) and rebuilds dictionaries (18%) (raw/read-model-vs-measured.tsv).
- Construction cost, measured: strong policy writes 3.6-10.5x the logical history during optimize (h-sst 334 MB for
  31.7 MB, 93 s wall); zstd SST recipes carry about 2.5 MB of replay metadata per 5 MB file, which sinks rep9 there.

## Thin spots
- No authentic held-out Parquet history was found in time; Parquet held-out is one generated polars family.
- h-sq-auth has only 3 distinct versions of 5; dev and held-out corpora are small (3-195 MB per history).
- Arm L is a lab encoder priced by deflate; it is not wired into the engine, so its read latency, prune and retire
  behaviour are modelled from fan-in, not measured. Literals still lose 2-3x against solid xz.
- Timings come from one shared 4-core host with background jobs; only interleaved ratios are claimed.
- h-sq-gen needed a post-freeze generator fix (nested SQuAD values stored as JSON text); no rule or threshold changed.
- Fuzzing was 2 minutes (93k inputs) on the new cache path; the race check is targeted, not broad.

Files: FROZEN.md, STATE.md, IDEAS.md, code/ (lab code, build tag f38lab), patches/ (engine change plus focused tests), raw/.
