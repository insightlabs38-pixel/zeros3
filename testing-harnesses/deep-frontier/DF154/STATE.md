# DF154 state

- Status: DF154_READY. Contributor slot 3 of group DF152/DF153/DF154/DF155. DF155 integrates, qualifies and publishes.
- Owner token: df154-1accfc22180f. Lease RELEASED 2026-12-23T18:26:04Z; renewal stopped.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, all leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840. DF150 needed no recovery.
- Candidate: zeros3.go 60888df7d6c741fba65cee07192d5b9ee319dc23, zeros3_df154_test.go 74b970c77988f66db6ef8e380d99997335316213.
- Evidence on that source: raw/tests.txt (race: on 100beefc, see there), raw/heldout.txt (second table), raw/reads.txt, raw/scale.txt.
  The first table of raw/heldout.txt ran on 4fd12743; raw/dev.txt and raw/screens.txt on the earlier engines they name.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Taken: envelope magic `ZH2`, store feature `hstack1`.
- Nothing pending. Handoff notes: README.md, "For DF155".
