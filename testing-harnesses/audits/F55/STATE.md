# F55 state

Status: active
Owner token: 1b39b787994f7dd6f3d2c1837b78fb77
Lease: held until 2026-12-24T17:22:51Z (claimed 2026-12-24T13:07:19Z by owner token; renewed 2026-12-24T16:07:51Z)
Branch: audit/f55-image-histories, directory testing-harnesses/audits/F55 only. Branch base 71678f1da (audit base used by F31-F53).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
DF168 and DF170 are READY (not integrated), DF169 and DF171 active, all on d1a28c22c: read-only, not depended on.
Predecessor: the prompt names F54; the user authorized two audits at once (timeline message 2026-12-24T10:00:24Z, "because of
the delay you have permission to run 2 in parallel"), so F55 does not wait for F54_COMPLETE and does not touch
audit/f54-mixed-field-numerical (F54 active, claimed 2026-12-24T12:14:56Z). Closed predecessors verified 2026-12-24T13:07:19Z:
F53_COMPLETE 3e4982428, F52_COMPLETE 7b0be7666, F51_COMPLETE 7aeabee10, each with author and committer
insightlabs38-pixel, no trailers, lease released.

## What exists (2026-12-24T16:30Z)
- README.md (verdict, results, claims), FROZEN.md (plan and claims, pushed 88a2e40f6 before any held-out run), IDEAS.md.
- patches/0001 (in-place QCOW2/raw import, `-into`, writer skips extents it already maps) and 0002 (image recipes: exact
  QCOW2 rebuild). Replay: on d1a28c22c, `git am patches/*.patch`; zeros3.go blob 3231432d0623e12447420c82cce5bbae2469ace0.
  The measured binaries were built from blob 177780815d (same code, one gofmt line split); raw/tests.txt has every check.
- code/ (harness, Python oracles, lab tests as .txt), raw/dev and raw/ho (JSONL rows, summaries, manifests, image hashes).
- Not in the repo: the downloaded images (hashes in raw/*/images*.sha256) and the app histories (rebuilt by
  code/e2_appstate.py from the manifests). Integration needs rgProducerSource and the source map regenerated
  (raw/derived-data.diff) and the DF gates, which this audit did not run.

## Remaining obligations
None for F55. The next audit is not started from here.
