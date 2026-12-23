# DF152 state

- Status: ACTIVE. Contributor slot 1 of group DF152/DF153/DF154/DF155. DF155 integrates, qualifies and publishes.
- Owner token: df152-9804e44fe1fe. Lease expires 2026-12-23T19:21:51Z.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, all leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840.
- Predecessor slot DF148 is READY (d426e105), released and merged in the pin. No recovery is needed.
- Work in progress (engine compiles, not frozen): phrase sharing in the optimizer (`rgShare`, policy fields pack_share, pack_read,
  pack_stale are lab switches to be removed), a pack per family in rewrites (`relatedRecords`), denser pack sketches.
- Remaining: choose the read price, freeze, focused tests (both modes, race), held-out set, docs, producer sums, report, READY.
