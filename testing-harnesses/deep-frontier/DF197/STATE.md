# DF197 state

- Status: DF197_READY. Contributor slot 2 of group DF196/DF197/DF198/DF199. DF199 integrates, qualifies and publishes.
- Owner token: df197-99965ac8220b. Lease RELEASED 2026-12-26T00:19:24Z; renewal stopped.
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192_COMPLETE DF193_COMPLETE DF194_COMPLETE DF195_COMPLETE
  DF192_DF193_DF194_DF195_INTEGRATED, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF193: READY 30a51f59, released, merged in the pin. No recovery was needed.
- **Scope 1: file trees changed and synced while the server runs** (section 16zs, route `/_zeros3/v1/tree/`, discovery `tree_api`, `zeros3 tree ... -endpoint`). On the pin trees are written only with
  the server stopped or through a mount on its host. **Scope 2: special files and extended attributes in trees** (root version 3, store feature `treemeta`): the pin refused the first and dropped the second.
- Invariants: one request is one generation or nothing, by the code of offline edits; a chunk that is named is present and pinned; `expect` fences; trees without the new rows are written as before.
- Candidate: commit 5d5c3525440160663e384d18d579c0e2dd3fe88e; zeros3.go c10eb15f08662e47c8fdc490e3ffab56bdad6ea5, zeros3_df197_test.go d0aaa02b030f344873a3aea682224f3aaca07f00,
  zeros3_df197_meta_test.go 0510aa8f68ea7bdc9cd55fe2154ea20c07d0b643. The commit after it changes only this file.
- Evidence: raw/tests.txt, raw/oracle.txt, raw/defects.txt, raw/fence.txt, raw/holdout.txt (raw/holdout.jsonl). Interfaces and allocations: README.md, "For DF199".
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
- To settle by DF199: DF196 also calls its section 16zs (object versions). DF197's claim is of 22:23Z; only a comment heading and the source map row are concerned. DF199's `FileTreeOp.From/Ranges` go into `Apply`,
  whose first lines now take the raw names; the server refuses `file` in `treeBatch.each`.
- Remaining obligations: none.
