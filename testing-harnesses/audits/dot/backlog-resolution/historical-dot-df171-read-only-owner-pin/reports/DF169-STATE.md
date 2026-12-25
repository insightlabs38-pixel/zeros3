# DF169 state

- Status: DF169_READY. Contributor slot 2 of group DF168/DF169/DF170/DF171. DF171 integrates, qualifies and publishes.
- Owner token: df169-da51ef250c43. Lease RELEASED 2026-12-24T14:40:01Z; renewal stopped.
- Baseline pin: research/next d1a28c22cf0b015fd092b84dac042dd77a237f44 (DF164_COMPLETE DF165_COMPLETE DF166_COMPLETE DF167_COMPLETE
  DF164_DF165_DF166_DF167_INTEGRATED, all leases released), engine blob ca04c184dc20f8353691dccc71b1bb361f26540d.
- Predecessor slot DF165: READY aa507488, lease released, merged in the pin. No recovery was needed.
- Candidate: commit e7775247818f0cf6076437f87d83ee3e9a7f700f; zeros3.go 581991980fc4095d96f8624f4c2c4c4c745f193d, zeros3_df169_test.go 85424a1afd2ed6a2de1cf52f30cd0f0a78bacd3b,
  zeros3_df21_locator_linux_test.go cfda809ea34c935f3971d36f1016ffcd9365aa92. The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/defects.txt, raw/final.*, raw/compat.txt. raw/holdout.* and raw/holdout2.* are on the two engines before it, as the README says.
- Taken: run file magic ZSLRUN02 (derived data). No store feature, section number, route, command or flag.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map and producer sums are stale until DF171 regenerates them.
- Remaining obligations: none.
