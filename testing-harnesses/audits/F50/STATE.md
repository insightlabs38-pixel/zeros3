# F50 state

Status: active
Owner token: 01cec80bf165a55f3f46184ef3dd9543
Lease: held until 2026-12-23T06:36:27Z (renewed 2026-12-23T05:21:27Z by owner token); renewed every 45-60 min while active.
Branch: audit/f50-distributed-authority, directory testing-harnesses/audits/F50 only. Branch base 71678f1da (audit base used by F31-F49).
Engine pin: research/next f668c4923 (DF140-DF143 COMPLETE and INTEGRATED; report-only commit over the tested tree 69051abff,
engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a; fast and authority gates pass on 69051abf per DF143 raw/gate.txt).
Predecessor: F49_COMPLETE fc1dde8f1 on audit/f49-ordered-stream-storage, lease released 2026-12-22T16:40:50Z,
author/committer insightlabs38-pixel, no trailers; verified 2026-12-23T05:21:11Z.

## What exists (checkpoint)
- patches/0001-0003: `git am` on f668c4923 (candidate branch f50-cand 39a322d74, engine blob 0993191b, not pushed):
  snapshot groups (POST /_zeros3/v1/snapshot/create-group, CLI with several URIs, discovery snapshot_group).
  6 focused tests pass; the position test fails with commitMu removed (mutation check).
- code/lab (Go client: partition router, reference log arm, cut barrier, verify), code/drv/run_topo.py, code/spec (dev),
  code/gen_hist.py (F48's, LAST= option), code/engine/zz_f50lab_test.go.txt (group vs separate snapshots).
- raw/dev: dedup by partition layout (dev branch histories), group vs separate (28.3% inconsistent pairs vs 0/3422).

## Next steps
1. Chunk-level duplicate oracle and placement planner (hash, affinity) on dev; fixed-overhead control.
2. Dev sweeps: P1/P2/P4, reference and payload log, small/zipf/large/hist; recovery (kill, unavailable partition, move, cut).
3. FROZEN.md before building held-out (redis 8.0/8.2/8.4/8.6/unstable, nginx stable-1.24..1.30, tenants control).
4. Held-out runs, README, IDEAS, F50_COMPLETE.
