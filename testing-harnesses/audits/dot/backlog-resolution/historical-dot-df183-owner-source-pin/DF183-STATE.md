# DF183 state

- Status: DF180_COMPLETE DF181_COMPLETE DF182_COMPLETE DF183_COMPLETE DF180_DF181_DF182_DF183_INTEGRATED. Published to research/next by fast-forward.
- Owner token: df183-96ce7cf72c7c. Lease RELEASED at publication, 2026-12-25T05:12:58Z; renewal stopped.
- Baseline pin: research/next 7eb1be4889a1bdf8731abfcde0f8b5b5a032c772 (DF176_COMPLETE DF177_COMPLETE DF178_COMPLETE DF179_COMPLETE
  DF176_DF177_DF178_DF179_INTEGRATED, all leases released), engine blob 63c6aa212c9b0c1e1787db09a326f83eff832246.
- Predecessor slot DF179: COMPLETE, released, published at the pin. No recovery needed.
- Merged, each READY on that pin with its lease released: DF180 f90d918d, DF181 c1934a4f, DF182 43d7e736.
- Source: a15a41fbe3e366b31996f96e57332b853a3cb070, engine blob dcbaf79327671f8c20b13daad7812cee6402e692; the commit after it holds only this report.
- Gates (raw/gate.txt): fast passed at its fourth start, two of the three before found defects that were corrected; authority passed, started once. Both on that commit, 0 failing.
- Taken by this group: sections 13g4, 16zk-16zm; store feature snapcatalogs, FORMAT field snapshot_catalogs, magics ZSCR and ZSN1; commands pool, replica, `handoff move -endpoint`;
  /_zeros3/v1/{pool,root/check,root/mend,handoff}; bucket zeros3-pool.
- For the next group: 305 of 3433 tests have no recorded cost, 8.9% against fast's limit of 10%.
- Nothing pending.
