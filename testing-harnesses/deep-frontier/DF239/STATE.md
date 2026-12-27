# DF239 state

- Status: ACTIVE. Integrator/publisher of DF236-DF239 (DF236, DF237, DF238 contributors); sole gate owner.
- Owner token: df239-45e786b6162e. Lease claimed 2026-12-27T16:29:49Z, expires 2026-12-27T20:04:55Z (renewed 2026-12-27T17:04:55Z).
- Baseline pin: research/next b811b52aa4a26b1c205571c9ff08f15621f937ce (DF232_COMPLETE DF233_COMPLETE DF234_COMPLETE DF235_COMPLETE
  DF232_DF233_DF234_DF235_INTEGRATED, all leases released; FF from 7db1c913). Tested source 7151b02b, engine blob
  1baf52ab. Gates there (DF235 raw/gate.txt): fast PASS 569 s, then authority PASS 2325 s.
- Predecessor slot DF235: COMPLETE, released, published at the pin. No recovery needed.
- Cost map (pin, source read and probes): typed roots are two kinds (volume, tree); tables, arrays, corpora, packages, registries and
  captures are trees. Below an owner's prefix the tree API, workspace fork/apply/delete, root history and root snapshots are refused
  ("not served for one owner"). Workspaces: two copies that both went on are refused ("one line; fork twice"); and a probe showed
  that DF208's merge takes a branch of another copy of a tree, past this store's head, as a descendant: fast-forward, this store's
  own generations lost silently (TestDF239CopiesApart fails on the pin).
- Peers' scopes (their STATE): DF236 record collections, a new typed root kind (records/), captures/owners at integration;
  DF237 interval collections as tree generations (16zj10); DF238 derivations of trees as capture series (16zu2) + branch bases
  kept by retention. All three leave owner routes to DF239.
- Compared: (a) multi-model capture membership: captures, workspaces and archives over every typed root kind, records included,
  with owner scope for the new APIs; (b) a typed-root inspection API over references kind:ID@gen; (c) reconcile of two
  copies of a workspace (supplementary) + owner-scoped trees/workspaces (supplementary). Selected (c) on the pin now, then (a) as the
  integration slice once DF236's root format is READY (the composition seam is its kind); (b) left: references already exist per API.
- Own slice done on the pin: 0b541c6f/622136cf/972962755: ftCommon/ftApart (lineage of another copy is not believed; with a named base
  new files of both copies are two), capture "beside" (captureAPI 5, CaptureFork.copy), `workspace import -beside`, owner-scoped
  tree API and workspace fork/apply/beside/delete, derived buckets with their owner's row. Tests TestDF239{CopiesApart,WorkspaceCopies,Owners}.
- Next: wait for DF236/DF237/DF238 READY (poll 5 min); then captures over record collections, owner routes of the three APIs, composed test.
