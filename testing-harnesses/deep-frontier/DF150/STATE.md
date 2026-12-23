# DF150 state

- Status: DF150_READY. Contributor slot 3 of group DF148/DF149/DF150/DF151. DF151 integrates, qualifies and publishes.
- Owner token: df150-ab542cf0df88. Lease RELEASED 2026-12-23T11:44:31Z; renewal stopped.
- Baseline pin: research/next 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE
  DF144_DF145_DF146_DF147_INTEGRATED, all leases released), engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d. DF146 needed no recovery.
- Candidate: zeros3.go 0a8fb181591c299b00dbd9bf586270eab7b56da3, zeros3_df150_test.go e7421e60a1bc22fd690ec6a7dbe9aa5a037e39d2,
  zeros3_df150_store_test.go 5d66417df07804a9b780af3413b0e313f0b1d36c.
- Evidence on that source: raw/tests.txt (58 named tests in both storage modes, race, fuzz, 12 planted defects), raw/hold2.md (second held-out
  run). raw/hold1.md and raw/dev.md ran on the earlier engines they name.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Taken: store feature and directory `filetrees`, extension .zft, magics `ZS3FTREE`, `ZFN1`, `ZS3BFTR1`, command `tree`, root kind `filetree`.
- Nothing pending. Handoff notes: README.md, "For DF151".
