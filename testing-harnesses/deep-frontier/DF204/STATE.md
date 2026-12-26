# DF204 state

- Status: **DF204_READY**. Contributor slot 1 of group DF204-DF207; DF207 integrates, qualifies and publishes. Report: README.md.
- Owner token: df204-3f63208849a3. Lease RELEASED 2026-12-26T09:47:53Z; renewal stopped.
- Baseline pin: research/next ae0cc03af3cb84f90287afda880d2e6692c42d1b (DF200_COMPLETE DF201_COMPLETE DF202_COMPLETE DF203_COMPLETE
  DF200_DF201_DF202_DF203_INTEGRATED, all leases released), engine blob 9cb43f3406708eaf6931edd6bacb4a437a1b434d. Both gates clean there (DF203 raw/gate.txt).
- Predecessor slot DF200: READY e106a28c, released, integrated in the pin. No recovery needed.
- Candidate: commit ac5aa4e5347ffb5f5617676c14a82e4012f32ba2; zeros3.go 9298c6163af873cdf9233574e204a0cfc5005a40, zeros3_df204_test.go 885dcb75ad535c0bdba5016479d22aece1a335e6. The commit after it changes this file only.
- Also changed: zeros3_df188_test.go (one expectation, raw/tests.txt says why), srcmap.py (one row), docs PROTOCOL, ARCHITECTURE, OPERATIONS, STATUS.
- **Taken:** section 16zx, store feature `roottxn`, transaction version 2, row kind 16, `journal/roots-<uuid>.zrp` (`ZRP1`).
- Not run, by assignment: scripts/validate.sh fast and authority. Not regenerated: source map lines, producer sums (TestDF45ProducerIdentity fails until then), test costs (seconds in raw/tests.txt).
- Interfaces: README.md, "For DF207". Remaining obligations: none.
