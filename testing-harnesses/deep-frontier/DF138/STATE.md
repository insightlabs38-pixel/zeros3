# DF138 state

- Status: DF138_READY. Contributor slot 3 of group DF136/DF137/DF138/DF139. DF139 integrates, qualifies and publishes.
- Owner token df138-9f680a21e390: lease released 2026-12-22T22:55:42Z, renewal stopped. This branch stays as it is for DF139.
- Baseline pin: research/next 6a8f18084021014b79f5b379c56c77554baa746e (DF132_COMPLETE DF133_COMPLETE DF134_COMPLETE DF135_COMPLETE
  DF132_DF133_DF134_DF135_INTEGRATED, all four leases released), engine blob 09f279f0e8ef237400e423185b922abaf96ff9e2. No recovery was needed.
- Candidate engine blob (zeros3.go): 1ff1fcddd5c8855f772d65eaa76bf6e91acb1554. The confirmation set, focused suites and race ran on 310d618ffc456c2b0fe6d0e73453ac7648285f44 (commit c62e78a1);
  one comment differs. Held-out sets 1 and 2 ran on freeze 1 (commit 849feaf0); the deep set failed on CPU there and is development data.
- Allocated here: envelope magic `ZH1`, store feature `jhist1`, plan-cache kind `J`, program class `rgProgJoint`.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate.
- Remaining for DF139: source map and producer sums on the combined tree, then the gates.
- Nothing pending here. Limits and interfaces are in README.md, further work in IDEAS.md.
