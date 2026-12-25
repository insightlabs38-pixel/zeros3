# DF197 state

- Status: ACTIVE. Contributor slot 2 of group DF196/DF197/DF198/DF199. DF199 integrates, qualifies and publishes.
- Owner token: df197-99965ac8220b. Lease expires 2026-12-26T01:21:20Z.
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192_COMPLETE DF193_COMPLETE DF194_COMPLETE DF195_COMPLETE
  DF192_DF193_DF194_DF195_INTEGRATED, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF193: READY 30a51f59, released, merged in the pin. No recovery was needed.
- **Scope: file trees changed and synced while the server runs.** On the pin `zeros3 tree` writes only with the server stopped (or through a mount on the server's own host); volumes, streams, captures and
  build caches are all online. A client that keeps a directory as generations of a tree must stop the server, or keep it as objects and lose links, modes, times and atomic states.
  - Baseline controls: offline `tree sync` (server stopped), objects by `zeros3 sync`, an incumbent backup client if it can be had, tar.
  - Invariants: one request is one generation or nothing; validated by the same code as offline edits; a chunk that is named is proved present and pinned; `-expect` fences; no new persistent format.
  - Considered and not chosen first: extended attributes and special files in trees (format change; candidate for a second slice); a flush log for tree fsync (F161-2: speed only, databases belong on volumes); faster
    sequential volume ingest (speed only).
  - Handoff seam: section 16zs, route `/_zeros3/v1/tree/`, discovery field `tree_api`.
