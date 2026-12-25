# DF199 state

- Status: ACTIVE. Integrator/publisher of DF196-DF199.
- Owner token: df199-deb6029b03a2. Lease expires 2026-12-26T00:21:11Z (renewed before expiry).
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192_COMPLETE DF193_COMPLETE DF194_COMPLETE DF195_COMPLETE
  DF192_DF193_DF194_DF195_INTEGRATED, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF195: COMPLETE, released, published at the pin. No recovery needed.
- Scope: **authoring file trees through a running server from bytes of any root.** Gap on the pin: objects and volumes are written online, trees only
  by the offline CLI or a FUSE mount on the server's machine; `compose` has no way into a tree (DF163's table: "no"), and a client elsewhere has to stop the server.
  Built here, section 16zs: `POST /_zeros3/v1/tree` = one atomic generation from a list of changes whose bytes are ranges of objects, versions, snapshots, volumes,
  tree files, uploaded chunks or literals, by reference where a chunk exists; `GET` lists; `zeros3 tree ... -endpoint`, with `tree sync -endpoint`. Same operations offline.
- Compared and not taken: volumes out of ranges (writer sessions exist); tree directory to objects (flat MD5/SHA-256 force a full read; `compose` does single files).
- Invariants: result equal to the offline path's bytes and attributes; all or none; `expect`; no store format, feature or root kind; sources held until the commit.
- Baselines: offline `tree sync`/`import` (server stopped), local store + `transfer`, mount on the server's machine.
- Seam: section 16zs, discovery field `tree_edit`; owner scope checks by `ownTree`. Nothing persistent.
