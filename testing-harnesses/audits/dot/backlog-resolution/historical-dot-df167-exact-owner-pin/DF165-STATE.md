# DF165 state

- Status: DF165_READY. Contributor slot 2 of group DF164/DF165/DF166/DF167. DF167 integrates, qualifies and publishes.
- Owner token: df165-bedf1930da48. Lease RELEASED 2026-12-24T07:57:26Z; renewal stopped.
- Baseline pin: research/next 0ab0dc7fa6a5f21f1a4523e0207c39d30c2da0b4 (DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE DF163_COMPLETE
  DF160_DF161_DF162_DF163_INTEGRATED, all leases released), engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Predecessor slot DF161: READY d2efdb8c, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 2abfba4821fb62f007c582c2e2d903de1f9df53d; zeros3.go cfb8727c024f5caccbb971e0d78d162beb94dc37,
  zeros3_df165_test.go a4c0226dd7150ffdee909e8ec419609144d6ccc3. The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/defects.txt, raw/holdout.*, raw/holdout-life.txt, raw/micro.txt. raw/policies-dev.txt is a simulation on development traces.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map and producer sums are stale until DF167 regenerates them.
- Open for the integrator: TestDF80Readahead/random fails in normal mode on the pin too (README, "For DF167").
- Remaining obligations: none.

