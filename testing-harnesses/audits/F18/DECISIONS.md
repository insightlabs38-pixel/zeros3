# F18 decisions and production gap

Source `48f26a3`. "Dev" and "holdout" as in HOLDOUT.md; holdout rules H-1..H-8 were frozen at 03:57Z and pushed
(3fad3c6) before the holdout was fetched. CPU is optimize CPU-s of the child process; bytes are the store's final
authoritative allocation after the full maintenance chain. Dispositions are research recommendations; nothing here
assigns implementation authority.

## Decision table

| mechanism | actual benefit (measured) | complete costs | conditions | evidence level | alternatives | disposition |
|---|---|---|---|---|---|---|
| **Soft limit follows the live heap** (F18-001, F18-I001; `patches/F18-001_adaptive_soft_limit.patch`) | Optimize CPU dev 374 -> 67.5 CPU-s, holdout 343.6 -> 63.1 (no limit 59.4); wall 129 -> 52 s, 116 -> 48 s; identical plans and bytes | Peak RSS 704 MiB vs 588 at the CLI default (holdout), below the no-limit 733; the 192 MiB flag stops being a heap target | CLI maintenance with an optimizer heap above the flag | Dev + frozen holdout H-1/H-2 PASS | `GOMEMLIMIT=off` (same CPU, +4% RSS); a larger default flag; a smaller heap (F18-I002) | **INTEGRATE_CANDIDATE** |
| **One trial locality (32)** (F18-002, F18-I003) | CPU 0.61-0.64x dev, 0.60x holdout | Bytes +1 block on dev, +0.53% on holdout (H-3 rule <= +0.5%: FAIL) | Offline optimize | Dev + holdout | Estimate-chosen locality; mixed rule | **HOLD** as a default change; **DEEPEN** the mixed rule |
| **Estimate-chosen locality per base** (F18-I006, gate `loc`) | CPU 0.71x dev, 0.80x holdout | Bytes -0.09% dev, +0.49% holdout (H-3 PASS, narrowly) | Offline optimize | Dev + holdout | Encoder-aware estimate (F18-I005) | **DEEPEN** (together with F18-I005) |
| **One cheap base per object** (F18-003: `-candidates 1`, estimate gate K=1, 2) | CPU 0.40-0.58x | Keeps 63-81% of the reduction on dev, 81-82% on holdout (H-4: < 90%, holds) | Offline optimize | Dev + holdout | Encoder-aware estimate | **REJECT** as is |
| **Encoder-aware program estimate** (F18-I005) | Not built. Today's estimate loses 4.2% of the best trial bytes per target (ts-js 14.8%) | One entropy pass over the transformed program per option | Any | Cause measured (pricing matrix) | Cheaper trial coder for ranking (F18-I012) | **DEEPEN** |
| **Extra search start on small partitions** (F18-004, F18-I008) | Not built. Search keeps a plan 3.7% worse in its own objective than a feasible one (esb-elf dev); holdout H-7: TBD-H7 | Level enumeration 3^n per partition (n <= 8) | Version families in one partition | Dev; holdout TBD | Per-partition oracle (heavy tail: > 10.5 min on ts-js) | TBD-H7DISP |
| **Newest-anchored same-key discovery** (F18-I007, hook `nextN`) | Keeps the bytes (dev 99.4% of the default's reduction; holdout TBD-H5) at 0.58x CPU (dev) | Loses cross-key bases (npm collections) | Versioned keys | Dev + holdout | Default discovery (free bases) | **HOLD** as discovery; evidence for F18-I010 |
| **Same-key candidates added to discovery** (gate `ADDNEXT=4`) | No plan change on dev (TBD-H8 holdout) | +6% CPU | Versioned keys | Dev + holdout | - | **REJECT**: the limit is the search, not the candidates |
| **Exact pairwise chain model as planner objective** (F18-005, F18-I009) | Model optimum is 1.85x worse in the engine (ts-js 5.55 vs 3.00 MB) | - | - | Dev (engine through the plan hook) | Model built on the engine's option prices | **REJECT** |
| **Plan replay** (F18-I011) | Same bytes at 0.31x CPU (dev) | Needs an earlier plan | Later passes | Dev | Plan cache (DF24/DF28) | **HOLD** |
| **Write-time reverse deltas** (F18-I010) | Not built in the engine. Model: +12-38% over the exact optimum online | PUT-path encode, re-encode on depth overflow, crash semantics | Versioned keys | Model + offline hook evidence | Store-then-optimize (today) | **DEEPEN** (research prototype) |
| **Optimizer heap reduction** (F18-I002) | Not built; three holders 143/138/165 MiB of a 520 MiB peak | Engineering in candidate generation | Heap budget enforced | Heap profile (dev) | Adaptive limit (F18-001) | **HOLD** unless `-max-memory-mib` is a hard budget |

## Serious alternatives considered
1. **Store-then-optimize vs write-time newest-anchored deltas.** Offline, newest-anchored same-key bases keep the
   default's bytes on version families (TBD-ALT). The engine's default `-order newest` already keeps each key's
   newest version in CDC, so the write-time variant would gain by doing the work per PUT instead of in a whole-store
   pass, not by faster latest reads. Unknown: PUT latency, written bytes, crash semantics. A research prototype, not
   a recommendation.
2. **Exact layout oracle vs the engine's search.** The pairwise model is not the engine's objective (F18-005); the
   engine's own per-partition oracle has a heavy tail (> 10.5 min on a 6-version family). The extra-start heuristic
   (F18-I008) is the bounded middle.
3. **Estimate-first planning vs trial encodes.** Refuted as is (F18-003): the estimate misranks because it prices
   the matcher's program, not the encoder's output.
4. **External delta tools.** zstd `--patch-from` chains are 1.2-1.6x smaller than the engine's version-family stores
   on dev (TBD-CTL holdout); the anchor is half of it, so the root's coding is the first suspect (F18-I016).

## Gap to production readiness
- **F18-001 patch:** 43 lines in `main`'s runtime setup; tested only through the CLI optimize path on two stores of
  155-192 MB on one 4 vCPU host; no unit test, no `-race` run, no measurement of `migrate`/`repack`/`verify`, no
  memory-pressure test (a host with less RAM than the live heap now pages instead of collecting). Needs review of
  what `-max-memory-mib` promises operators.
- **Locality and estimate gates:** research flags only (`zeros3-gate`), off by default; the holdout shows the bytes
  cost is corpus dependent, so neither is a default change.
- **Search start:** not implemented; the evidence is a feasible plan found by a different candidate set, not an
  improved solver.
- **Write-time deltas:** no engine code; only model and offline evidence.
- Not run: stores above 192 MB logical, other hosts, real cloud or media, concurrent PUT load during optimize.
