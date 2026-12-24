# F52 state

Status: active
Owner token: 4b53439e9aa2918d226446c32ae49e03
Lease: held until 2026-12-24T12:18:53Z (renewed 2026-12-24T11:03:53Z by owner token); renewed every 45-60 min while active.
Branch: audit/f52-scientific-projections, directory testing-harnesses/audits/F52 only. Branch base 71678f1da (audit base used by F31-F51).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
Predecessor: the user authorized running F52 in parallel with F51 (timeline message 2026-12-24T10:00:24Z, "because of the delay
you have permission to run 2 in parallel"), so F52 does not wait for F51_COMPLETE and does not touch audit/f51-tenant-economics.
Closed predecessor evidence: F50_COMPLETE fc6aa78da on audit/f50-distributed-authority, lease released 2026-12-23T06:46:50Z,
author/committer insightlabs38-pixel, no trailers; verified 2026-12-24T10:02:21Z. F51 claimed at 3771f79e7 (active, parallel).

## What exists
- patches/0001: `git am` on d1a28c22c gives engine blob 786fb6b4 (checked in a fresh worktree: applies, builds, author and
  committer insightlabs38-pixel, no trailers). Local branch f52-cand 7353e4567 (disposable worktree, not pushed).
  Binaries in raw/binaries.sha256; every candidate measurement used the binary built from that tree.
- FROZEN.md (bc0f6bb79, before held-out), README.md (verdict, results, path), IDEAS.md.
- code/: pqproject.py (exact column projection via compose), e1-e5 drivers and summaries, gen_rewrites.py, gen_h5.py,
  pq_pages.py (independent page-chain oracle), zs.py, proxy/ (counting proxy), lab/ (engine-chunker lab, .txt).
- raw/: inputs.txt (all input and generated file digests and sources), e1 (projections, lab, threshold sweep), e2
  (rewrite series, multipart), e3 (read rounds, proxy traces, chunk-end dumps), e5 (HDF5 control), compat, tests.
- Inputs are not in the repo: TLC Parquet from huggingface.co/datasets vmozzon/yellow_tripdata (dev) and
  koorukuroo/yellow_tripdata (held-out), ERA5 msl from nmasi/era5; generated files are reproducible with the scripts.

## Remaining obligations
None for F52. Follow-up is the staged path in README (DF scope for 0001: gates, multipart walk carried across parts);
IDEAS.md is not held work.
