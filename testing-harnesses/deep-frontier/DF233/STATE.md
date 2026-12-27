# DF233 state

- Status: **DF233_READY**. Contributor slot 2 of group DF232-DF235; DF235 integrates, qualifies and publishes. Report: README.md.
- Owner token: df233-fc3fbf4b65c0. Lease RELEASED 2026-12-27T15:14:33Z; renewal stopped.
- Baseline pin: research/next 7db1c913ced50870e3048604b6803d92802b3aa4 (DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE
  DF228_DF229_DF230_DF231_INTEGRATED, all leases released; FF from b6d507fd). Gates there (DF231 raw/gate.txt): fast PASS 201 s, authority PASS 1020 s on 9f5c2e63.
- Predecessor slot DF229: COMPLETE, READY 58bfdf4a and released, published at the pin. No recovery was needed.
- Mission (adaptive, selected at 267da68b): repair of packs in place (slices proven, the pack proven whole, then written), and the
  supplementary assignment: metadata generations and mending for stores with a remote, with local damage, remote unavailable and missing
  told apart. Cost map, alternatives and invariants: README.md "What was missing" and "What was built".
- Candidate: commit f03500570e129933fe4cb872581d2eaa58c91fa3; zeros3.go 275804798aae509630e20eaa2a2679c6473b88c7, zeros3_df233_test.go
  6726ac0751acf92488a0153495689dba2a1ae255, zeros3_df157_test.go 4265b98c7eb597cecbcb8abc348a6d0b81db3459, zeros3_df156_test.go
  bd85f7c7b3e400c8860c39da4635d952735210dc, zeros3_df233_lab_test.go (build tag df233lab). The commits after it change only this directory.
- Also changed: docs OPERATIONS (protect repair, online repair, files outside packs, rebuilding), ARCHITECTURE (online repair, generation
  table), STATUS (metadata generation row). No srcmap.py row: no new section.
- Focused tests: raw/tests.txt (82 in both modes, race, fuzz). Planted defects: raw/defects.txt. Lab: raw/lab.jsonl, raw/lab_summary.txt.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map, producer sums
  (TestDF45ProducerIdentity fails until then), test costs (timings in raw/tests.txt).
- Interfaces: README.md, "For DF235". Remaining obligations: none.
