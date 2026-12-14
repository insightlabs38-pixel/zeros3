# F32: structured representation and exact compression frontier

**Verdict: F32_COMPLETE (research).** The strong structured forms find large exact savings (held-out, after compaction: Go
tgz 2.5x, Parquet 2.2x, zip wheel 1.8x smaller than default; plan 3x on tgz and sdist), but the store does not get them online:
optimize writes its outputs as loose files that only an offline `compact` packs, small stores never seal the segment
holding the dead originals, and two read paths cost seconds where the plan says milliseconds. Patches are research-only.

Pin `research/next` 690e79c4d (DF89+DF90 complete), go1.27.5, one shared 4-vCPU guest. Labels: **measured** = engine run
(`raw/runs/*.txt`, one run per cell unless noted); **code-read**; **post-hoc** = after the freeze, kept apart. perf-book
c880e397 ch. 2; Lepton (arXiv 1704.06192); ZipLLM (arXiv 2505.06252v3); F29 and F31 READMEs. Not read: RFC 7932/8878,
the Parquet and SQLite specs (the engine's parsers were used as is); usenix.org was unreachable from this guest.

## Method
Rules, arms and hypotheses frozen in `code/FROZEN.md` (commit 6142bb65d) before any held-out byte was fetched; two
amendments before the held-out queue started (32 range reads on c-wheel; arm A6/H7). Dev: 8 families + random control.
Held-out: npm eslint tgz, pip sdist, lefthook tgz and its Go ELF, uv wheels, tiny-BERT checkpoints (safetensors + .bin),
SQuAD Parquet, GSM8K SQLite, control. Harness `code/zeros3_f32lab_test.go.txt` (tag f32lab): put versions, optimize,
online maintenance (s1), offline compact (s2), 64 seeded 4 KiB ranges per version cold and warm, whole reads, deep verify,
`repSourceObserver` read amplification. External references by `code/ext32.py` (zstd-19, 256 KiB frames, xz -9e, solid).

## Held-out storage (MB, phys excl. plan cache; s1 online / s2 compacted; `raw/runs`, `raw/ext.heldout.txt`)
| family | default s1 | strong s1 / s2 | strong+M1 s1 | plan | xz solid | per-object xz |
|---|---|---|---|---|---|---|
| tgz | 2.56 | 6.80 / 6.80 | 4.12 | 0.83 | 2.21 | 2.52 |
| sdist | 5.13 | 6.26 / 6.26 | 3.23 | 1.74 | 4.74 | 5.05 |
| Go tgz | 22.04 | 17.45 / 8.72 | 8.73 | 9.10 | 21.38 | 21.90 |
| Go ELF | 8.23 | 12.41 / 7.37 | 7.41 | 7.64 | 6.25 | 16.57 |
| wheel | 64.16 | 69.41 / 36.34 | 36.34 | 38.73 | 63.26 | 63.88 |
| model | 51.33 | 51.25 / 50.84 | 50.84 | 49.68 | 46.94 | 81.01 |
| Parquet | 40.86 | 42.76 / 18.80 | 26.59 (M1b: 18.81) | 18.84 | 37.40 | 38.92 |
| SQLite | 0.68 | 0.65 / 0.65 | 0.65 | 0.60 | 0.32 | 1.23 |
Control 12.64 MB in every arm. Structured forms beat solid xz where it cannot see inside containers (gzip, zip, Parquet
pages); solid xz still wins on SQLite (2x), the model pair (1.08x) and Go ELF (1.19x).

## Where the online gap comes from (measured, then traced)
1. **Optimize outputs stay loose.** Three writers use `newCASBatch` (loose, uncompressed): canonical stream chunks
   (`canonMaterialize`), delta envelope pieces (`writeBlob`), splice components (`repStageMem`). Online maintenance never
   packs loose chunks; `compact` does, but defers totals under 8 MiB (tgz, sdist s2 = s1). F29 saw envelopes loose.
2. **Small stores keep dead originals.** Objects under 1 MiB land in the active segment, which seals only at 32 MiB (8 MiB
   at clean close); its dead units are never reclaimed. c-tgz strong+M1: segment 2.53 MB of 4.12; with
   `ZEROS3_SMALL_OBJECT_STORAGE=off` 1.60 MB, i.e. 0.79 MB + plan cache, the plan's 0.83 (`raw/diag.ctgz-segment.txt`,
   post-hoc). This is F29's small-store seal tail, here hiding a 3-5x structured saving.
3. **Plan cache** is reported apart but real: Go ELF strong 15.9 MB beside a 7.4 MB store; SQLite 0.55 beside 0.65.

## Access (warm 4 KiB p50, measured; plan cold-4K estimate in brackets)
- gzip reps (tgz, sdist, Go tgz): 12.8-14.6 ms vs 1-5 us default; 4.75-9.0 replay units and 360-510 KB plaintext per
  4 KiB read [plan 20-25 ms, 0.5-1.1 MB decoded: consistent]. Dev profile: predictor `repIRwindow.search` 52% of CPU.
- **zip (wheel): 6.1 s per 4 KiB, p99 18 s, whole 2.2 MB/s [plan 16 ms].** Code-read: `zipWrite` replays a deflated
  member from its start and clips; zip members carry no seek units. A 380x mispricing the planner accepts.
- **model default (kind 8): 70 ms and 16.3 MB stored read per 4 KiB**: ranges reconstruct the whole object although the
  exact `repMDReadModelRange` exists (used for XOR bases only). Parquet splice 17.5 ms; Go ELF 1.0 ms; SQLite 27-36 us.

## Mechanisms (native, off by default; `patches/`)
- **M1** `ZEROS3_AUTH_PACKED_OUTPUTS=1`: `authOutSink` streams the canonical and envelope writers into the ingest
  pack sink with adaptive DEFLATE records (same publication, mpin and GC protocol; tail under the flush minimum stays
  loose). **M1b** (post-hoc) adds `repStageMem`. **M2** `ZEROS3_MODEL_RANGES=1`: served model ranges go to
  `repMDReadModelRange`; **M2c** (post-hoc) limits that to served ranges of at most 1 MiB, because whole reads arrive as
  read windows and fell to 53.7 MB/s (from 125.8) under M2 as frozen.

## Frozen hypotheses (`code/score32.py`; every threshold as frozen)
- **H1** online gap >= 30% where strong applies: pass Go tgz 2.00x, Go ELF 1.68x, wheel 1.91x, Parquet 2.28x; **fail**
  tgz, sdist (compact deferred: no s2 to close the gap), model 1.01x, SQLite 1.00x.
- **H2** M1: A2 s1 <= 1.10x A1 s2 holds on 7 of 8, **fails Parquet 1.41x** (third writer; M1b post-hoc 1.001x);
  A2 <= 1.01x A1 s1 holds on all; A3 within 2% of A0 holds on 8, **fails Go ELF 0.955x** (default deltas packed too).
- **H3** exactness: every whole and range read exact and deep verify ok in every held-out run, post-hoc ones too. **Pass.**
- **H4** same decisions by authority digest: **not decidable.** The A/A repeat of Go tgz A2 gives identical bytes and forms
  but another digest (records carry per-run fields), so the frozen metric fails even between identical arms. Post-hoc
  evidence: plan bytes and forms equal A1 vs A2 on every family; `TestF32PackedOutputsSameDecisions` compares Applied,
  Planned.Bytes and forms.
- **H5** A2 warm p50 <= 1.25x A1: pass on all (0.75-1.09x).
- **H6** explicit headers (existing DF10/11 knob, arm A4): pass on the three gzip families: units 0.22-0.31x, p50
  0.30-0.43x, bytes +0.0 to +1.3%; n/a elsewhere (no gzip reps).
- **H7** model ranges: pass: p50 70.3 ms -> 0.39 ms (0.006x), stored per read 16.3 MB -> 271 KB (0.017x), s1 equal.
  Post-hoc M2c: 0.38 ms, whole reads 115.7 MB/s (d-model 126.0 vs 140.6), within the ~15% A/A whole-read spread.
- A/A (Go tgz A2 twice): bytes identical; warm p50 14.3/13.5 ms, p99 47.6/41.2 ms, whole 8.7/10.0 MB/s.

## Tests (research-only: fast, combined and authority lanes were not run)
- Final tree (pin + M1 + M1b + M2 + M2c, `patches/f32-research-final.patch`): affected set
  `^Test(AuthorityZN7|RepZ4Model|FB15|Model|ZN7|F32|P8|B6|B7|B8|B9|B10|C17|DF29|DF30|DF85)`, GOMAXPROCS=4, PASS with
  switches off and with both on (`raw/tests/final5.{off,on}.txt`). Earlier trees: M1 off/on, M1+M2 on (`raw/tests`).
- F32 tests: same decisions, damage (flipped and truncated new packs fail closed), lifecycle, sink abort, model range
  boundaries and damage, splice with the switch on; `FuzzF32AuthOutSink` 90 s / 312 execs only.
- `TestB9OnlineMaintenance` failed once at GOMAXPROCS=1; it is a baseline race: pin 35/100, M1+M2 tree 30/100 failures at
  one CPU, 0/10 each at four (`raw/tests/b9flake.txt`). The splice test does not isolate M1b (its fixtures stay under
  the flush minimum, `raw/tests/posthoc.discriminate.txt`); the c-parquet/d-parquet runs measure it.

## Adoption order (for DF owners)
1. Seal small stores on age or idle (F29's lead): the largest held-out realization loss (tgz 4.12 vs 0.83 MB).
2. M1+M1b as the default writer for optimize outputs; then retire the loose writer (fence: older builds read packs).
3. Seek units for zip members (reuse the gzip unit index format) and price zip replay honestly before admitting rep14.
4. Explicit headers for served gzip reps: 57-70% lower 4 KiB latency for <= 1.3% bytes; the plan's choice, not a knob.
5. M2+M2c for served model ranges. 6. Count the plan cache in the objective (Go ELF: 2x the store).
Not pursued: new per-format codecs; the gaps above are writer, seal and seek plumbing, not entropy.

## Disclosures
- Held-out data was fetched once into the wrong directory (no DATA argument) after the freeze; removed and refetched.
- The d-wheel strong dev run was killed after 46 min of range reads (amendment 1). Dev external references cover
  Go ELF, Go tgz and model only (`raw/ext.dev.partial.txt`); the rest were cut short to keep runs serial.
- A6 and the A/A repeat first ran overlapped with a stray second waiter; both were discarded and rerun serially.
- The M1+M2 regression (`final.*`) ran beside the held-out queue (GOMAXPROCS=1, nice 19); `final5.*` ran alone. Lab
  binaries carry an env-gated loose trace (`F32_LOOSE_TRACE`, off in scored runs). Timings are single runs.
