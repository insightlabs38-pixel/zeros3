# DF177 state

- Status: DF177_READY. Contributor slot 2 of group DF176/DF177/DF178/DF179. DF179 integrates, qualifies and publishes.
- Owner token: df177-187633430834. Lease RELEASED 2026-12-24T22:48:55Z; renewal stopped.
- Baseline pin: research/next 6aa24f0474e6dbc7a7305a7be34dfd2f2dc9a2b2 (DF172_COMPLETE DF173_COMPLETE DF174_COMPLETE DF175_COMPLETE
  DF172_DF173_DF174_DF175_INTEGRATED, all leases released), engine blob f08b0fa83e115777a385549fbd483caec238d328.
- Predecessor slot DF173: READY f415913d, lease released, merged in the pin. No recovery was needed.
- Candidate: commit c841d1e03e9bb603cb603eac91ebb4b4fbc02123; zeros3.go a342db94b4a7f39e2cbfccb214b1ff55a3a3329e, zeros3_df177_test.go 3218466f37de2658635e8a4d09626ff257d1eb81. The commit after it holds only this file.
  Also changed: STATUS.md, docs/ARCHITECTURE.md, docs/OPERATIONS.md, docs/ZEROS3_PROTOCOL.md, testing-harnesses/z4/c1/srcmap.py.
- **Published defect, fixed here:** appends could store a chunk under a wrong digest (DF143 on; README, first paragraph). Commits e3d4d862 and 331e3daa belong together.
- Taken: section 16zg, command stream, /_zeros3/v1/ranges, discovery field ranges. No store format, feature or flag of an existing command.
- Source map and producer stamp are those of this engine alone; DF179 regenerates them. Times of the 12 new tests are in raw/tests.txt; costs were not added to the registry.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none.
