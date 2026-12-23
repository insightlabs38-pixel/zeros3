# DF153 state

- Status: DF153_READY. Contributor slot 2 of group DF152/DF153/DF154/DF155. DF155 integrates, qualifies and publishes.
- Owner token df153-a28e5854ccb9: lease RELEASED 2026-12-23T16:39:44Z; renewal stopped.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840.
- Predecessor DF149: READY ae17ef13, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 1a609f3512f771cf21688accd72353dac291fff8; zeros3.go 6b0ed8a287a488bf45f34b49e0e603caa48795c6, zeros3_df153_test.go 05a37defa2f1dd12edfdb8bc2f094efc11bbc6a5.
  The commit after it holds only this file.
- Measured and tested on zeros3.go 309be2e333cb0d49b7c207e30144958bd73585bd (commit f8fd539a), which differs in the source map comment only.
- Evidence: raw/holdout.txt, raw/proofs.txt, raw/import.txt, raw/dev.txt, raw/tests.txt, raw/defects.txt.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none. Handoff notes: README.md, "Invariants" and "Handoff".
