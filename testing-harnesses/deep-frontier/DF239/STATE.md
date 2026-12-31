# DF239 state

- Status: COMPLETE. DF236_COMPLETE DF237_COMPLETE DF238_COMPLETE DF239_COMPLETE DF236_DF237_DF238_DF239_INTEGRATED. Integrator/publisher of
  DF236-DF239; sole gate owner. Published to research/next by fast-forward. Report: README.md.
- Owner token: df239-45e786b6162e. Lease claimed 2026-12-27T16:29:49Z, RELEASED at publication 2026-12-31; renewal stopped.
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

## Integration slice (second session, 2026-12-31; selected from the handoff plan)
- Peers: DF237_READY 17601a72 (merged c6a5116a), DF236_READY 38499809 (merged b6d30952; docs/OPERATIONS conflict: both sections kept),
  DF238_READY 7a99bb83 (merged ac5bdf15). All on pin b811b52a, leases released, author/committer insightlabs38-pixel. Slice ported 7b24cf25.
- Done: slice, TestDF239Compose, retention beside branch bases (WorkspaceCopies), defects 10/10 (raw/defects.txt), source map, producer
  sums, 29 costs, race (raw/tests.txt), docs (OPERATIONS records/captures/derivations, PROTOCOL capture/derive/owners), README, IDEAS.
- Tested source 50c87e6ebd069f6a848cfff0c335636cb5ea4cc6, engine blob of zeros3.go 3f1561c4500a972652d94a89d621b5d12eca2a33. Gates (raw/gate.txt):
  fast FAIL on d33243ae (DF197 fixture, corrected), then on 50c87e6e fast PASS 194 s and authority PASS 974 s. Remaining: none of the
  assignment; limits in README (collections in archives and transactions, workspaces of series with collections).
- Selected (on a scratch merge of the peers' heads, ported once each is READY): (1) owner scope of the new kinds: record collections
  are a fifth owner kind ("records"; rows, show/list counts, delete, checkpoint rows), the records API below an owner's prefix (list
  cut to the owner's, create/fork/import claim first, an import there holds all it names: no node or chunk by digest from the store,
  DF231's rule), derivations below a prefix (series claimed or the owner's, inputs the owner's trees and buckets, output tree by
  derivation); archives hold no collection: OwnerReport.apart names them, export all and the archive proof of ownIn refuse by name.
  (2) a record collection as a capture member (kind records): taken at the capture's instant (heads under vols.mu, as publication),
  held by the capture's reader, kept from RecordsRetain (retainRoots) and from deletes while a capsule holds it (expRemove), verified
  (export read to discard), restored as NAME.records (its export file). Diff, fork, beside, apply, revert, keep and send refuse it
  by name (they need transactions and archives that know collections: left, in STATE as remaining). (3) TestDF239Compose: intervals
  + derivation + records + objects of one owner, captured, kept, verified, restored and read by another store; rival refused.
- Invariant: below an owner's prefix nothing of another owner's collections, derivations or trees is named, read or linked by digest;
  a capture's records member is exactly the generation and commitment that was the head at the capture's instant, and stays readable
  while a capture names it.

## Handoff (2026-12-31, from the first DF239 session; the work stalled 2026-12-27 ~17:15Z on an outage)
- Finished (own slice + DF239 supplementary items, on the pin, not yet integrated with peers):
  - Tree lineage of another copy (ftCommon/ftElsewhere/ftApart): a branch made from another copy of a tree, past this store's
    head, is no longer taken as a descendant (pin: silent fast-forward, this store's generations lost; TestDF239CopiesApart).
    With a named base, files both copies made since are renumbered (two files). ftAnew message made neutral.
  - Workspace copies (supplementary 2): capture `beside` (captureAPI 5, CaptureFork.copy, captureBeside), `workspace import -beside`
    (importBeside, changesAgainst/changesContent factored out of importChanges), apply of the copy merges trees against the named
    base; plain import failure hints -beside. TestDF239WorkspaceCopies. Docs: OPERATIONS (workspaces, branches), PROTOCOL (capture 5).
  - Owner scope (supplementary 1): tree API below an owner's prefix (ownerTreeOps, ownTree, ownTreeCreate; batches naming chunks,
    ranges or other roots refused there), workspace fork/apply/beside/delete for owners (ownWorkspace checked before a series is
    claimed), ownDerived of a bucket makes it with its owner's row (ownCreateBucket; captureFork/captureBeside/dataset path adapted).
    TestDF239Owners. Not done: workspace import/export below a prefix (root/snapshot and root/history not served there).
  - raw/defects.txt: 7 of 9 caught; "merge source of another owner" was missed because the rival's own tree had no common base:
    the test now gives the rival a bundle-imported branch of the owner's tree (rerun defects.py to confirm); "workspace of another
    owner" was dropped from defects.py (the member check refuses it as well; two checks, either suffices).
- Half done: lab (zeros3_df239_lab_test.go, tag df239lab; code/lab.sh REPO b811b52a DF236-head DF237-head DATA) written and vetted,
  never run; data prepared once in /tmp (gone with the container). Expect docs/ conflicts to appear both as tree paths and objects.
- Peers: none merged. At handoff all three were ACTIVE with leases expired since 2026-12-27 (DF236 f89905f0, DF237 76aa5da7,
  DF238 c1f86f23); they are their own sessions' to resume. Do not recover their slots.
- Next steps: (1) rerun code/defects.py on this commit and update raw/defects.txt; (2) poll research/df23{6,7,8} for READY every
  5 min; (3) on READY: review diffs, merge each (DF236 adds a third root kind records/ — captures, workspaces, owners do not know it:
  the integration slice is capture membership of record collections + owner routes for records, intervals (16zj10) and derive
  (16zu2)); check DF238's retain hold of branch bases against ftElsewhere (copies beside); (4) composed test over a record collection,
  an interval tree, a derivation and an object/tree member; (5) run the lab; (6) source map, producer sums, test costs once on the
  combined tree; README/IDEAS; (7) fast then authority, publish DF236_..._DF239_INTEGRATED, release lease.
