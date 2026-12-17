# DF32 — first-pass optimization cost

**Verdict: DF32_EFFECTIVE** (frozen rule in `FROZEN.md`; exact lane only, no quality tradeoff adopted).

A cold first-pass `authority optimize` now plans the same graph, picks the same plan, and publishes the same
records with the same verified bytes. On the frozen holdout it uses **85% less CPU and 79% less wall** (plan+apply,
4 vCPU).

| lane (4 vCPU unless noted) | incumbent `07639e8` | DF32 | change |
|---|---|---|---|
| holdout plan+apply: wall / CPU-s | 307.5 / 819.5 | 63.5 / 124.4 | -79% / -85% |
| holdout plan only: wall / CPU-s | 252.9 / 687.6 | 51.6 / 104.5 | -80% / -85% |
| holdout plan, 1 core: wall = CPU-s | 136.6 | 93.2 | -32% |
| dev (DF28 workload) plan only: wall / CPU-s | 143.7 / 423.1 | 41.2 / 104.3 | -71% / -75% |
| max RSS, holdout apply / dev plan (MiB) | 971 / 865 | 1144 / 1282 | +18% / +48% |

Exactness on every lane pair: identical plan digest (ordered change list) and planned bytes; after `-apply`
identical changes, applied and written counts, `verify -deep` clean, and every object read back exactly through
signed S3 (holdout 284 whole + 28 ranged GETs; dev 320 + 56). Rows: `raw/runs-holdout.jsonl`, `raw/runs-dev.jsonl`.

**What changed (all exact):**
1. Runtime policy (audit F18-001). The CLI's 192 MiB soft limit sat below the 433 MiB live heap, so with GOGC=25
   the collector ran continuously: 62% of the incumbent's CPU was GC (`raw/pprof-base-plan-*.txt`). The soft limit
   now follows the live heap plus GOGC headroom, never below the operator's bound (`authSoftLimit`,
   `followSoftLimit`); explicit GOMEMLIMIT still wins. This alone gives most of the CPU reduction. It costs RSS.
2. Parallel planning with ordered commit. Trial encodes per target (candidate x locality), base-major shortlist
   verification, and base index builds run on min(GOMAXPROCS, 8) workers. Plan-cache lookups, work-budget charging
   and graph mutation stay serial and in the original order. Online (DF27, `yield`) passes stay serial.
3. Apply preparation. Up to 4 x workers selected in-memory deltas (<= 256 MiB of inputs) are encoded concurrently
   ahead of publication; publication, digest checks against the plan and proofs stay serial and in order.

Parallelism trades CPU for wall: at 4 workers planning uses ~30 CPU-s more than at 1 (dev 104 vs 76).
Measured and dropped: an exact frame-payload memo shared across locality variants (no gain). Not adopted:
F18-002's single locality, which costs bytes (`IDEAS.md`).

**Tests** (`zeros3_df32_test.go`): parallel vs serial graph identity (`df24Sig`, encodes, verifications, work,
plan-cache use) for four policies x cache on/off x pool/reverse/shuffle orders; serial vs prepared apply publishes
identical records; cancellation at four points leaves no goroutines and a verifying store; online stays serial;
the soft-limit policy; and the Q1 handoff, a residual COPY bound test that kills Q1's surviving mutant
(`raw/residual_bound_mutant.txt`).

**Qualification** (`raw/qualification.txt`): root-qualify full strict PASS, 1906 pass / 244 skip, with one
acknowledged non-DF32 timing failure (`raw/restore_kill_flake.txt`); targeted race clean; three fuzz targets;
standalone, reproducible and old-reader checks. The authority gate fails on DF32 and the incumbent alike, with the
same tests (`raw/authority_gate.txt`). Method: `METHOD.md`.
Reproduce: `REPRODUCE.md`. Next batches: `IDEAS.md` (DF33-DF35 dispositions).
Limits: one 4 vCPU host; the page cache was not dropped; no real cloud or power-loss claims.
