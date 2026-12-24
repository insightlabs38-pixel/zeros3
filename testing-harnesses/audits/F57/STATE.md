# F57 state

Status: complete
Owner token: 60f265cfeaf9c576b82908b1e957564d
Lease: released 2026-12-24T18:23:09Z (claimed 2026-12-24T16:33:27Z by owner token; renewals stopped).
Branch: audit/f57-archival-economics, directory testing-harnesses/audits/F57 only. Branch base 71678f1da (audit base used by F31-F56).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
research/next head 11517b73b (DF168-DF171) was not used: DF171 raw/gate.txt records authority as a failed run with a focused
correction, not a clean pass. Read-only, not depended on.
Predecessor: the prompt names F56; the user authorized two audits at once (timeline message 2026-12-24T10:00:24Z, "because of
the delay you have permission to run 2 in parallel"), so F57 did not wait for F56_COMPLETE, did not treat F56 as abandoned and
did not touch audit/f56-build-artifacts. Closed predecessors verified 2026-12-24T16:33Z: F55_COMPLETE 7c3b8e86f and
F54_COMPLETE 32d7aa549, author and committer insightlabs38-pixel, no trailers, leases released.

## What exists
- README.md (verdict, held-out results against FROZEN.md, model, rejected alternatives, limits), FROZEN.md (pushed 975c12aa
  before any held-out fetch), IDEAS.md.
- patches/0001 (cold domain class: read last, online check leaves it to protect check; engine 59c6f64e alone) and 0002
  (metadata generations on warm domains where they suffice). Replay: on d1a28c22c, git am patches/*.patch; engine blob
  ea55ae26250af042187684ec3ac4ea5884b35b84. raw/tests.txt has every check run.
- code/: lab (zeros3_f57lab_test.go.txt, bld.sh), fetch_tars.sh, gen_syn.py, recover.py (strace-counted recoveries), score.py,
  life.py, econ.py with prices.json (versioned 2026-12-24), layout.py.
- raw/dev, raw/ho: lifecycle rows and gzip'd domain file events, recovery rows, scores, model output, closure, archive sizes,
  timing reruns, compatibility. Tag tars are not stored (code/fetch_tars.sh rebuilds them; dates in raw/*/dates-*.tsv).

## Remaining obligations
None for F57. Integration (source map, rgProducerSource, DF gates, a hand merge with F53's 0001 in the protection coder) is
for a DF group. The next audit is not started from here.
