# DF211 state

- Status: ACTIVE (integrator/publisher of DF208-DF211). Stage: own slice complete (README); DF209 07ea4201 READY and merged (its hashes and lines checked, 25 tests in both modes); waiting for DF208 and DF210, polled every 5 minutes.
- Owner token: df211-54329efc55ec. Lease expires 2026-12-26T17:09:04Z.
- Baseline pin: research/next 55807f47aa3369f86c3105ad7f4abd0c76bc0883 (DF204_COMPLETE DF205_COMPLETE DF206_COMPLETE DF207_COMPLETE
  DF204_DF205_DF206_DF207_INTEGRATED, all leases released), engine blob 367e0d4cf7129644c1a54e30b5a637db4be4da66.
- Predecessor slot DF207: COMPLETE, released, both gates clean (its raw/gate.txt). No recovery needed.
- Next: merge the three (a trial merge had conflicts in the discovery example, VolumeChanges and ownDiscovery only); then `python3 code/integration/trees.py REPO` plugs DF208's merge into
  mergeMember, and group_test.go.txt becomes zeros3_df211_group_test.go; source map, producer stamp, costs of new tests, fast, authority, publication.
- Own scope, so that peers need not build it: `zeros3 workspace`, section 16zj3. A capture of an application (trees, volumes, objects) forked as a whole into identities of
  its own; its changes as one small file against a base named by commitments; import into an independent store that has the base; and bringing them back into an application
  that went on, member by member, decided by one transaction. **How two sides of one tree (DF208), volume (DF209) or DF210's subject are reconciled is theirs**: here a member changed on both
  sides is a reported conflict until their merge is plugged in.
