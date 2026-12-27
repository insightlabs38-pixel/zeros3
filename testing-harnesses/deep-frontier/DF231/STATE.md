# DF231 state

- Status: ACTIVE. Integrator/publisher of DF228-DF231; sole gate owner.
- Owner token: df231-39f4075945a3. Lease renewed 2026-12-27T12:37:37Z, expires 2026-12-27T15:37:37Z.
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE
  DF224_DF225_DF226_DF227_INTEGRATED, all leases released). Tested source 4c1aa793, engine blob e53ae50c; fast PASS 296 s, authority PASS 1221 s.
- Predecessor slot DF227: COMPLETE, released, published at the pin. No recovery needed.
- Own slice: one owner across servers (16zn, ownHad), TestDF231OwnerTransfer, TestDF231GroupMemberLoss; lab raw/lab.txt; defects raw/defects.txt.
- Integrated: DF229_READY 58bfdf4a, DF230_READY c1eacd5e, DF228_READY 974402e7 (all on the pin, released, identity clean). README "Integration".
- Regenerated once: source map (16zl2 row), producer source, 26 test costs. raw/tests.txt.
- Next: freeze the candidate (the commit after this), scripts/validate.sh fast, then authority, receipts in raw/gate.txt; publish by
  fast-forward with DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE DF228_DF229_DF230_DF231_INTEGRATED; notify coordinator.
