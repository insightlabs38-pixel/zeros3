# DF211 state

- Status: ACTIVE (integrator/publisher of DF208-DF211). Stage: DF208 cbce02d6, DF209 07ea4201, DF210 e85f4216 (all READY, released, on the pin) merged; candidate FROZEN; gates running, one after the other.
- Owner token: df211-54329efc55ec. Lease expires 2026-12-26T17:57:11Z.
- Baseline pin: research/next 55807f47aa3369f86c3105ad7f4abd0c76bc0883 (DF204_COMPLETE DF205_COMPLETE DF206_COMPLETE DF207_COMPLETE
  DF204_DF205_DF206_DF207_INTEGRATED, all leases released), engine blob 367e0d4cf7129644c1a54e30b5a637db4be4da66.
- Predecessor slot DF207: COMPLETE, released, both gates clean (its raw/gate.txt). No recovery needed.
- Next: `scripts/validate.sh fast`, then `scripts/validate.sh authority` on the commit that has this line (receipts in /tmp/zeros3-validate, raw/gate.txt), report, publication to research/next.
- Own scope, so that peers need not build it: `zeros3 workspace`, section 16zj3. A capture of an application (trees, volumes, objects) forked as a whole into identities of
  its own; its changes as one small file against a base named by commitments; import into an independent store that has the base; and bringing them back into an application
  that went on, member by member, decided by one transaction. **How two sides of one tree (DF208), volume (DF209) or DF210's subject are reconciled is theirs**: here a member changed on both
  sides is a reported conflict until their merge is plugged in.
