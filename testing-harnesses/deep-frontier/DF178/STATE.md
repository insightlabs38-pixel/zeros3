# DF178 state

- Status: DF178_READY. Contributor slot 3 of group DF176/DF177/DF178/DF179. DF179 integrates, qualifies and publishes.
- Owner token: df178-cb4792a078c4. Lease RELEASED 2026-12-24T22:34:07Z; renewal stopped.
- Baseline pin: research/next 6aa24f0474e6dbc7a7305a7be34dfd2f2dc9a2b2 (DF172_COMPLETE DF173_COMPLETE DF174_COMPLETE DF175_COMPLETE
  DF172_DF173_DF174_DF175_INTEGRATED, all leases released), engine blob f08b0fa83e115777a385549fbd483caec238d328.
- Predecessor slot DF174: READY 0cd682f5, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 0fade7531c5ee42dd9f90787dd0ee1833f139821; zeros3.go 9a33335948b5323782fef604ca8dc74df2d9b8db,
  zeros3_df178_test.go b4a4983f96f76af37250762719896b3997835cab. The commit after it holds only this file.
- Also changed: S3_COMPAT.md, STATUS.md, docs/{OPERATIONS,ARCHITECTURE,ZEROS3_PROTOCOL}.md, one line of z4/c1/srcmap.py.
- Evidence on that engine: raw/tests.txt, raw/reads.txt, raw/holdout.txt B-E. Part A ran on engine e71387c4 and says so.
- Taken: section 16zg, route /_zeros3/v1/checkpoint, bucket names tree-UUID[-GEN], discovery field tree_objects, directory attribute user.zeros3.generation. No store format, store feature or flag of serve.
- Not regenerated: source map lines, rgProducerSource (no producer's sum changes). TestDF45ProducerIdentity fails until then. Seconds of the 9 new tests: raw/tests.txt.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none.
