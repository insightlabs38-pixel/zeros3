# DF184 state

- Status: DF184_READY. Contributor slot 1 of group DF184/DF185/DF186/DF187. DF187 integrates, qualifies and publishes.
- Owner token: df184-6bd5abe901d9. Lease RELEASED 2026-12-25T08:43:30Z; renewal stopped.
- Baseline pin: research/next a0aeb32a4681c0bf60b7ec7102d50190fdcaf7b2 (DF180_COMPLETE DF181_COMPLETE DF182_COMPLETE DF183_COMPLETE
  DF180_DF181_DF182_DF183_INTEGRATED, all leases released), engine blob dcbaf79327671f8c20b13daad7812cee6402e692.
- Predecessor slot DF180: READY f90d918d, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 135c4c9d6d096f34a623397f5b5896511c9652b9; zeros3.go 232f2b35d66de4619e52de8dedd791d168752934,
  zeros3_df184_test.go e3d9c2e20e879b4d8379e4fc0d1b6e633a0cf5f6. The commit after it holds only this file.
- Also changed: STATUS.md, docs/{ARCHITECTURE,OPERATIONS,ZEROS3_PROTOCOL}.md, testing-harnesses/z4/c1/srcmap.py (one row).
- Taken: section 16zn, command owner, /_zeros3/v1/owner, path prefix /_zeros3/owner/, discovery fields owners and owner, tree IDs 7a336f77-*-8*. No store format, feature or root kind.
- **For the group:** a commit group too large for one publication unit failed whole on the pin (DeleteObjects of 1000 long keys); fixed here in runRootGroup.
- Not regenerated: source map lines, rgProducerSource (TestDF45ProducerIdentity fails until then). Seconds of the 8 new tests: raw/tests.txt; costs were not added to the registry.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none.
