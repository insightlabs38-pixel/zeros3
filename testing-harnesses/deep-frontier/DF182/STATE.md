# DF182 state

- Status: DF182_READY. Contributor slot 3 of group DF180/DF181/DF182/DF183. DF183 integrates, qualifies and publishes.
- Owner token: df182-9bef273db91c. Lease RELEASED 2026-12-25T04:08:30Z; renewal stopped.
- Baseline pin: research/next 7eb1be4889a1bdf8731abfcde0f8b5b5a032c772 (DF176_COMPLETE DF177_COMPLETE DF178_COMPLETE DF179_COMPLETE
  DF176_DF177_DF178_DF179_INTEGRATED, all leases released), engine blob 63c6aa212c9b0c1e1787db09a326f83eff832246.
- Predecessor slot DF178: READY 6a4ce5a3, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 9ccf025dd36e27e2d95bdb19df9f05d4f255a583; zeros3.go f4830a8980b0144213dd4df4e7ab3f25234097e8,
  zeros3_df182_test.go 452930619570479c23d9c9f7a16275d6f78668bd. The commit after it holds only this file.
- Also changed: STATUS.md, docs/{ARCHITECTURE,OPERATIONS,ZEROS3_PROTOCOL}.md; tests of DF49, DF82, DF89, FB02 and the show test (raw/tests.txt, 5).
- Evidence on that engine: raw/tests.txt 1-3, raw/defects.txt, raw/million.txt, the last part of raw/pairs.txt. Held-out set 1 ran on engine 55d09df7, set 2 on de3e7c69.
- Taken: section 16zk, store feature snapcatalogs, FORMAT field snapshot_catalogs, magics ZSCR and ZSN1, root_transfer kind catalog, environment ZEROS3_SNAPSHOT_CATALOGS.
- Not regenerated: source map lines (srcmap.py needs a line for 16zk), rgProducerSource. TestDF45ProducerIdentity fails until then. Seconds of the 11 new tests: raw/tests.txt.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none.
