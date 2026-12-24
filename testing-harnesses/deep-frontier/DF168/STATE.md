# DF168 state

- Status: DF168_READY. Contributor slot 1 of group DF168/DF169/DF170/DF171. DF171 integrates, qualifies and publishes.
- Owner token: df168-06517b239f9c. Lease RELEASED 2026-12-24T12:37:12Z; renewal stopped.
- Baseline pin: research/next d1a28c22cf0b015fd092b84dac042dd77a237f44 (DF164_COMPLETE DF165_COMPLETE DF166_COMPLETE DF167_COMPLETE
  DF164_DF165_DF166_DF167_INTEGRATED, all leases released), engine blob ca04c184dc20f8353691dccc71b1bb361f26540d.
- Predecessor slot DF164: READY 544fcecc, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 6b713d7e8318fdf32049b5b8177802054d76859f; zeros3.go 48335666975d472f9aa98470e807324f64b04ce4,
  zeros3_df168_test.go cb755c2b655af064c585ff932a16518f37b83aca, zeros3_df155_test.go 6f47463751a2a0c59b04f0674f8cf98cf1370352. The commit after it holds only this file.
- Evidence: raw/tests.txt on that engine. Held-out runs on d819b9fa (frozen, commit 0ec8cb23) and 83e120d6; race, fuzz and planted defects on 83e120d6, which differs from the
  candidate only in what offline repack does. raw/dev.txt on engines before the freeze.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map and producer sums are stale until DF171 regenerates them.
- Taken: no format, store feature, section number, flag or command. Ledger magic ZPF2 (disposable cache), report field trimmed_packs.
- Remaining obligations: none.
