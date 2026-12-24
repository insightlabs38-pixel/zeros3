# DF173 state

- Status: DF173_READY. Contributor slot 2 of group DF172/DF173/DF174/DF175. DF175 integrates, qualifies and publishes.
- Owner token: df173-3dd69e9fba08. Lease RELEASED 2026-12-24T17:59:47Z; renewal stopped.
- Baseline pin: research/next 11517b73b3262c0389ad43c0fe8b746cecb58ae1 (DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE
  DF168_DF169_DF170_DF171_INTEGRATED, all leases released), engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a.
- Predecessor slot DF169: READY 88a0c5dd, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 3e02a108cbbd6ebdf15b1f0f53ceb804d85f8ae4; zeros3.go 2465cf1ef6ab7bfce880a0144f702027a7f6299c, zeros3_df173_test.go e821873e0e17bae1aac809d565ad42a68abb5dcf.
  Also changed: STATUS.md, docs/ARCHITECTURE.md, docs/OPERATIONS.md. The commit after it holds only reports and receipts.
- Evidence on that engine: raw/tests.txt, raw/stores.txt, raw/records.txt, raw/controls.txt; where an earlier engine was used, they say so.
- Taken: pack codec 15, store feature packtable, section 4b6, report field table_selected_packs. No flag, route or command; -recompress does more.
- Source map and producer sums are those of this engine alone; DF175 regenerates them for the combined one. Costs of the new tests are in raw/tests.txt.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- Remaining obligations: none.
