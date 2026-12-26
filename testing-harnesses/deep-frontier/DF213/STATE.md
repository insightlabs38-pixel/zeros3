# DF213 state

- Status: **DF213_READY**. Contributor slot 2 of group DF212-DF215; DF215 integrates, qualifies and publishes. Report: README.md.
- Owner token: df213-9a2e1380d4c5. Lease RELEASED 2026-12-26T19:56:49Z; renewal stopped.
- Baseline pin: research/next b1a0a2941f4ba044a4c4be6a3da3548758357cfb (DF208_COMPLETE DF209_COMPLETE DF210_COMPLETE DF211_COMPLETE
  DF208_DF209_DF210_DF211_INTEGRATED, all leases released), engine blob 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9; both gates clean there (DF211 raw/gate.txt).
- Predecessor slot DF209: COMPLETE, READY and released, published at the pin. No recovery was needed.
- Candidate: commit 4540fcae895e1f5fbcb94bc55c733587d488f639; zeros3.go 475524f818fea9a16ea980bc8b5e4d8939755856, zeros3_df213_test.go 3ad41a3b275d74e3aebac061c571357e19545b85. The commit after it holds only this file.
- Held-out rounds ran on engine 377623f775d017e8ebc9446d9dca37e63830452d. Later changes: a column that the path names, too, is judged by both; a footer's nan_count is used.
- Also changed: srcmap.py (one row), docs OPERATIONS, ARCHITECTURE, ZEROS3_PROTOCOL, STATUS, STDLIB; testdata/df213; one fixture line of zeros3_df205_test.go.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map, producer sums (TestDF45 fails until then), test costs (raw/tests.txt).
- Held-out expectations missed, reported: the time of a lookup on loopback, a window over INT96 times, the size of facts for titles.
- Interfaces and allocations: README.md, "For DF215". Remaining obligations: none.
