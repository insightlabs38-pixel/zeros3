# DF149 state

- Status: DF149_READY. Contributor slot 2 of group DF148/DF149/DF150/DF151. DF151 integrates, qualifies and publishes.
- Owner token df149-db368298f569: lease RELEASED 2026-12-23T11:19:28Z; renewal stopped.
- Baseline pin: research/next 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE
  DF144_DF145_DF146_DF147_INTEGRATED, all leases released), engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d. Recovery of DF145 was not needed.
- Candidate: source commit 6746fd475e018b48ac6d413831294fdf43da233e; zeros3.go 5d77c47f31c44354b9d4144778923e4d5e6e3675, zeros3_df149_test.go 2a6c1f448ed3f859c2a7ec83460c08551f5b5411. The commit after it holds
  only this report, receipts and lab scripts.
- Evidence: raw/tests.txt, raw/oracle.txt, raw/defects.txt, raw/lab.txt, raw/client-bench.txt, raw/compat.txt, all on those blobs.
- Known failing until derived data is regenerated: TestDF45ProducerIdentity (stale source hash only).
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none. Handoff notes: README.md, "For DF151 and DF160".
