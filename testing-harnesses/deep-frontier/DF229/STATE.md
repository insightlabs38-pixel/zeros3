# DF229 state

- Status: **DF229_READY**. Contributor slot 2 of group DF228-DF231; DF231 integrates, qualifies and publishes. Report: README.md.
- Owner token: df229-01ffbdc0b001. Lease RELEASED 2026-12-27T10:33:51Z; renewal stopped.
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE
  DF224_DF225_DF226_DF227_INTEGRATED, all leases released; FF from a2580d87). Gates there (DF227 raw/gate.txt): fast PASS 296 s, authority PASS 1221 s on 4c1aa793.
- Predecessor slot DF225: COMPLETE, READY 1dbc2e6c and released, published at the pin. No recovery was needed.
- Mission (adaptive, selected at 04af49bd): custody, direct member copies and eligibility receipts for pooled roots (section 16zk). Cost map,
  alternatives and invariants: README.md, "What was missing" and "What was built".
- Candidate: commit d4158cfca7cf5fff14dda8fe446131ba4e81568d; zeros3.go 8f7844c8880095a2d238f249b7543bc72104c651, zeros3_df229_test.go ecf5df4bfc73257307cb2a1013dbe0e317391e9f,
  zeros3_df180_test.go c1915e29116c93a1cd92b16dac690dd913aa00b6 (drain filter also refuses fetches). The READY commit after it holds only this file and raw/.
- Also changed: docs OPERATIONS (Pools), ZEROS3_PROTOCOL (Pool members: fetch, kept, grants, receipts), ARCHITECTURE (Pools), STATUS (Pools).
  No srcmap.py row: everything is in 16zk.
- Focused tests: raw/tests.txt (161 in both modes, race, fuzz). Planted defects: raw/defects.txt. Lab: raw/lab.jsonl, raw/custody.txt.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map, producer sums
  (TestDF45ProducerIdentity fails until then), test costs (timings in raw/tests.txt).
- Interfaces: README.md, "For DF231". Remaining obligations: none.
