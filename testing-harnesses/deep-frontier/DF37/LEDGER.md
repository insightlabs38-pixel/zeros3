# DF37 ledger: continuous maintenance, incremental placement, resource-adaptive operation

Run token `ee218d6301bb8f6fc9b5c12db1ff79c5` (claim `e1667e22`, 2026-12-04 20:03 UTC). Single development agent.

## Reconciliation (start)
- Baseline: DF36 close `690c2642` (DF36_PARTIAL), engine `zeros3.go` from `575197e0` (sha256 4d74a3a6...). Main
  `2ac9caba` unchanged. Go 1.27.0 per go.mod. Host: 4 vCPU, 15 GiB, ~60 GB free scratch.
- Q1 contract read (`qualification/Q1/NEXT_DF_QUALIFICATION.md`); DF36 `raw/qual/summary.tsv` is the baseline.
- Audit pins (read-only): `audit/df-f7-f14` 4e8644d3 (F19 close, unchanged since DF36), `audit/dot` e00c7d41
  (LR20 claim/preserve, unchanged since DF36). No F20+ or newer Dot work present.
- Predecessor facts that set this batch (from reports, then reproduced in Phase A):
  - DF31: online placement works with 0 failed requests, but the online store ends at ~48 MB vs ~26 MB for the
    exclusive window: the active segment stays hot; one remote object per pass; O(packs) classification each pass.
  - DF27: optimizer slices are bounded, but the maintenance runner only runs at its interval; max delay bounds
    eligibility, not finish.
  - DF32-36: optimizer CPU, pack contexts, read path; none touched segment sealing, the runner or placement.
  - F18 queue D9 (this batch's item: loose chunks, active segment, bundling, incremental classification), F19-H01
    (F8-002 owner decision, still open), F19-H03 (persisted resemblance verdict; optimizer scope, not DF37).

## Hypotheses (ranked before measuring)
1. H1 The DF31 storage gap is the active segment: history written into it stays hot until it rolls at 32 MiB.
   Rotating it online (seal under batch leadership, writers continue on a fresh segment) closes the gap.
2. H2 Drain time is bounded by interval x passes: the runner does 8 packs per pass and then waits for the next
   tick (default 1 h). Continuing a pass that left budgeted work pending, after a duty gap, drains in minutes.
3. H3 Per-pass O(packs) work (classify, scans) is material. To be measured; build incremental state only if it is.
4. H4 One remote object per pass costs requests/objects; bundling across passes would cut the object count.
5. H5 Loose chunks are unplaced online. To be measured on the lanes (where do they arise in default ingest).

## Phase A (DF36 engine; raw/phaseA-df36-engine.jsonl; DF31 lanes, 20 ms / 200 Mbit local S3)
- online-quiet: 163.0 -> 47.8 MB; hot holds two raw segment packs (13.1 + 33.6 MB) written by the server's
  writer; exclusive 25.7 MB (stop seals the segment, rebalance moves its history). H1 confirmed.
- per pass (online-quiet, 10 passes): mark 22-130 us, scan 1-8 ms, classify (measured on DF37 binary)
  1.4-11 ms for ~71 packs, remote step 0.4-1.0 s, whole pass 3.2-7.6 s (carry/compression dominates).
  H3: per-pass O(packs) work is <0.3% of a pass at this scale. Not built (IDEAS).
- remote objects: 9 (online) vs 3 (exclusive): each pass's carry makes one >= 1 MiB cold pack, and packs of
  1 MiB and more are offloaded alone; deferring offload would not merge them. H4 deferred (IDEAS).
- Loose chunks: 0 bytes in `chunks/` on every lane: default ingest uses segments (< 1 MiB) and direct packs
  (>= 256 KiB). H5 not material for default ingest (IDEAS: loose-only stores, `ZEROS3_DIRECT_PACK_MIB=0`).
- online-duty50 lane: killed at 23 min, RSS 11.9 GB (the harness keeps every written body for admissibility
  and the in-process remote holds every object); DF31's published duty-50 result is the reference. NOT RUN here.

## Decisions after Phase A
- Build H1 (online rotation) and H2 (backlog continuation); adopt Dot MA19-002 and MA17-007 (exact, on the per-pass
  path). Do not build H3/H4/H5 (measured not material here; IDEAS I1-I5).
- Screening found the first rotation rule sealed a pack every pass under a continuous writer (61 remote objects,
  raw/screen1-dev.jsonl "online"). Replaced by the growth-aware rule (quiet >= 4 MiB; growing >= segTargetBytes/2;
  first sight of a growing segment gets one re-check continuation). Rotation never feeds deletion or liveness.

## Milestones
- `01139fdc` engine + tests + FROZEN.md (before the holdout fetch). Focused suites (DF31, DF22, F8, F14, DF27, Maint,
  P1C crash, Seg, DF20/21) pass.
- `7cd78b67` corpus-lane reader range fix found on the dev corpus (1.8k false failures from ranges past small overwrite
  bodies; raw/devcorpus-harness-bug.jsonl), before any holdout measurement.
- Holdout applied once on test binary a3eae26a (engine 11b3c203); raw/holdout-rules.txt. Post-holdout, labeled: H1's
  drain ends at ~5 s (the 15 s wall is the confirming tick); H2's eligible debt was 4.14 MB, under the 4 MiB floor.
  No tuning after the holdout. The only engine edit after it is the continuation-gap overflow saturation (found by
  the new fuzz target; changes nothing below 292 years / 99 of pass time).
- `d168103a` sources frozen. Mutants 5/6 killed (M5 killed after adding TestDF37RotateQuarterRule).
- Root suite strict PASS (2186: 1942 pass, 244 skip; one acknowledged load-sensitive prior failure with evidence),
  race 78 (68 pass, 10 env-gated skips, 0 fail), fuzz, reproducible stdlib build, real-binary smoke + DF36 old reader.
- Close: audit/dot e00c7d41 and audit/df-f7-f14 4e8644d3 unchanged since the start; main 2ac9caba unchanged.

## Dispositions
| item | disposition | evidence |
|---|---|---|
| F18 D9 active segment history | fixed (online rotation) | dev 46.8 -> 26.1 MB; H1 0.27x; TestDF37Rotate* |
| F18 D9 incremental classification | investigate -> defer | classify 1.4-11 ms / ~71 packs (<0.3% of a pass); IDEAS I1 |
| F18 D9 offload bundling | refuted for objects at this layout | packs >= 1 MiB offload alone; IDEAS I3 |
| F18 D9 loose chunks | not applicable to default ingest | 0 loose bytes on every lane; IDEAS I5 |
| DF27 max delay = eligibility, not finish | fixed for maintenance passes (continuation) | runner drain 0.50x; TestDF37RunnerContinuesBacklog |
| Dot MA19-002 classify single walk | adopt (exact) | TestDF37ClassifyOneWalk (oracle) |
| Dot MA17-007 mark pack key | adopt (exact) | TestDF37SealedPackKeyFNV |
| Dot MA18-001..007, MA19-001/003..008 | defer | maintenance/remote micro-costs at 4096-entry scale; not measurable at lane scale |
| Dot MA29-001 rep read cache FIFO (MEDIUM, opt-in representations) | defer (not DF37 scope; still PATCH_READY) | handed off |
| Dot MA30-007 (MEDIUM resource) | defer | representation-specific |
| Duet F19-H01 / F8-002 / F18-006 store-copy retention (HIGH) | owner decision, untouched | no deletion/retention change |
| Duet F19-H02/H03/H06 optimizer | not applicable (optimizer scope) | handed off |
| F14-001 / F8-001 collect gates | preserved | F8/F14 suites pass normal + race |

## Handoff (next frontier, suggestions only)
- Rotation floor: H2 shows debt just under 4 MiB stays hot until roll/close. A relative floor (e.g. >= 1 MiB when
  quiet and >= 50% eligible) needs a fresh holdout; IDEAS I7 (age bound) for slow steady writers.
- Online raw-hot compression: exclusive rebalance recodes raw hot segment packs; online does so only with
  `-maintenance-recompress-raw` (off). Whether to default it is a CPU/foreground trade not measured here.
- Continuous overwrite churn: small hot keep packs per pass (IDEAS I4); objects per pass (I3) need provider pricing (DF34).
- Many-pack scale for I1/I2 (synthetic index-only packs) before building incremental state.
- Owner decisions: F8-002 retention floor/copy identity. Unresolved gates: real provider, power loss, multi-host.
- Load-sensitive tests seen this batch: TestP3_RealKillDuringMaintenance (calibration), TestFB10JournalCursorAndBenignX14
  (background checkpoint vs truncation). Both pre-existing; candidates for Q1's known list or a test fix.
