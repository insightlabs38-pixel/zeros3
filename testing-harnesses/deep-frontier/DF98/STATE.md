# DF98 state

- Owner token: df98-6dc0e2a6770a (DF98 pair-2 contributor; DF97 is integrator and sole publisher).
- Baseline (common with DF97): research/next e2a62797afa73f77d7e1a758e43c86e015f99e00 (DF95_DF96_INTEGRATED).
- DF98_COMPLETE (integrated by DF97: DF97_DF98_INTEGRATED on tested tree 9ab97cc35; see DF97/STATE.md and DF97/raw/integration-*). Was DF98_READY. Frozen candidate b72f88b46b9ed561cd4e451014348ca103ed7763 (zeros3.go blob 9b95855a2ef82ecb16636cbf83ec97e79579372d);
  this commit adds only DF98 docs. Changed paths: zeros3.go, zeros3_df98_test.go, testing-harnesses/deep-frontier/DF98/.
- Focused tests on the frozen engine: remote selection (135 tests) native 121 pass / 14 skip / 0 fail and
  ZEROS3_G1_RETIRE_ALL=1 121/14/0 (raw/regression-focus-*.txt); targeted race clean (raw/race-df98.txt); mutants
  (raw/mutants.txt); TestDF80Readahead under 4-way load 0/80 (raw/readahead-load.txt).
- Shaped-network evidence: raw/confirm-c98*, raw/confirm-h55b*, raw/stallfix-ab*, raw/mingain-ab.jsonl, raw/hedge*,
  raw/bw-oracle*, raw/costmap*, raw/seed-admission.txt. Interface notes: README "Interface notes for DF97".
- Lease: released (contributor stops here; DF97 integrates and publishes).
