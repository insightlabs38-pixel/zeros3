# DF180 state

- Status: DF180_READY. Contributor slot 1 of group DF180/DF181/DF182/DF183. DF183 integrates, qualifies and publishes.
- Owner token: df180-14c147d41a0e. Lease RELEASED 2026-12-25T03:41:00Z; renewal stopped.
- Baseline pin: research/next 7eb1be4889a1bdf8731abfcde0f8b5b5a032c772 (DF176_COMPLETE DF177_COMPLETE DF178_COMPLETE DF179_COMPLETE
  DF176_DF177_DF178_DF179_INTEGRATED, all leases released), engine blob 63c6aa212c9b0c1e1787db09a326f83eff832246.
- Predecessor slot DF176: READY 7bdca05b, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 074b5945ed811e6d94b3e668f488df421d85a152; zeros3.go e43cef2f1010b0824c29c710624be1f84dd186c0, zeros3_df180_test.go 536dca13a93ed157c21d4b3a55d7287861ed3444.
  Also changed: STATUS.md, docs/ARCHITECTURE.md, docs/OPERATIONS.md, docs/ZEROS3_PROTOCOL.md, testing-harnesses/z4/c1/srcmap.py (one row). The commit after it holds only this file.
- Evidence: raw/tests.txt, raw/defects.txt, raw/cli.txt on that engine. The held-out runs are of engine 38338ca7968963f82e9f55c365a7a8f3ed38a47f; raw/engines.txt compares the two.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map lines and producer stamp are stale until DF183 regenerates them.
- Taken: section 16zk, command `pool`, `POST /_zeros3/v1/pool`, discovery field `pool`, bucket name `zeros3-pool`. No store feature or format. Interfaces: README, last section.
- Remaining obligations: none.
