# DF43 · Scale-proportional operation and resource management

**Verdict: DF43_PARTIAL.** Two scale paths are now proportional: the optimizer's planning
index work, and the collector's protected-set construction. The planner indexes each base once per block, not
once per target, and its decoded-source budget follows object size. The protected roots are k-way merged.
Both are exact (identical records and identical protected sets). All eight frozen holdout rules pass. Routine
maintenance still rescans the whole store on every pass. That is measured here and not changed (D43-I5/I6), and it
is why this is PARTIAL. Engine `zeros3.go` `5f0c4694…`; DF42 `018bfc88…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md)

## What repeated (Phase A, DF42 engine; `raw/phaseA`)
- Integrated DF39 workload, 127 MB logical. The optimizer took 75% of wall time. Index insertion was 55% of CPU,
  and index tables were 3.5 GB of 6.0 GB allocated.
- 250 index builds for 104 bases. Target-major planning rebuilds a family's bases for each target. Even Belady
  replacement at the same cache size needs 267 misses.
- The peak live heap of 350 MB came from fixed per-subsystem budgets: decoded sources 160 MiB, index 48 MiB,
  chunks 32 MiB. RSS is about 2x live.
- A no-op online maintenance pass is a full reachability scan: ~3.5 µs and ~2.4 KB per object, 60k objects
  ≈ 0.25 s and 142 MiB. 1%/10% changed passes cost the same.
- Protected-set merge of three 10^6-entry roots: 2.4-2.7 s, 725 MiB allocated.

## Engine changes (`zeros3.go`; standard library only; no format, fence or policy change)
1. **Base-major trials** (`warmVerify`, `memOptsPar`). For each base of a 64 MiB block of targets, the planner
   builds one private index into a recycled table. It matches every predicted (target, locality) trial, then
   releases the table. Table bytes in use are admitted against 64 MiB, whatever the core count. A job with all its
   programs builds no index.
2. **Proportional source budget.** The planner's decoded-source cache gets four of the largest in-memory objects,
   within [48, 160] MiB (the migrator's rule). It was fixed at 160 MiB.
3. **Protected-set merge.** The DF38 validator now streams entries. The collector keeps (ID, size) runs per kind
   and heap-merges them. Every root is still read, digest-checked, bound and fully validated before any set exists.

## Frozen holdout h43 (fresh seeds; 3 interleaved repetitions; `raw/h43-rules.txt`)
| rule | result |
|---|---|
| R1 exactness (outcome digests, deep verify, merge vs DF38 path) | PASS: all 36 runs, 10/10 merge rows exact |
| R2 optimize wall (geomean <= 0.85, each <= 1.00) | PASS 0.741 (0.713-0.765) |
| R3 CPU user+sys (<= 0.92, each <= 1.00) | PASS 0.808 (max 0.838) |
| R4 peak RSS (<= 0.95, each <= 1.05) | PASS 0.853 (max 0.952) |
| R5 other phases (<= 1.05) | PASS 1.033 |
| R6 one core / R7 GOMEMLIMIT=400MiB | PASS: optimize 0.690, RSS 0.858 / CPU 0.676, RSS 0.959 |
| R8 merge time / alloc (<= 0.50) | PASS 0.223 / 0.256; E5 3x10^6: 0.208 / 0.316 |

Examples (median, incumbent -> candidate): seed 4304 (scale 2) optimize 14.5 -> 10.8 s, CPU 32.8 -> 26.1 s,
RSS 1055 -> 849 MiB. Under a 400 MiB soft limit, CPU 21.4 -> 14.5 s at equal RSS. Merging 3 x 10^6 roots:
2.4 s / 725 MiB -> 0.47 s / 229 MiB.

## Correctness and qualification (final engine 5f0c4694, test binary 083fc8a5…)
- **Defect found by qualification, fixed.** Root-qualify run 1 failed `TestDF32ParallelCancel`. A canceled pass
  panicked in the new warmVerify merge: a base worker that returned early left no trial slice. This was a DF43
  defect; it is fixed, and regression `TestDF43BaseMajorCanceled` kills its mutant. The holdout candidate
  differs from the final engine only by this guard and two test-only atomic counters (LEDGER).
- `fast` PASS. Root-qualify (strict, full) PASS: 2252 = 2004 pass + 248 policy skips. +8 DF43 tests; no
  PASS->SKIP. One `removed` acknowledgement covers a DF43 test renamed after authority run 1, whose
  chunk-removal premise cannot hold under the hook. Costs and `baseline-normal.tsv` were refreshed.
- Authority PASS, both lanes. Retire-all 1895 pass, 237 skip; native 109 pass, 11 skip; G1 ledger PASS
  (294 exempt, 36 invariants).
  - One `prior-failure` acknowledgement covers FB03, DF42's acknowledged hook-only flake: 3/12 on DF42 and 4/12
    on DF43 in isolation. It passed on resume.
  - FB10 failed once in authority run 1 (`raw/authority-run1`). It is load-sensitive and engine-independent:
    hook lane under 8-way load, 2/160 on DF42 and 2/160 on DF43 (`raw/flakes`; DF37 listed it).
- Targeted race (t1run, DF43/DF28/DF32/DF38/DF24 plan cache, batched index, fuzz seeds): 47 pass, 5 skip,
  0 failing. Fuzz `FuzzDF43ProtectedDecode` (builder vs DF38 decoder): 318k execs, 30 s. Mutants 6/6 killed.
- Static: gofmt and vet (root and harness) clean, source maps PASS, standard library only, `CGO_ENABLED=0
  -trimpath` reproducible (`afbd35fd…`). cc44a306..HEAD: all commits by insightlabs38-pixel, no trailers.
- No persistent format, fence, journal or policy change; compatibility lanes are therefore not applicable.
- NOT RUN: full race, multi-hour lab, real cloud, real-HTTP collect at 10^6 entries (the merge is unit- and
  lab-measured; DF38 collect tests exercise it end to end at small scale), process kills (no durable state
  changed).

## Audits
Dot is active (LR67/LR70 at `042eca27`) with no CRITICAL finding, and its patches remain held.
- Overlaps with changed code: MA59-001 (MEDIUM, memOptsPar failed-target caching) is unchanged by DF43. The index
  cache research (LR35/LR38/LR41/MA59-006) is recorded in IDEAS D43-I9/I10.
- Duet `audit/df-f7-f14` F21 closed. The F8-001 and F14-001 gate tests pass in root-qualify and authority.

## Next
Proportional maintenance: a quiet-pass gate first (D43-I5), then an incremental mark (I6). Also base-major trials
for long rankings (I4) and encode-phase index reuse (I7). DF44: codec scratch and shared CPU/RSS/IO budgets.
DF43's table admission is a first byte-weighted scratch budget. Successor not launched.
