# DF225 state

- Status: **DF225_READY**. Contributor slot 2 of group DF224-DF227; DF227 integrates, qualifies and publishes. Report: README.md.
- Owner token: df225-ad6c59dacc5a. Lease RELEASED 2026-12-27T08:36:47Z; renewal stopped.
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE
  DF220_DF221_DF222_DF223_INTEGRATED, all leases released; FF from eaaea2a8). Tested source 82ee840a634fd01462f0507af8aafb545572fc82,
  engine blob ac32978f4668135edb6a7102af576b2c78bcff34. Gates there (DF223 raw/gate.txt): authority clean 1079 s; fast failed once on TestProbe
  (fixed in the test at 82ee840a, rerun passed; fast not rerun whole). Not a clean fast gate.
- Predecessor slot DF221: COMPLETE, READY c2cc09a0 and released, published at the pin. No recovery was needed.
- Candidate: commit a04b1be578a36857cefe852d844024fb93d48550; zeros3.go 79165aa0514d6d05751567c5516251ca467f9c43, zeros3_df225_test.go 2d8e53f6bb2739dba28caf5e0dee3d889a521cce,
  zeros3_df225_lab_test.go 6bed9d37dcdca80576495b1539b7b4f1d56e6783 (build tag df225lab). The commit after it holds only this file.
- Focused tests on the candidate's source: raw/tests.txt (56 tests, both modes, race, fuzz). Lab rounds A/B/C: raw/lab.txt; C8 ran this engine's
  code but for the default block size, which the lab set to the same 8 KiB. Planted defects: raw/defects.txt, on the
  development engine of 63424e03 with the bound on a set's count (32 KiB blocks); not repeated after the JSON scan, the separate id set and 8 KiB blocks.
- Supplementary (DF204 live graph discrepancy): diagnosed and fixed (graphMark counts the scan's snapshot cut), raw/graph.txt.
- Also changed: srcmap.py (one row), docs OPERATIONS, ARCHITECTURE, ZEROS3_PROTOCOL, STATUS. The development file zeros3_state_dev.go of the
  active checkpoints is gone; its content is section 16zh2.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map, producer sums
  (TestDF45ProducerIdentity fails until then), test costs (timings in raw/tests.txt).
- Interfaces: README.md, "For DF227". Remaining obligations: none.
