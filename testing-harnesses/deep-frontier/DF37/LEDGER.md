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

## Milestones
- (pending)
