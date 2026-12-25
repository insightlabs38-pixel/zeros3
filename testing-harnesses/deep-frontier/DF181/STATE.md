# DF181 state

- Status: DF181_READY. Contributor slot 2 of group DF180/DF181/DF182/DF183. DF183 integrates, qualifies and publishes.
- Owner token: df181-c8059d28bff9. Lease RELEASED 2026-12-25T03:40:05Z; renewal stopped.
- Baseline pin: research/next 7eb1be4889a1bdf8731abfcde0f8b5b5a032c772 (DF176_COMPLETE DF177_COMPLETE DF178_COMPLETE DF179_COMPLETE
  DF176_DF177_DF178_DF179_INTEGRATED, all leases released), engine blob 63c6aa212c9b0c1e1787db09a326f83eff832246.
- Predecessor slot DF177: READY ae226f0b, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 8339d0947916c51ef832d07f0640ce5ce1e5e7d2; zeros3.go 59fab96710ea88859f51eee995fa2894d9f64092, zeros3_df181_test.go 3c289f3aec34c685d1c2b676015167671eb786e4,
  zeros3_df163_test.go fa228eaf6a8ed1851d1701e560d19fd24ae35102. The commit after it holds only this file.
  Also changed: STATUS.md, docs/ARCHITECTURE.md, docs/OPERATIONS.md, docs/ZEROS3_PROTOCOL.md, testing-harnesses/z4/c1/srcmap.py.
- Held-out runs: engine c8f69ea30398319362d672629f2acba9450b059c (commit f7041b51); what changed after them is named in the README.
- **For the gates:** TestDF179GroupLifecycle fails in about 8% of runs on the pin (stream verify, DF177); fixed here. Without this branch it can fail authority.
- Taken: section 16zk, command replica, /_zeros3/v1/root/check and /root/mend, discovery field replica. No store format, feature or flag of an existing command.
- Source map and producer stamp are those of the pin; DF183 regenerates them. Times of the 10 new names are in raw/tests.txt; costs were not added to the registry.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none.
