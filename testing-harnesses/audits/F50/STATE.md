# F50 state

Status: complete (F50_COMPLETE)
Owner token: 01cec80bf165a55f3f46184ef3dd9543
Lease: released 2026-12-23T06:46:50Z by the owner token; renewer stopped at 2026-12-23T06:46:49Z.
Branch: audit/f50-distributed-authority, directory testing-harnesses/audits/F50 only. Branch base 71678f1da (audit base used by F31-F49).
Engine pin: research/next f668c4923 (DF140-DF143 COMPLETE and INTEGRATED; report-only commit over the tested tree 69051abff,
engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a; fast and authority gates pass on 69051abf per DF143 raw/gate.txt).
Predecessor: F49_COMPLETE fc1dde8f1 on audit/f49-ordered-stream-storage, lease released 2026-12-22T16:40:50Z,
author/committer insightlabs38-pixel, no trailers; verified 2026-12-23T05:21:11Z.

## What exists
- patches/0001-0003: `git am` on f668c4923 gives engine blob 0993191b (checked in a fresh worktree: applies, builds,
  author and committer insightlabs38-pixel). Local branch f50-cand 39a322d74 in a disposable worktree, not pushed.
  The held-out sweep, recovery runs and group lab used the candidate built from that blob (raw/binaries.sha256);
  the first dev dedup runs and the pin side of the A/A and test lanes used the pin binary.
- FROZEN.md (pushed in 20671a9d7 before held-out data was cloned), README.md (verdict, results, path), IDEAS.md.
- code/: lab (Go client: router, reference/payload log, cut barrier, timeline, verify; placement.py chunk oracle and
  planner), drv (run_topo.py, run_fault.py, sweep.py, summ.py), spec (dev and held-out), engine (lab tests as .txt:
  group vs separate, chunk sets), gen_hist.py (F48's, LAST=), neighbours.txt and run_tests.sh, renew.sh.
- raw/: dev, ho (sweep, placement, affine map, recovery, group lab, post-hoc layout, chunk sets, input revisions), tests
  (pin and candidate lanes), src-heads.txt, binaries.sha256, source-reads.sha256 (etcd raft, etcd server, Ceph CRUSH).
- Input histories are not in the repo: zlib, libuv, redis, nginx, curl at raw/src-heads.txt and raw/ho/inputs-revs.txt.

## Remaining obligations
None. Results commit 5fc466c98; this is the F50_COMPLETE commit. Follow-up is the staged path in README; IDEAS.md is not held work.
