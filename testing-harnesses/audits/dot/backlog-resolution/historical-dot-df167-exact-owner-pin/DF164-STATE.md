# DF164 state

- Status: DF164_READY. Contributor slot 1 of group DF164/DF165/DF166/DF167. DF167 integrates, qualifies and publishes.
- Owner token: df164-880ed668dc46. Lease RELEASED 2026-12-24T08:18:09Z; renewal stopped.
- Baseline pin: research/next 0ab0dc7fa6a5f21f1a4523e0207c39d30c2da0b4 (DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE
  DF163_COMPLETE DF160_DF161_DF162_DF163_INTEGRATED, all leases released), engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Predecessor slot DF160: READY 55ca3522, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 3612e576c7b0141320c81a8746358e0e1cfcdab5; zeros3.go e02f6312b67e7d81c70bf2a39c9a897dc5139ec1, zeros3_df164_test.go ede901266200851f03518dd68c8b4356c8cc87dc.
  The commits after it hold only this file and one corrected number in README.md.
- Evidence on that engine: raw/tests.txt, raw/defects.txt, raw/export.md, local rows of raw/warm.txt. Reads, load and fees ran on commit 3a0f4847
  (engine a3cf2a2b), which lacks only the plan in codeBundleChunks; sweeps on development engines before it.
- Known: TestDF80Readahead/random fails in normal mode here and on the pin (raw/tests.txt).
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Taken: no section number, feature, flag, command or format.
- Remaining obligations: none. Handoff notes: README.md, "For DF165, DF166 and DF167".

