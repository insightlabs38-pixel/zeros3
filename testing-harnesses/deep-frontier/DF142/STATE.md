# DF142 state

- Status: DF142_READY. Contributor slot 3 of group DF140/DF141/DF142/DF143. DF143 integrates, qualifies and publishes.
- Owner token df142-4667a092a574: lease released 2026-12-23T02:35:25Z, renewal stopped. This branch stays as it is for DF143.
- Baseline pin: research/next 8c8941471b643db3f833a6246fb3f0795041c396 (DF136_COMPLETE DF137_COMPLETE DF138_COMPLETE DF139_COMPLETE
  DF136_DF137_DF138_DF139_INTEGRATED, all leases released), engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c.
- Predecessor slot DF138 is READY (6aa08e6f), released and integrated in the pin. No recovery was needed.
- Candidate engine blob (zeros3.go): 147e137670e373683a57a4e27ae3b8ee337e6a5a. All test receipts and the kill loop are from it. Timings are from
  744780a2c850674ef7552d78f469d24672af859a (the difference is where the handoff record is staged), the offload fence from commit 0738596c.
- Allocated here: store feature `handoff1`, `HANDOFF.json`, staging suffix `.handoff`, command `zeros3 handoff`, section 13g3.
- Source map and producer sum are regenerated for this branch alone; DF143 regenerates them on the combined tree.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate.
- Nothing pending here. Limits and the checks for DF143 are in README.md, further work in IDEAS.md.
