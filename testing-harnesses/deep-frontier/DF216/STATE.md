# DF216 state

- Status: **DF216_READY**. Contributor slot 1 of group DF216-DF219; DF219 integrates, qualifies and publishes. Report: README.md.
- Owner token: df216-d837493cf81f. Lease RELEASED at DF216_READY; renewal stopped.
- Baseline pin: research/next 3d9d7c5f30e5a73841e6654bff88e65ea6563f64 (DF212_COMPLETE DF213_COMPLETE DF214_COMPLETE DF215_COMPLETE
  DF212_DF213_DF214_DF215_INTEGRATED, all leases released), engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156. Both gates clean on its source 980a08ff (DF215 raw/gate.txt).
- Predecessor slot DF212: READY c1d3175d, released, integrated in the pin. No recovery needed.
- Candidate: commit 506fc43f5d0c8455d187832624929bc0f6865e84; zeros3.go e38123fbc36aea7dab45fd8483e1f3e4aab02909, zeros3_df216_test.go 1ec0e64790b3cfc2fdbb972821bcfcc2d183e79a. The commit after it changes this file only.
  Held-out runs used the engine frozen at 78bd0d43 (9274e2de); raw/confirm*.jsonl the final one.
- Also changed: STATUS.md, docs ARCHITECTURE, OPERATIONS, ZEROS3_PROTOCOL, testing-harnesses/z4/c1/srcmap.py (one row). No test of others changed.
- **Taken:** section 16zi2, group parameters of /_zeros3/v1/checkpoint, error NoSuchGroup, discovery checkpoint_groups 1, DELETE of the checkpoint path for owners,
  commands checkpoint group and fetch. No store feature, root version, journal record or stored state.
- Not run, by assignment: scripts/validate.sh fast and authority. Not regenerated: rgProducerSource (three TestDF45 tests fail until then), source map lines,
  test costs (seconds in raw/tests.txt).
- Interfaces: README.md, "For DF219". Remaining obligations: none.
