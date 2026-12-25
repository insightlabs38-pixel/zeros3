# DF187 state

- Status: ACTIVE (integrator/publisher of DF184-DF187).
- Owner token: df187-aa051a98e7df. Lease until 2026-12-25T12:30:04Z.
- Baseline pin: research/next a0aeb32a4681c0bf60b7ec7102d50190fdcaf7b2 (DF180_COMPLETE DF181_COMPLETE DF182_COMPLETE DF183_COMPLETE
  DF180_DF181_DF182_DF183_INTEGRATED, all leases released), engine blob dcbaf79327671f8c20b13daad7812cee6402e692.
- Predecessor slot DF183: COMPLETE, released, published at the pin. No recovery needed.
- Own work done and tested: section 15n2, documents, README, raw/. DF186 (READY 39dcd66a) is merged.
- Waiting for DF184 and DF185 (ACTIVE at 08:30Z). Integration is prepared in code/wip against e731f01c and 4cbf11f3: msec.py moves a branch's
  new section, fix1.py resolves DF184 (its halving of large groups gives way to txnUnitFits), cross.py joins the features, group_test.go.txt is zeros3_df187_group_test.go.
  Sections: DF184 16zn, DF185 16zo, DF186 becomes 16zp and goes after 16zo. ownRestore has a fifth argument (dropHistory): adapt zeros3_df184_test.go.
- Then: srcmap.py and rgProducerSource, unknown costs (305 of 3433 at the pin), freeze, fast, authority, publication. Delete code/wip.
