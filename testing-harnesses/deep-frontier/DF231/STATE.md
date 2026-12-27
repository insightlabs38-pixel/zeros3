# DF231 state

- Status: COMPLETE. Integrator of DF228-DF231, sole gate owner and publisher.
- Owner token: df231-39f4075945a3. Lease released 2026-12-27T13:08:53Z.
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE
  DF224_DF225_DF226_DF227_INTEGRATED, all leases released). Tested source 4c1aa793, engine blob e53ae50c; fast PASS 296 s, authority PASS 1221 s.
- Predecessor slot DF227: COMPLETE, released, published at the pin. No recovery needed.
- Own slice: one owner across servers (16zn ownHad; /root, /root/check, /root/mend, bulk, /stage below an owner's prefix); TestDF231OwnerTransfer,
  TestDF231GroupMemberLoss; lab raw/lab.txt; defects raw/defects.txt (14 of 14).
- Integrated: DF229_READY 58bfdf4a, DF230_READY c1eacd5e, DF228_READY 974402e7 (all on the pin, released, identity clean). README "Integration".
- Regenerated once: source map (16zl2 row), producer source, 26 test costs.
- Gates on candidate 9f5c2e63 (raw/gate.txt): fast run 1 on 93e95885 failed (TestDF209ChangesOfOwners, repaired in the test); fast PASS 201 s,
  then authority PASS 1020 s, 0 failing.
- Published on research/next by fast-forward: DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE DF228_DF229_DF230_DF231_INTEGRATED.
  The publication commit changes only DF231's records. Next group not started here.
