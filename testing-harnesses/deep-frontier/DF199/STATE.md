# DF199 state

- Status: ACTIVE. Integrator/publisher of DF196-DF199.
- Owner token: df199-deb6029b03a2. Lease expires 2026-12-26T04:48:47Z (renewed before expiry).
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
- Integrated, each READY on the common pin with its lease released: DF196 a47b3b17, DF197 21404851 (its section is now 16zv), DF198 36d85e08; all merged, nothing dropped.
- Own part, merge, group test, source map, producer stamp, costs: done. **Candidate frozen in the commit that adds this line.** Next: `scripts/validate.sh fast`, then `authority`, once each (receipts to raw/gate.txt),
  integration part of README, publication to research/next by fast-forward, lease release.
