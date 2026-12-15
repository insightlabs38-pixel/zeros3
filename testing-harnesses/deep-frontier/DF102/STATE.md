# DF102 state

- Owner token: released (was df102-4449704b91b0; DF102 pair-4 contributor; DF101 is integrator and sole publisher).
- Status: DF102_COMPLETE (integrated by DF101: DF101_DF102_INTEGRATED, tested tree 3d2b48fc; see DF101/STATE.md and DF101/raw/integration-*). Was DF102_READY 4cb8a997. Lease: released (2026-12-15T00:43:03Z).
- Baseline: research/next 5e63f63e392cd29ea519ed6fa4024cfd0423af98.
- Frozen candidate: research/df102 583085f642512d3bf2b2b8213b32919c7b75344c.
- Engine paths changed vs baseline: zeros3.go (pdEncoder.fixedBias, byte-tie rule in pdEncoder.write, source map,
  rgProducerSums/rgProducerSource), zeros3_df102_test.go (new). Everything else is under testing-harnesses/deep-frontier/DF102/.
- Producer identity: sums 'C', 'O', 'P' changed (README); producer-keyed plan caches invalidate once.
- Remaining: none. Integrated and published by DF101.
