# DF43 ledger

## Claim
- Run token: cf019ecae60e46fae46c21efce816e72
- Claimed 2026-12-06T02:55:39Z, lease until 2026-12-06T03:40:39Z
- Source: research/next cc44a306 (DF42 close, DF42_PARTIAL); main 2ac9caba (frozen, untouched)

## Reconciliation (03:00Z)
- DF42 closed DF42_PARTIAL at cc44a306 (engine 018bfc88). DF39 I1/I2 (optimizer index memory) and DF38 E5 /
  DF39 I6 (protected-set merge) were still open in DF40-DF42 IDEAS; neither was addressed by DF40-DF42.
- Audits read only: audit/dot 85e392cf (LR64 active; 821 findings, 1 HIGH patch-ready MA17-001, no CRITICAL; held),
  audit/df-f7-f14 b965e7f6 (F21 closed). No Dot patch applied.

## Phase A (DF42 engine, TestDF39IntegratedProfile seed 1; raw/phaseA)
- Optimize 6.4 s of 8.5 s wall; peak RSS 730-790 MiB for 127 MB logical; peak live heap 350 MB at end of optimize.
- CPU: index insertion 55% (dwDcoreIndex.indexBase cum). Allocation: index tables 3.5 GB of 6.0 GB.
- Index cache trace: 380 gets, 250 builds of 104 distinct bases (16 MiB tables, cache held ~2): target-major
  planning rebuilds a family's bases for each target. Belady at 2 entries still 267 misses (no cache fix).
- Live heap owners at peak: decoded sources (authWinCache, 160 MiB cap) ~140 MB, index cache 48, chunk cache 32.
