# DF199 state

- Status: ACTIVE. Integrator/publisher of DF196-DF199.
- Owner token: df199-deb6029b03a2. Lease expires 2026-12-26T02:02:39Z (renewed before expiry).
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192_COMPLETE DF193_COMPLETE DF194_COMPLETE DF195_COMPLETE
  DF192_DF193_DF194_DF195_INTEGRATED, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF195: COMPLETE, released, published at the pin. No recovery needed.
- **Collision resolved:** DF197 claimed online writing and syncing of trees (87c323b3, 22:23Z) before this slot's scope commit (22:25Z). The route, the client and the sync of the earlier
  commit "trees changed through a server" are withdrawn here; DF197 keeps section 16zs, `/_zeros3/v1/tree/`, `tree -endpoint`, `put` and `chunks`.
- Scope: **`compose` into every kind of root.** On the pin its only result is an object; nothing makes a tree file, a directory or a part of a volume out of what other roots hold
  (DF163's table: "no"; object to volume whole and offline). Built here, section 16zu: `compose` with `into` a tree path or a volume offset, as one generation, by reference where a chunk
  exists; whole prefixes, snapshots and directories into a tree; the same as operations (`compose`, `ranges`, `from`) of a tree batch.
- Compared and not taken: tree directory to objects (flat MD5/SHA-256 force a full read; `compose` does single files); a universal writable alias.
- Invariants: bytes equal to a copy through the client; all or none; `expect`; sources resolved once and held until the commit; the result depends on none of them; no format, feature or root kind.
- Baselines: download and offline write, `volume import-object` (offline), compose to an object, mount.
- Seam: `FileTreeOp.From/Ranges` and one line at the top of `Apply`, so DF197's batches carry them; `composeInput.refs`; compose_version 3; owner checks in `ownCompose`. Nothing persistent.
- **Own part is done** (README, raw/). Waiting for DF196, DF197, DF198 READY; then: merge, group test, source map, producer stamps, costs of new tests, gates, publication.
- For the merge: `FileTreeOp` has `From`, `Ranges`, `SHA256` beside DF197's fields, one line at the top of `Apply`; release `t.from` before retention in DF197's apply; DF196's flag of a bucket in
  histories, archives and replicas; `treeMounted` for the wait in `composeWriter`; compose_version 3.
