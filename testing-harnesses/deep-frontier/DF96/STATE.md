# DF96 state

- Owner token: df96-ed578f1ab503 (DF96 pair-1 contributor; DF95 is integrator and sole publisher).
- Baseline (shared with DF95): research/next 2cb714ae5c9124f409be5d433bbe2ff805f057f5 (DF94_COMPLETE).
- DF96_COMPLETE (integrated by DF95: DF95_DF96_INTEGRATED on tested tree dffa1404; see DF95/STATE.md and DF95/raw/integration-*). Was DF96_READY. Frozen candidate engine 5ebf9e222879ecba3780cb249b3a96a360f711e8 (zeros3.go blob 4f35ccbc; this commit adds
  only DF96 docs and receipts). Changed paths: zeros3.go, zeros3_df96_test.go, testing-harnesses/deep-frontier/DF96/.
- Focused tests: native regression 185 pass / 13 skip / 0 fail (raw/regression-focus.txt); targeted race clean (raw/race-df96.txt).
- Interface notes for DF95: README "Interface notes" (regenerate rgProducerSums and the source map on the combined tree).
- Lease: released (contributor stops here; DF95 integrates and publishes).
