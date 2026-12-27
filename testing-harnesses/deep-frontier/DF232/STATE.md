# DF232 state

- Status: DF232_READY. Contributor slot 1 of group DF232-DF235; DF235 integrates, qualifies and publishes.
- Owner token: df232-21c1859c5280. Lease RELEASED 2026-12-27T14:51:03Z (claimed 2026-12-27T13:13Z, renewed by every checkpoint).
- Baseline pin: research/next 7db1c913ced50870e3048604b6803d92802b3aa4 (DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE
  DF228_DF229_DF230_DF231_INTEGRATED, all leases released; DF231 gates fast PASS 201 s, authority PASS 1020 s on 9f5c2e63).
- Predecessor slot DF228: DF228_READY 974402e7, released, integrated in the pin. No recovery needed.
- Candidate: 1b392e527191a5bf24068e65ed79ffa2b26708f6, zeros3.go 946481f1c1702182da44291b2ed8c6af2a0faca0,
  zeros3_df232_test.go 80caed6fab263283896e885dd239994b48039191, zeros3_df201_test.go 788213e7 (fixtures init with SegmentCopies).
  The READY commit adds only the report, ideas and this state.
- Selected (recorded before code, df041e54): per-root protection classes over shared packs (16j5), receipt, durable reshaping; then
  class-aware placement (maintenance splits packs by class) after the first lab showed a class alone costs the store-wide m; supplementary:
  parity rows for open segments in the generation beside the store (version 2, segment_rows), the last row copied.
- Evidence: raw/tests_df232.txt, regress_normal.txt (89 tests), regress_retired.txt, race.txt, fuzz.txt, classes_*.jsonl, life_grpc.jsonl,
  trials_grpc.txt, compat.txt; notes.txt says how each was made.
- No validate.sh gate run by assignment. Remaining obligations: none. For the integrator: source map row for 16j5 (toc_check fails on
  shifted lines until regenerated), producer sums, costs of the 7 tests and FuzzDF232Config.
