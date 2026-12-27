# DF231 state

- Status: ACTIVE. Integrator/publisher of DF228-DF231 (DF228, DF229, DF230 contributors); sole gate owner.
- Owner token: df231-39f4075945a3. Lease renewed 2026-12-27T12:00:17Z, expires 2026-12-27T15:00:17Z.
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE
  DF224_DF225_DF226_DF227_INTEGRATED, all leases released; FF from a2580d87, 35 commits identity clean). Tested source 4c1aa793,
  engine blob e53ae50caa87e9a1232c86e26fa788751562dcb4. Gates there (DF227 raw/gate.txt): fast PASS 296 s, then authority PASS 1221 s.
- Predecessor slot DF227: COMPLETE, released, published at the pin. No recovery needed.
- Selected own slice (adaptive, before peer merge): **one owner across servers**. The distributed workflow (transfer of typed
  roots between servers, capture send, pools/replicas, stages, DF204 transactions) works only with the store's own address; below
  an owner's prefix (DF184) /root, /root/check, /root/mend, the bulk chunk paths and /stage are refused. Baseline: owner-scoped
  tenant cannot move or recover its volumes/trees between stores at all. Invariant: below an owner's prefix every typed root read,
  offered, checked, mended or staged is the owner's; no answer tells or gives content by a digest the owner has not had (DF220's
  rule, extended to map nodes and chunks of volumes and trees); a generation is advertised only once its destination published
  it; an interrupted import publishes nothing. Oracle: owner on A -> owner on B by transfer, B killed mid-import, resumed,
  rival owner and store-held content as adverse controls, exact generations/commitments against a model.
  Handoff seams: DF228 decision record / DF229 availability receipt / DF230 reader routing take an owner-scoped endpoint as
  any other; DF231 reconciles after their READY.
- Own slice done (commit 'DF231: one owner across servers'): ownHad (16zn), owner rules in /root, /root/check, /root/mend, bulk
  negotiate/fetch/upload, /stage; discoverRootPeer; TestDF231OwnerTransfer; lab raw/lab.txt; receipts raw/tests.txt, raw/defects.txt.
- Merged: DF229_READY 58bfdf4a (candidate d4158cfc), DF230_READY c1eacd5e (candidate 5c8f3706), both on the pin, released, identity clean;
  clean merges, combined build and vet ok. DF229 grants are refused on owner paths before ownRoute (no overlap with ownChunks).
- Next: poll research/df228 every 5 min for READY; then integrate (DF229 grants touch the same /root and bulk routes:
  one check before routing, compose with ownChunks), reconcile supplementary items, regenerate maps/producer/costs, fast, authority.
