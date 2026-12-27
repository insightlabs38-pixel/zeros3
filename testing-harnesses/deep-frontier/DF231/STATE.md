# DF231 state

- Status: ACTIVE. Integrator/publisher of DF228-DF231 (DF228, DF229, DF230 contributors); sole gate owner.
- Owner token: df231-39f4075945a3. Lease claimed 2026-12-27T09:18:05Z, expires 2026-12-27T12:18:05Z.
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE
  DF224_DF225_DF226_DF227_INTEGRATED, all leases released; FF from a2580d87, 35 commits identity clean). Tested source 4c1aa793,
  engine blob e53ae50caa87e9a1232c86e26fa788751562dcb4. Gates there (DF227 raw/gate.txt): fast PASS 296 s, then authority PASS 1221 s.
- Predecessor slot DF227: COMPLETE, released, published at the pin. No recovery needed.
- Next: read distributed/replica/handoff source and peers' claims; select own slice; owner-scoped txn/staging/typed-root (supplementary).
