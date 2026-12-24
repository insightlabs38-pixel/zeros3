# DF162 state

- Status: DF162_READY. Contributor slot 3 of group DF160/DF161/DF162/DF163. DF163 integrates, qualifies and publishes.
- Owner token: df162-4946c7727f00. Lease RELEASED 2026-12-24T02:43:47Z; renewal stopped.
- Baseline pin: research/next a09ef74d6b356fcd7e999af3d781603c6b284339 (DF156_COMPLETE DF157_COMPLETE DF158_COMPLETE DF159_COMPLETE
  DF156_DF157_DF158_DF159_INTEGRATED, all leases released), engine blob 6e979bc3fb2b6cc7b3405e43341d73991972dd74.
- Predecessor slot DF158: READY 00efcf4a, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 909804aa21e51b6b6e73df4bd7b10f847ed06602; zeros3.go df17432d32be9090d9fe46f87fecf0affc89f3a1,
  zeros3_df162_test.go c1677a9729453b7b1fcdff4fddaf0223d9bf75a3. The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/reads.txt, raw/holdout2.txt. raw/holdout1.txt and raw/dev.txt ran on 5455714b, which lacks only the
  shared pass of a restore (exportWoven); saves and stored bytes are the same code.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none. Handoff notes: README.md, "For DF163".
