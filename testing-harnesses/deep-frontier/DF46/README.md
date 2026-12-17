# DF46 · Cold compression analysis, deterministic layout and reuse

**Verdict: DF46_PARTIAL.** Two native mechanisms are adopted, with no format change.
- Maintenance now orders packs by content (`packLead`), not by content-hash IDs that change with manifest
  timestamps. Identical content now gets the same cold layout.
- A cold repack can keep a source pack's dictionary and copy that pack's LZRC records unchanged (cold carry).
On the first frozen holdout, repeat cold maintenance cost 0.164x the incumbent's CPU. Exactness and determinism
held on both holdouts. Byte and CPU rules failed as written on each, on binary and data histories (below).
Engine `zeros3.go` `d8929699…` (frozen h46b candidate `da564a43…`; renumbered comments only); DF45 `788574f6…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md)

## Phase A (`raw/phaseA`)
- Layout variance (D44-I7). The incumbent's H44-units cold store spans 3.96-4.06 MB over 7 runs. Worker
  scheduling is not the cause: two runs were bit-identical. The cause is order. Maintenance and rebalance walk
  packs by ID, and an ID covers time-bearing manifests. With the fix, the cold packs were identical in 5/5 runs.
- Cold CPU. Record LZRC coding is ~73% and DF33 dictionary selection ~20%. A repeat cold repack paid all of it again.

## Mechanism (DESIGN.md)
- A cold record depends only on its bytes, its pack's dictionary *stream* and the block size. So a replacement
  that copies the dictionary stream may copy the records.
- Each copied payload is decoded and digest-checked before staging, and publish verifies again. Anything else
  takes the old path.
- Source dictionary families of at least target/8 stay in batches of their own. Merging two families under one
  dictionary grew the minority 57%.
- The dictionary is kept outright when the family kept more than 3/5 of its source data. Otherwise DF33's trials
  decide, with the kept dictionary as a credited candidate (post-h46 revision).

## Holdouts (3 rotated reps; arms base = DF45, m1 = carry off, cand)
| rule | h46 (`raw/h46`) | h46b (`raw/h46b`, revised keep rule) |
|---|---|---|
| R1 exact reads, verify -deep at every stage | PASS | PASS |
| R2 cand cold packs identical every rep | PASS | PASS |
| R3 repeat cold maintenance CPU geomean <= 0.50, each <= 0.80 | **PASS 0.164** (ebin 0.11, tz 0.09, synth 0.45) | FAIL 0.626 (biome 0.63, cjs 1.00, synth 0.39) |
| R4 bytes after round 2: each <= 1.010, aggregate <= 1.002 | FAIL 1.0027 (ebin 1.016) | FAIL 1.0037 (biome 1.009) |
| R5 first cold CPU geomean <= 1.05 | PASS 0.937 | PASS 1.014 |
| R6 bytes after first cold: each <= 1.010 | PASS | FAIL (cjs: one 4 KiB block outside identical cold packs) |
| R7 GET p50 / R8 pack count / R9 maint CPU / R10 rebalance | PASS | PASS |

Examples, h46 median CPU of the two rounds (base -> cand): ebin 16.8 -> 1.9 s, tz 2.29 -> 0.20 s,
synth 8.65 -> 3.85 s. On h46b, biome went 43.4 -> 27.1 s at +0.93% bytes, and the m1 arm alone has the same bytes.
Why the rules failed, after the fact:
- h46 ebin: the kept dictionary was sized for three versions, of which one was left. The revised rule handles
  this (dev: 0.997x bytes).
- h46b biome: the loss is M1's layout. Each version's chunks now sit in their own pack, so the prune leaves one
  pack fully live. Fewer rewrites, but two dictionaries instead of one.
- h46b cjs: the source dictionary exceeds DF33's bound for the shrunken batch, so it re-selects (D46-I9).

## Correctness and qualification
- Behavior tests `TestDF46*`: transport, damage refusal, families, consolidation floor, guarded keep, lead order,
  deterministic layout. A real SIGKILL check covers four cuts (mid-staging, before publish, after rename, before
  source delete).
- Fast PASS (one unrelated namespace-checkpoint failure on attempt 2, not reproducible in 200 runs: LEDGER).
- Root-qualify (strict) PASS: 2273 = 2025 pass + 248 policy skip, +8 DF46 tests, no PASS->SKIP.
- Authority PASS, both lanes: hook 1916 + 237, native 109 + 11. G1 ledger exit 0 (299 tests) after a DF46 rule
  for the four new layout-exempt tests. Targeted race 23/23 (`raw/race`).
- DF45's binary deep-verifies a DF46 store with transported records. DF46 transports from DF45-written packs
  (123 records), and both binaries verify the result (`raw/oldreader.txt`).
- Static: gofmt/vet clean, standard library only, reproducible `-trimpath` build (`38adf399…`), 04e574d..HEAD
  all insightlabs38-pixel (`raw/static.txt`). Test binary `76af5e75…`, production binary `24357084…` (Q1).
- NOT RUN: fuzz (no new parser or format), full race, multi-hour lab, remote/WAN lane (no remote code changed;
  new packs offload through the unchanged path), real cloud.
- Determinism limit (D46-D9): maintenance cuts count manifest bytes, so a cut can move by one record.

## Not solved (IDEAS.md)
- First-pass LZRC parse is unchanged (D46-I1). Cheaper trials screened, not adopted (I2).
- Multi-dictionary packs would avoid the family-vs-pack-count trade (I4); threshold economics (I5).
- Manifest-independent cuts (I8); the kept-dictionary bound (I9). Successor not launched.
