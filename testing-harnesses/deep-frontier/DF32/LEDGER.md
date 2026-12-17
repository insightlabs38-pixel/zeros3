# DF32 ledger

## Adaptive start (2026-12-04, run token e5775faa0097720021396bf1073b0e7c)
- Source: research/next `07639e8` (Q1 close; Q1 tested `133703d`). Claim `81ec911`. Frozen main `2ac9cab` (unchanged).
- Audit pins read: `audit/df-f7-f14` `0639bd8` (F18 close, 04:2xZ today), `audit/dot` `4dd5ed9` (MA3 active).
- Q1 contract read: `qualification/Q1/NEXT_DF_QUALIFICATION.md`, README, LEDGER, IDEAS; previous `raw/qual/summary.tsv`.
- Baseline workload: DF28 signed-S3 workload rebuilt from pinned DF20 inputs (`DF20/fetch.py`, every hash matched) and
  DF28 `s3lane.py`'s workload/server/client (`ingest.py`): 320 objects, 346.4 MB logical, 335.7 MB allocated
  (identical to DF28's 335.7 MB).

## Baseline attribution (engine `07639e8`, cold plan cache, plan only, 4 vCPU)
- `authority optimize` (CLI defaults): **143.7 s wall, 423 CPU-s, 865 MiB RSS**; candidate generation 136.0 s, of
  which encoding 63.3 s and shortlist verification 21.5 s; search 7.6 s; live heap 433 MiB.
- CPU profile (`raw/pprof-base-plan-flat.txt`): `gcDrain` 280 of 453 CPU-s (62%). The CLI sets a 192 MiB soft limit
  and GOGC=25 for offline maintenance; the live heap (433 MiB) is above the limit, so the collector runs at its cap.
  This is audit F18-001 reproduced on the DF28 workload. Mutator ~170 CPU-s: xdEncodeExt 57 (frame payload trials:
  DEFLATE x5 per frame, residual, demotion), MatchLocal 32, base index build 13.5, decode 10, packPriceLen 7.7.
- The DF28 reading "393 CPU-s / 141 s wall, planning single-threaded" is explained: the 2.9 cores were GC workers.

## Ranked hypotheses (frozen before tuning)
1. H1 Runtime policy: let the soft limit follow the live heap (F18-001). Exact (runtime only).
2. H2 Parallel trial encodes in memOpts per target (candidates x localities), ordered commit. Exact.
3. H3 Parallel base-major shortlist verification (warmVerify). Exact.
4. H4 Apply: prepare selected in-memory deltas concurrently ahead of serial publication. Exact.
5. H5 Reduce trial-encode work: skip duplicate programs across localities; cheaper frame-payload trials. Exact
   variants only; F18-002's single-locality rule is a byte tradeoff that failed its own holdout (not adopted).
6. H6 Parallel price warm-up of raw chunk components (contentPrice memo). Exact.

## Audit dispositions
| finding | disposition | note |
|---|---|---|
| F18-001 soft limit below live heap (MEDIUM) | adopt (adapted) | `authSoftLimit` + unit test; GOMEMLIMIT/GOGC env still win |
| F18-002 three localities | defer | byte cost +0.53% on F18 holdout H-3 (rule failed); exact duplicate-skip pursued instead (H5) |
| F18-003/005 one cheap base, chain model | not applicable | research negatives; DF32 keeps the candidate set |
| F18-004/010 extra search start / forced-root candidate | defer (DF33+) | changes the plan; quality lane, not first-pass cost |
| F18-006 store-copy identity (HIGH, = F8-002) | defer, owner decision | unchanged by DF32 (no remote/collect code touched) |
| F15/F17 dictionaries | defer (DF33) | trial economics noted in IDEAS |
| F16 per-object metadata | defer (DF35) | |
| dot MA1-001 digest decode | not on the hot path | absent from the DF32 profiles after H1-H4 |
| dot MA2/LR1/LR2 | not applicable | ingest/index paths, not optimizer cost |
| dot MA9-005 GOGC across overlapping opens | compatible, not adopted here | sets GOGC during open; DF32 sets only the memory limit, never below the operator bound |
| Q1 IDEAS residual COPY bound | fixed | `TestDF32ResidualCopyBound`; Q1 mutant killed (`raw/residual_bound_mutant.txt`) |

## Hypotheses: outcome (dev panel rows in `raw/runs-dev.jsonl`; plan digest d5bda5c4fe2e334f on every row)
| step | wall s | CPU-s | RSS MiB | note |
|---|---|---|---|---|
| incumbent `base-plan` / `base-plan2` | 143.7 / 147.8 | 423.1 / 433.1 | 865 / 878 | GC 62% of CPU |
| H1 soft limit follows live heap (`adapt-plan`) | 67.5 | 84.7 | 1037 | adopted |
| (diagnosis) GOMEMLIMIT=off / +GOGC=100 | 65.8 / 63.9 | 80.3 / 68.6 | 1078 / 1627 | GOGC kept at 25 for RSS |
| H1+H2+H3+H4 (`c1-plan`, 4 / 2 / 1 cores) | 42.9 / 56.1 / 76.5 | 107.5 / 93.5 / 76.5 | 1312 | adopted |
| + H5a frame memo (`c2-plan`) | 42.8 | 106.8 | 1248 | exact, 366 frames reused, no gain: removed |
| close engine (`c3-plan`, 4 / 1 cores) | 41.2 / 75.7 | 104.3 / 75.7 | 1282 / 1195 | = c1 code |
| close engine apply (`c3-apply`) vs `adapt-apply` | 47.8 vs 76.5 | 119.4 vs 94.0 | 1269 vs 1040 | 34 prepared encodes; reads exact |
H5b (bound-based early rejection of trial variants) and H6 (parallel price warm-up) were not attempted (IDEAS).

## Holdout (frozen 05:25Z in `564fdd9` before fetching; `raw/runs-holdout.jsonl`)
helm/rg/yq release families (DF30 hashes matched), 284 objects, 311.1 MB logical. Gate held on all three lane
pairs: plan 8e19bd3f3e5ad76a (apply 917226580fc64f98), planned 57,689,680 B, applied 8, written 10,424,252 B,
verify -deep rc 0, 284 whole + 28 ranged signed GETs exact for both engines. 4-core plan+apply: CPU 819.5 -> 124.4
(-84.8%), wall 307.5 -> 63.5 (-79.4%): DF32_EFFECTIVE by the frozen rule. 1 core: 136.6 -> 93.2 (-31.8%).
The holdout binary (`c3`, sha256 19111b57...) and the close build differ only in embedded VCS stamps (revision,
time); the source differs only in source-map comment lines (same line count).

## Milestones
- M0 claim, baseline, profile: done.
- M1 H1-H4 implemented, differential tests, dev panel: done (`564fdd9` checkpoint).
- M2 holdout frozen, fetched, confirmed: done (`923d85a`).
- M4 close: verdict DF32_EFFECTIVE (frozen rule), engine sha256 1bcf2c86... unchanged since `923d85a`.
- M3 qualification: done (`raw/qualification.txt`): fast PASS; root-qualify full strict 1906 pass / 244 skip / 0
  fail with one acknowledged non-DF32 prior failure (`raw/restore_kill_flake.txt`); targeted race 0 races; fuzz x3;
  standalone and reproducible builds; old reader. Authority gate (`validate.sh authority`): FAIL, identical
  to the incumbent: 103 pre-existing retire-all failures plus a TestAuthHelperProcess batching artefact in t1run;
  per-test reruns match the incumbent exactly (`raw/authority_gate.txt`). Not a DF32 regression; a Q-series handoff.

## Audit recheck before close
`audit/df-f7-f14` unchanged at `0639bd8`. `audit/dot` advanced `4dd5ed9` -> `12a0e0c` at close (MA4-MA13, LR3-LR7, read only): its
findings target replay, namespace, packed reads and native codec scratch on `133703d`, as patches only. None touches
candidate generation; the LZRC items (LR5 negative, MA6 match-scratch patch) concern the publication-time recode,
which DF32 leaves unchanged (a DF35 publication-cost input). MA10-MA13/LR6-LR7 (namespace, multipart,
history and listing, checkpoint replay, authenticated ranges, retention placement) are outside the optimizer. MA9-005 (GOGC during store open) is listed above. Main unchanged at `2ac9cab`.

## Identity
All DF32 commits from `81ec911` on: author and committer `insightlabs38-pixel <insightlabs38@gmail.com>`, no
trailers. No history was rewritten and nothing was force-pushed.
