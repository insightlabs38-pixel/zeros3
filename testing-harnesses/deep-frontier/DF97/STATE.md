# DF97 state

- Owner token: df97-38dfb1b940ec (DF97 owner; pair-2 integrator and sole publisher; holds the pair coordination lease for research/df97-98-integration).
- Baseline (shared with DF98): research/next e2a62797afa73f77d7e1a758e43c86e015f99e00 (DF95_DF96_INTEGRATED, pair 1 closed, leases released).
- Lease: active (pair coordination), expires 2026-12-14T17:49:27Z.
- DF97_READY: frozen candidate engine eda56a21d (zeros3.go blob ba6bfcac). Changed paths: zeros3.go, zeros3_df97_test.go, testing-harnesses/deep-frontier/DF97/.
- Focused tests: native 153/22/0; retire-all 153/21/1 before the fixture-skip fix, TestDF97 rerun clean after it; targeted race clean (README "Tests and qualification").
- Remaining (integrator): wait for DF98_READY; review its diff and receipts; combine on research/df97-98-integration; regenerate source/test maps and rgProducerSums/rgProducerSource from the combined source; run once each validate.sh fast, combined affected regression, validate.sh authority; publish to research/next by non-forced fast-forward; close both states.
