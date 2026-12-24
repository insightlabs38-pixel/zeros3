# F57 state

Status: active
Owner token: 60f265cfeaf9c576b82908b1e957564d
Lease: claimed 2026-12-24T16:33:27Z, renewed 2026-12-24T17:43:19Z, expires 2026-12-24T18:43:19Z unless renewed.
Branch: audit/f57-archival-economics, directory testing-harnesses/audits/F57 only. Branch base 71678f1da (audit base used by F31-F56).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
research/next head 11517b73b (DF168-DF171 integrated) is not used: its DF171 raw/gate.txt records the authority gate as a failed
run with a focused correction, not a clean pass. Read-only, not depended on.
Predecessor: the prompt names F56; the user authorized two audits at once (timeline message 2026-12-24T10:00:24Z, "because of
the delay you have permission to run 2 in parallel"), so F57 does not wait for F56_COMPLETE, does not treat F56 as abandoned and
does not touch audit/f56-build-artifacts (active, lease renewed 453df222a). Closed predecessors verified 2026-12-24T16:33:27Z:
F55_COMPLETE 7c3b8e86f and F54_COMPLETE 32d7aa549, each with author and committer insightlabs38-pixel, no trailers, lease released.

## Checkpoint
- Candidate on pin d1a28c22c: patches/0001 (cold domain class: read last, left to protect check) and 0002 (metadata generations on
  warm domains where they suffice). Focused tests TestF57* plus TestDF141/156/157/159 pass on the candidate.
- code/: lab (zeros3_f57lab_test.go.txt, bld.sh), fetch_tars.sh, life.py, econ.py, prices.json. raw/dev: dev lifecycles (libuv, redis; keep all / keep 5).

## Next steps
Physical read measurement (strace) of repair/restore per domain class, pin vs candidate; freeze plan (FROZEN.md); held-out.
