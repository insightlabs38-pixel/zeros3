# Exact unchanged-owner compile reuse for two independent references
3812 and 3815 both use unmodified DF235 owner 1baf52aba7b0f17a40d9b176629462465becff13 and exact independently preserved test files. Prepare identical actual producers; compile one private test binary with unique test and helper declarations, each test run in a distinct fresh sequential process so 3812's test-clock override and 3815's allocation controls cannot contaminate each other's state. Copy exact full input and binary identities into each receipt. If shared compile is unavailable or any prior result exists, individual runners remain fallback. No production source change, combined patch, or accepted count.

3821 added before execution: same unchanged owner, distinct helper declarations, exact test bytes pinned, separate process and standalone fallback. Avoid one additional full native compile; queue1459 already contains the individual backup.

Actual exact-owner shared compile108s, all three individual processes0; complete receipt and common test binary SHA preserved. No combined source patch or accepted count.
