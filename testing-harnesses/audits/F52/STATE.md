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

## Checkpoint (2026-12-24 ~11:35Z)
- Candidate: local branch f52-cand 7353e4567 on d1a28c22c (worktree /home/user/work/cand) = patches/0001. Cuts: dictionary
  pages, inline ColumnMetaData (and the page after it), the end of the page chain, data pages 64 KiB past the last cut; budget
  8 + offset/16 KiB; multipart completion adopts part chunks only once the walk has ended.
- Tests TestF52PageCuts{Agree,Projection,Off,Bounded} pass; FuzzF52PageCuts 60 s; 169 neighbouring tests pass (normal mode).
- Dev results: E1 projections new bytes pin 35.37 MB, cand 0.77 MB (63/63 equal); E2 rewrites (raw/e2); E3 reads within A/A
  (raw/e3); multipart completion +30-40% server CPU and dead part chunks until repack (raw/e2/devmp-*); compat both ways (raw/compat).

## Remaining obligations
1. Held-out families per FROZEN.md (ho-tlc, ho-writers incl. DuckDB and pyarrow page index, ho-array control), same E1/E2/E3.
2. README, IDEAS, lab rerun with the final policy; release lease; F52_COMPLETE.
