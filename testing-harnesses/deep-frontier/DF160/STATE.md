# DF160 state

- Status: DF160_READY. Contributor slot 1 of group DF160/DF161/DF162/DF163. DF163 integrates, qualifies and publishes.
- Owner token: df160-eb4fa997be61. Lease RELEASED 2026-12-24T02:07:08Z; renewal stopped.
- Baseline pin: research/next a09ef74d6b356fcd7e999af3d781603c6b284339 (DF156_COMPLETE DF157_COMPLETE DF158_COMPLETE
  DF159_COMPLETE DF156_DF157_DF158_DF159_INTEGRATED, all leases released), engine blob 6e979bc3fb2b6cc7b3405e43341d73991972dd74.
- Predecessor slot DF156: READY fa3e0e6c, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 6db8c23d5f4612f1f12de7e1587b3c9ec13e2e8e; zeros3.go 457da27da020df008b8ee1ecb9df456a4daa9fdc, zeros3_df160_test.go d859982009995d5efff545bdb13fb2db2856ce95.
  The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/oracle.txt (first three lines), raw/workflow.txt, raw/bench.jsonl, raw/memory.txt. The fuzz run, raw/defects.txt, raw/inline-ab.jsonl and the
  other oracle seeds ran on engines shortly before it; the files say so.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Taken: section number 16z3, command `nbd`, flags `serve -nbd` and `-nbd-write`, `POST /_zeros3/v1/volume/publish?volume=`. No store feature, magic or file.
- Remaining obligations: none. Handoff notes: README.md, "For DF161, DF162 and DF163".
