# DF228 state

- Status: DF228_READY. Contributor slot 1 of group DF228-DF231; DF231 integrates, qualifies and publishes.
- Owner token: df228-80319b0901e6. Lease RELEASED 2026-12-27T12:25:52Z (claimed 2026-12-27T09:17:58Z, last renewed 11:34:30Z).
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58, engine blob e53ae50caa87e9a1232c86e26fa788751562dcb4
  (source 4c1aa793). Predecessor slot DF224: READY caadbcf1, released, integrated in the pin.
- Candidate: 63bbe2d9c37bd2ab86d4a19f14eab6696235cbfa, zeros3.go f79475dcd523af55c0faf73200e37e6ca54497f7,
  zeros3_df228_test.go cd09b894d33af1bc942ac3663bf044c0a2cdf0db. The READY commit adds only the report, raw and this state.
- Selected (recorded before code): a quorum-confirmed register of committed generations over a fixed membership,
  CASPaxos-style, section 16zl2, `POST /_zeros3/v1/decision`, `zeros3 decide`, Go `DecisionClient`. Alternatives in README.
- Supplementary: versioned buckets in object transactions, J2 with root transactions, sessions and writable mounts in root
  transactions: all done (README).
- Evidence: raw/tests.txt (74 focused, native and retired), raw/race.txt, raw/fuzz.txt, raw/defects.txt (13 of 13), raw/lab.jsonl.
- No validate.sh gate run by assignment. Remaining obligations: none (integrator regenerates source map and producer sums).
