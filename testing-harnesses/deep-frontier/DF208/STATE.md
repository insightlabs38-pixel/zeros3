# DF208 state

- Status: ACTIVE. Contributor slot 1 of group DF208-DF211; DF211 integrates, qualifies and publishes.
- Owner token: df208-ff76de1a9ec3. Lease until 2026-12-26T16:21:25Z, renewed while work goes on.
- Baseline pin: research/next 55807f47aa3369f86c3105ad7f4abd0c76bc0883 (DF204_COMPLETE DF205_COMPLETE DF206_COMPLETE DF207_COMPLETE
  DF204_DF205_DF206_DF207_INTEGRATED, all leases released), engine blob 367e0d4cf7129644c1a54e30b5a637db4be4da66. Both gates clean there (DF207 raw/gate.txt).
- Predecessor slot DF204: READY d097cffe, released, integrated in the pin. No recovery needed.
- Scope: branches of file trees: structural changes against a common ancestor, fast-forward or conservative three-way reconciliation, with inode identity.
- Done: engine section 16za2 (merge, diff, lineage, transactions, server, command), model test. Remaining: tests of lineage, crash, transactions, server; sync that keeps renames; measurements; docs; report.
