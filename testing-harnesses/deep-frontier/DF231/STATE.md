# DF231 state

- Status: ACTIVE. Integrator/publisher of DF228-DF231 (DF228, DF229, DF230 contributors); sole gate owner.
- Owner token: df231-39f4075945a3. Lease claimed 2026-12-27T09:18:05Z, expires 2026-12-27T12:18:05Z.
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
- Next: implement ownPossess (map of possession by owner) in sections 16zd/16zn, owner checks in /root*, bulk, /stage; test.
