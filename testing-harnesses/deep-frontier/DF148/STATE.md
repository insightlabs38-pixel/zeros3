# DF148 state

- Status: DF148_READY. Contributor slot 1 of group DF148/DF149/DF150/DF151. DF151 integrates, qualifies and publishes.
- Owner token: df148-283b8566d9cf. Lease released 2026-12-23T12:08:02Z; renewal stopped.
- Baseline pin: research/next 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE
  DF144_DF145_DF146_DF147_INTEGRATED, all leases released), engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d.
- Predecessor slot DF144 is READY (e7cd37f2), released and merged in the pin. No recovery was needed.
- Candidate: commit 488892c527b55c1cc8bae006006442feb72cf75f; zeros3.go 712fa3e6d30a2120a8aca132d74e14d67150c549, zeros3_df148_test.go
  ce4558d328cb86a36df769bca58e0042d73b6f91, zeros3_df140_test.go 4cb016c06d5ec0e5a2dd1ccdeee6a1a576d44fc1. The commit after it holds only this file.
- Evidence on that source: `raw/tests.txt` (31 named tests in both modes, race, fuzz, planted defects) and the last line of `raw/share.jsonl`.
  The measurements in `raw/hold.*`, `scale.txt` and `mark.txt` ran on engine 9b26e734, which differs only inside `VolumeImportObject`.
- Not run: validate.sh fast and authority, any broad suite (DF151's gates).
- For DF151: README, last section. `TestDF45ProducerIdentity` needs the regenerated `rgProducerSource`; six new tests have no recorded cost.
- Nothing pending in this assignment.
