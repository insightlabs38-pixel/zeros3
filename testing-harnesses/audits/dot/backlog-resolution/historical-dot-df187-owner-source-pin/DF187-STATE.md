# DF187 state

- Status: DF184_COMPLETE DF185_COMPLETE DF186_COMPLETE DF187_COMPLETE DF184_DF185_DF186_DF187_INTEGRATED. Published to research/next by fast-forward.
- Owner token: df187-aa051a98e7df. Lease RELEASED at publication, 2026-12-25T09:53:05Z; renewal stopped.
- Baseline pin: research/next a0aeb32a4681c0bf60b7ec7102d50190fdcaf7b2 (DF180_COMPLETE DF181_COMPLETE DF182_COMPLETE DF183_COMPLETE
  DF180_DF181_DF182_DF183_INTEGRATED, all leases released), engine blob dcbaf79327671f8c20b13daad7812cee6402e692.
- Predecessor slot DF183: COMPLETE, released, published at the pin. No recovery needed.
- Merged, each READY on that pin with its lease released: DF184 3c9fb1dc, DF185 3e5a6168, DF186 39dcd66a.
- Source: ab76a5b77fc1c0747b1f549db0696255cc4de039, engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae; the commit after it holds only this report.
- Gates (raw/gate.txt): fast and authority passed, each started once, both on that commit, 0 failing.
- Taken by this group: sections 15n2, 16zn-16zp; archive feature `history`; commands owner, usage, budgets, `archive create -scope|-history|-plan`, `archive import -scope`; `serve -budgets`;
  /_zeros3/v1/{owner,budgets}, path prefix /_zeros3/owner/; S3 codes QuotaExceeded, BucketAlreadyExists. No store feature or FORMAT field.
- For the next group: 305 of 3471 tests have no recorded cost, 8.8% against fast's limit of 10%.
- Nothing pending.
