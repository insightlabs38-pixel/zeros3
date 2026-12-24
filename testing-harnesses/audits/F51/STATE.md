# F51 state

Status: active
Owner token: 18e687c685bb6c1960be4f7006707da5
Lease: held until 2026-12-24T12:46:31Z (renewed 2026-12-24T11:31:31Z by owner token); renewed every 45-60 min while active.
Branch: audit/f51-tenant-economics, directory testing-harnesses/audits/F51 only. Branch base 71678f1da (audit base used by F31-F50).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
Predecessor: F50_COMPLETE fc6aa78da on audit/f50-distributed-authority, lease released 2026-12-23T06:46:50Z,
author/committer insightlabs38-pixel, no trailers; verified 2026-12-24T10:01:02Z.

## Results (held-out and fresh done)
- FROZEN.md (and its addendum) pushed before held-out and fresh inputs were fetched.
- Final candidate: local branch f51-final e15922dfd on the pin = patches/0001-0005 (`git am` on d1a28c22c checked on a
  fresh worktree: engine blob e52efe2a, author and committer insightlabs38-pixel, no trailers). Binaries in raw/binaries.sha256.
- Receipts: raw/dev, raw/ho, raw/fresh, raw/tests; code in code/; verdicts in README.md; new leads in IDEAS.md.

## Remaining obligations
Closure only (stop renewal, release lease, F51_COMPLETE marker).
