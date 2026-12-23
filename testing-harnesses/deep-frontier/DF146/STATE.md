# DF146 state

- Status: DF146_READY. Contributor slot 3 of group DF144/DF145/DF146/DF147. DF147 integrates, qualifies and publishes.
- Owner token df146-9cd62e469cbf: lease RELEASED 2026-12-23T06:29:43Z.
- Baseline pin: research/next f668c49236441474132e17cf0bc7d65d3a42db9d (DF140 to DF143 complete), engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.
- Candidate: zeros3.go 3b1721d1b97530735cb7bf70b25cab0681c8b37a, zeros3_df146_test.go 8d62beac375c0ffa4eb5ef102a7e24696c2ae44f,
  zeros3_df146_snapshot_test.go a69214b33457e01f326443ee72433c19b8b0b05b, zeros3_df143_test.go 7d05fa0cff0714ed78b9151b0d377ab4f46b1fac.
- Evidence: raw/tests.txt (112 named tests in both storage modes, 20 with -race, 10 deliberate defects), raw/holdout.md, raw/lookup.txt, raw/compat.txt.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Handoff notes for DF144, DF145 and DF147: README.md, "For DF147".
