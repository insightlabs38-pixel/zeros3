# DF197 state

- Status: ACTIVE. Contributor slot 2 of group DF196/DF197/DF198/DF199. DF199 integrates, qualifies and publishes.
- Owner token: df197-99965ac8220b. Lease expires 2026-12-26T02:15:22Z.
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192_COMPLETE DF193_COMPLETE DF194_COMPLETE DF195_COMPLETE
  DF192_DF193_DF194_DF195_INTEGRATED, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF193: READY 30a51f59, released, merged in the pin. No recovery was needed.
- **Scope 1: file trees changed and synced while the server runs** (section 16zs, route `/_zeros3/v1/tree/`, discovery `tree_api`, `zeros3 tree ... -endpoint`). On the pin trees are written only with
  the server stopped or through a mount on its host. **Scope 2: special files and extended attributes in trees** (root version 3, store feature `treemeta`): the pin refused the first and dropped the second.
- Invariants: one request is one generation or nothing, by the code of offline edits; a chunk that is named is present and pinned; `expect` fences; trees without the new rows are written as before.
- Done: engine, docs, tests, independent client under kills (raw/oracle.txt), race, fuzz, fence against the pin's build.
- Remaining: planted defects (running), held-out runs by code/HOLDOUT.md (data not fetched before that file's commit), focused selection on the final blob, report, READY.
- Collision to settle by DF199: DF196 also calls its section 16zs (object versions). DF197's claim is of 22:23Z; only the comment heading and the source map row are concerned.
