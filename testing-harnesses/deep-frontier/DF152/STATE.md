# DF152 state

- Status: DF152_READY. Contributor slot 1 of group DF152/DF153/DF154/DF155. DF155 integrates, qualifies and publishes.
- Owner token: df152-9804e44fe1fe. Lease RELEASED 2026-12-23T18:40:03Z; renewal stopped.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, all leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840.
- Predecessor slot DF148 was READY, released and merged in the pin. No recovery was needed.
- Candidate: commit 6171f27032adf8bb7ecc012391afdaf76d5a7415; zeros3.go ba3c49addc918b6e4287e0fe1c793dec675ee94c, zeros3_df152_test.go 5fb11cf1b406dc1ad209c1917d41be315cd544f8.
  Changed fixtures: zeros3_b6_test.go b7fa8e58d321, zeros3_b7_test.go 2900e4f32403, zeros3_df137_test.go 884549734fbe. The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/server.txt (second table), raw/held2.txt, raw/compat.txt. raw/held.txt, raw/plans.txt and raw/dev.txt name the earlier engines they ran on.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none. Handoff notes: README.md, "For DF155".
