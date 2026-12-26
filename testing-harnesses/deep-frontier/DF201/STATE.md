# DF201 state

- Status: **DF201_READY**. Contributor slot 2 of group DF200-DF203; DF203 integrates, qualifies and publishes. Report: README.md.
- Owner token: df201-6edba7fbab26. Lease RELEASED 2026-12-26T05:03:09Z; renewal stopped.
- Baseline pin: research/next 6bd62120a22fe0c636871e68e6c891da6e4f0436 (DF196_COMPLETE DF197_COMPLETE DF198_COMPLETE DF199_COMPLETE
  DF196_DF197_DF198_DF199_INTEGRATED, all leases released), engine blob 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e.
- Predecessor slot DF197: READY 21404851, released, integrated in the pin. No recovery was needed.
- Scope done: a store's files outside packs mended in place from a metadata generation, which stores without domains now keep beside themselves (section 16j3); recovery files and pieces for archives (section 16j4).
- Invariant: a file that proves itself is never written; a damaged one only if it is then sound as a whole; sound records are never replaced by others.
- Candidate: commit c8ae2cc2e4702b72274dac181d5fed273db9a408; zeros3.go 1e00a517a2d0597013c96a12d0a0845ed403f1ba,
  zeros3_df201_test.go 4e5560234a52deee8bb54cdfc66fca42d0f52d92, zeros3_df201_recovery_test.go 59adb4a66634b41025dbc383d0c7468dc72f93f3. The commit after it changes only this file.
- Also changed: zeros3_df156_test.go (one expectation, raw/tests.txt says why), srcmap.py (two rows), docs OPERATIONS, ARCHITECTURE, ZEROS3_PROTOCOL, BUNDLE_FORMAT, STATUS.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map lines, producer sums (three TestDF45 tests fail until then), test costs (seconds in raw/tests.txt).
- Missed expectations, reported: bytes written (+13 and +28%, later +7 and +14%) and size of the copy in small stores.
- Interfaces and allocations: README.md, "For DF203". Remaining obligations: none.
