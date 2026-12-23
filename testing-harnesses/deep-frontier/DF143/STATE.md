# DF143 state

- Status: ACTIVE (final gates). Integrator and publisher of group DF140/DF141/DF142/DF143.
- Owner token: df143-9a8e91374822. Lease claimed 2026-12-23T01:31:37Z, renewed 2026-12-23T03:06Z, expires 2026-12-23T07:00:00Z.
- Baseline pin: research/next 8c8941471b643db3f833a6246fb3f0795041c396 (DF136_COMPLETE DF137_COMPLETE DF138_COMPLETE DF139_COMPLETE
  DF136_DF137_DF138_DF139_INTEGRATED, all leases released), engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF140 53daaaab, DF141 aad13001, DF142 1beb62bf.
- Combined candidate frozen: engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Focused receipts: raw/integration.txt.
- Open: scripts/validate.sh fast (its first start refused: 362 of 3022 tests without a recorded cost, over 10%; 61 of the new tests are now registered),
  then scripts/validate.sh authority; then publication to research/next.
