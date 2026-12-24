# DF176 state

- Status: DF176_READY. Contributor slot 1 of group DF176/DF177/DF178/DF179. DF179 integrates, qualifies and publishes.
- Owner token: df176-f00c04a2bedc. Lease RELEASED 2026-12-24T23:19:27Z; renewal stopped.
- Baseline pin: research/next 6aa24f0474e6dbc7a7305a7be34dfd2f2dc9a2b2 (DF172_COMPLETE DF173_COMPLETE DF174_COMPLETE DF175_COMPLETE
  DF172_DF173_DF174_DF175_INTEGRATED, all leases released), engine blob f08b0fa83e115777a385549fbd483caec238d328.
- Predecessor slot DF172: READY fd8e63f5, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 8520ead86cf039089db52a74dcce48be7cc7c72e; zeros3.go aa95f9e3faf38c7780d4f4dbf8af8976abc1b418, zeros3_df176_test.go 0f188c5f7c381fd9673c739f437ca1d60fb4fc64.
  Also changed: STATUS.md, docs/ARCHITECTURE.md, docs/OPERATIONS.md, docs/ZEROS3_PROTOCOL.md, testing-harnesses/z4/c1/srcmap.py (one row), testdata/df176. The commit after it holds only this file.
- Evidence: raw/tests.txt, raw/defects.txt on that engine. The held-out runs are of engine ce7a2983c2ea253ce1cb69a38a6f500c3641fbe0 (frozen at 04992362, before the data);
  the candidate differs from it in the delta writer's extent requests and in giving up foreign compressors (raw/posthoc.txt).
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map lines and producer stamp are stale until DF179 regenerates them.
- Taken: section 16zg, command `image`, store feature `volnotes`, volume root version 3, `GET changes`, `POST clone`, `write?vector=1`, `publish?note=1`, testdata/df176. Interfaces: README, last section.
- Remaining obligations: none.
