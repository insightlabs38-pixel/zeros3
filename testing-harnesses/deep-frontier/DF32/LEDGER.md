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
| F15/F17 dictionaries | defer (DF33/DF35) | trial economics noted in IDEAS |
| F16 per-object metadata | defer (DF35) | |
| dot MA1-001 digest decode | investigate | only if on the hot path after H1-H4 |
| dot MA2/LR1/LR2 | not applicable | ingest/index paths, not optimizer cost |
| Q1 IDEAS residual COPY bound | fixed | `TestDF32ResidualCopyBound`; Q1 mutant killed (`raw/residual_bound_mutant.txt`) |

## Milestones
- M0 claim, baseline, profile: done.
