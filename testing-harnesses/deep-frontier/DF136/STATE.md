# DF136 state

- Status: DF136_READY. Contributor slot 1 of group DF136/DF137/DF138/DF139. DF139 integrates, qualifies and publishes.
- Owner token df136-83be0c0d7528: lease released 2026-12-22T22:09:09Z, renewal stopped. This branch stays as it is for DF139.
- Baseline pin: research/next 6a8f18084021014b79f5b379c56c77554baa746e (DF132_COMPLETE DF133_COMPLETE DF134_COMPLETE DF135_COMPLETE
  DF132_DF133_DF134_DF135_INTEGRATED, all four leases released), engine blob 09f279f0e8ef237400e423185b922abaf96ff9e2. No recovery was needed.
- Candidate engine blob (zeros3.go): ce0697895e340f8fcf29abf8f96b8c115715f6cc, commit a6a6d3baaaaacf771d49a03e93729e548e689c4e. Held-out results, suites and race are from it;
  the last commit adds only report, receipts and scripts.
- Held-out set: code/heldset.py, sha256 ab0290f95cc1888a087393545a940e6be133b9392ad9ff838aa5dcceed232b05, written before the engine code, run once after the freeze.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate.
- Remaining for DF139: source map and producer sums on the combined tree, then the gates.
- Nothing pending here. Limits and interfaces are in README.md, further work in IDEAS.md.
