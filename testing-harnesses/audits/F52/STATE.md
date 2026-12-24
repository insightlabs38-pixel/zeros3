# F52 state

Status: active
Owner token: 4b53439e9aa2918d226446c32ae49e03
Lease: held until 2026-12-24T12:02:45Z (renewed 2026-12-24T10:47:45Z by owner token); renewed every 45-60 min while active.
Branch: audit/f52-scientific-projections, directory testing-harnesses/audits/F52 only. Branch base 71678f1da (audit base used by F31-F51).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
Predecessor: the user authorized running F52 in parallel with F51 (timeline message 2026-12-24T10:00:24Z, "because of the delay
you have permission to run 2 in parallel"), so F52 does not wait for F51_COMPLETE and does not touch audit/f51-tenant-economics.
Closed predecessor evidence: F50_COMPLETE fc6aa78da on audit/f50-distributed-authority, lease released 2026-12-23T06:46:50Z,
author/committer insightlabs38-pixel, no trailers; verified 2026-12-24T10:02:21Z. F51 claimed at 3771f79e7 (active, parallel).

## Checkpoint (2026-12-24 ~10:50Z)
- Candidate: local branch f52-cand 976603447 on d1a28c22c (disposable worktree /home/user/work/cand); patches/0001 is it.
  Page-chain cuts in the chunker (ingestStream, pipelined ingest, multipart assembly), cut budget, adoption off while walking.
- Focused tests TestF52PageCuts* pass; fuzz 60 s; 169 neighbouring ingest/multipart/compose/DF113 tests pass (normal mode).
- E1 dev (raw/e1): 63 exact projections via compose, all equal through pyarrow over S3; new unique bytes pin 35.37 MB, cand 0.58 MB.
- Lab model (raw/e1/lab-pieces-dev.txt, code/lab): engine chunker on dev files and pieces.

## Remaining obligations
1. E2 rewrites (add/drop/reorder column, row groups), E3 read cost A/A + A/B with pyarrow/DuckDB, E4 ingest/multipart cost,
   chunk-count and metadata overhead, legacy pin reading candidate store.
2. Frozen held-out plan, then held-out families (other writers, page index, nested, array container), adverse controls.
3. README, IDEAS, final receipts; release lease; F52_COMPLETE.
