# DF43 · Scale-proportional operation and resource management

**Verdict: (pending qualification).** Two scale paths are now proportional: the optimizer's planning
index work, and the collector's protected-set construction. The planner indexes each base once per block, not
once per target, and its decoded-source budget follows object size. The protected roots are k-way merged.
Both are exact (identical records and identical protected sets). All eight frozen holdout rules pass. Routine
maintenance still rescans the whole store on every pass. That is measured here and not changed (D43-I5/I6).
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

## Correctness and qualification
(pending)
