# DF205 state

- Status: **DF205_READY**. Contributor slot 2 of group DF204-DF207; DF207 integrates, qualifies and publishes. Report: README.md.
- Owner token: df205-3ee8da991d08. Lease RELEASED 2026-12-26T09:18:20Z; renewal stopped.
- Baseline pin: research/next ae0cc03af3cb84f90287afda880d2e6692c42d1b (DF200_COMPLETE DF201_COMPLETE DF202_COMPLETE DF203_COMPLETE
  DF200_DF201_DF202_DF203_INTEGRATED, all leases released), engine blob 9cb43f3406708eaf6931edd6bacb4a437a1b434d.
- Predecessor slot DF201: COMPLETE, READY and released, published at the pin. No recovery was needed.
- Scope done: views, durable leased read sessions over one cut of buckets, volumes and trees, with S3 names, reads across members and online copies (section 16zx).
- Candidate: commit 1a49546b0b8148be0a2142a0dcb30367b9060f80; zeros3.go 1aa2a78169f2865caf1bc08e6e5496d8078b8b3f, zeros3_df205_test.go ce8ecef621da39d7b05cc62e25568181eaebd8cf. The commit after it holds only this report.
- Also changed: srcmap.py (one row), docs OPERATIONS, ARCHITECTURE, ZEROS3_PROTOCOL, STATUS. No existing test or fixture was changed.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: producer sums (three TestDF45 tests fail until then), test costs (seconds in raw/tests.txt).
- Missed expectation, reported and mended after the fact: time to open a view of a large prefix (raw/scale.txt).
- Interfaces and allocations: README.md, "For DF207". Remaining obligations: none.
